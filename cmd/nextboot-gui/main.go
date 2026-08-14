// Command nextboot-gui is the menu-bar half of nextboot.
//
// The icon shows two slot numbers — currently booted on the left, next boot on
// the right — under a switch glyph chosen by config (default: opposed arrows).
// The right digit is green when the next-boot choice is persistent and amber
// when it is a one-time selection that the next reboot consumes.
package main

import (
	"fmt"
	"log"
	"os/exec"
	"sync"
	"time"

	"fyne.io/systray"

	"github.com/msjang/nextboot/internal/boot"
	"github.com/msjang/nextboot/internal/config"
	"github.com/msjang/nextboot/internal/i18n"
	"github.com/msjang/nextboot/internal/trayicon"
)

type app struct {
	mu   sync.Mutex
	cfg  config.Config
	vols []boot.Volume
	st   boot.State

	header  *systray.MenuItem
	subhead *systray.MenuItem
	cancel  *systray.MenuItem
	entries []*entry
}

type entry struct {
	vol       boot.Volume
	root      *systray.MenuItem
	once      *systray.MenuItem
	permanent *systray.MenuItem
}

func main() {
	if err := boot.Supported(); err != nil {
		log.Fatalf("nextboot: %v", err)
	}
	systray.Run(onReady, func() {})
}

var a = &app{}

func onReady() {
	cfg, existed, err := config.Load()
	if err != nil {
		log.Printf("config: %v", err)
	}
	a.cfg = cfg
	a.cfg.Language() // binds i18n.T before any label is built

	_, vols, err := boot.Read()
	if err != nil {
		log.Printf("boot: %v", err)
	}
	a.vols = vols

	// First run with no config: map the volumes we found to slots 1..N so the
	// icon shows something meaningful instead of dashes.
	if !existed || len(a.cfg.Slots) == 0 {
		for i, v := range vols {
			a.cfg.Slots = append(a.cfg.Slots, config.Slot{ID: i + 1, Volume: v.Name, Label: v.Name})
		}
		if err := config.Save(a.cfg); err != nil {
			log.Printf("config save: %v", err)
		}
	}

	trayicon.Default = trayicon.ParseGlyph(a.cfg.Glyph)
	systray.SetIcon(trayicon.PNG(0, 0, trayicon.Unknown))

	a.header = systray.AddMenuItem("…", "")
	a.header.Disable()
	a.subhead = systray.AddMenuItem("…", "")
	a.subhead.Disable()
	systray.AddSeparator()

	for _, v := range a.vols {
		label := v.Name
		if n := a.cfg.SlotOf(v.Name); n > 0 {
			label = fmt.Sprintf("[%d] %s", n, v.Name)
		}
		root := systray.AddMenuItem(label, v.Dev)
		e := &entry{
			vol:       v,
			root:      root,
			once:      root.AddSubMenuItem(i18n.T("menu_once"), "bless --setBoot --nextonly"),
			permanent: root.AddSubMenuItem(i18n.T("menu_permanent"), "bless --setBoot"),
		}
		a.entries = append(a.entries, e)
		go watchEntry(e)
	}

	systray.AddSeparator()
	a.cancel = systray.AddMenuItem(i18n.T("menu_cancel"), "nvram -d efi-boot-next")
	refresh := systray.AddMenuItem(i18n.T("menu_refresh"), "")
	openCfg := systray.AddMenuItem(i18n.T("menu_open_config"), "")
	systray.AddSeparator()
	quit := systray.AddMenuItem(i18n.T("menu_quit"), "")

	go func() {
		for {
			select {
			case <-a.cancel.ClickedCh:
				if err := boot.CancelOneTime(); err != nil {
					log.Printf("cancel: %v", err)
				}
				a.update()
			case <-refresh.ClickedCh:
				a.update()
			case <-openCfg.ClickedCh:
				if p, err := config.Path(); err == nil {
					_ = exec.Command("open", p).Run()
				}
			case <-quit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()

	a.update()
	go func() {
		t := time.NewTicker(a.cfg.RefreshInterval())
		defer t.Stop()
		for range t.C {
			a.update()
		}
	}()
}

func watchEntry(e *entry) {
	for {
		select {
		case <-e.once.ClickedCh:
			a.selectVolume(e.vol, true)
		case <-e.permanent.ClickedCh:
			a.selectVolume(e.vol, false)
		}
	}
}

func (a *app) selectVolume(v boot.Volume, oneTime bool) {
	if err := boot.Select(v, oneTime); err != nil {
		log.Printf("select %s: %v", v.Name, err)
	}
	a.update()
}

// update re-reads firmware state and repaints icon and menu.
func (a *app) update() {
	st, vols, err := boot.Read()

	a.mu.Lock()
	defer a.mu.Unlock()
	if err != nil {
		log.Printf("read: %v", err)
		systray.SetIcon(trayicon.PNG(0, 0, trayicon.Unknown))
		a.header.SetTitle(i18n.T("err_read"))
		a.subhead.SetTitle(err.Error())
		return
	}
	a.st, a.vols = st, vols

	cur, next := 0, 0
	if st.Running != nil {
		cur = a.cfg.SlotOf(st.Running.Name)
	}
	if st.Next != nil {
		next = a.cfg.SlotOf(st.Next.Name)
	}
	mode := trayicon.Persistent
	if st.Mode == boot.OneTime {
		mode = trayicon.OneTime
	}
	if st.Next == nil {
		mode = trayicon.Unknown
	}
	systray.SetIcon(trayicon.PNG(cur, next, mode))

	a.header.SetTitle(fmt.Sprintf(i18n.T("hdr_running"), name(st.Running)))
	kind := st.Mode.String()
	a.subhead.SetTitle(fmt.Sprintf(i18n.T("hdr_next"), name(st.Next), kind))
	systray.SetTooltip(fmt.Sprintf(i18n.T("tooltip"),
		name(st.Running), name(st.Next), kind))

	if st.Mode == boot.OneTime {
		a.cancel.Enable()
	} else {
		a.cancel.Disable()
	}

	// Tick the entry that is the current next-boot target.
	for _, e := range a.entries {
		label := e.vol.Name
		if n := a.cfg.SlotOf(e.vol.Name); n > 0 {
			label = fmt.Sprintf("[%d] %s", n, e.vol.Name)
		}
		if st.Next != nil && st.Next.Dev == e.vol.Dev {
			label = "→ " + label
		}
		if st.Running != nil && st.Running.Dev == e.vol.Dev {
			label = "▶ " + label
		}
		e.root.SetTitle(label)
	}
}

func name(v *boot.Volume) string {
	if v == nil {
		return i18n.T("unknown")
	}
	return v.Name
}
