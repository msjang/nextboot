// Command nextboot is the CLI half of nextboot: inspect and change which macOS
// volume the machine boots next. The menu-bar app (nextboot-gui) drives the
// same internal packages, so the two never disagree.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/msjang/nextboot/internal/boot"
	"github.com/msjang/nextboot/internal/config"
	"github.com/msjang/nextboot/internal/i18n"
	"github.com/msjang/nextboot/internal/trayicon"
)

const usageEN = `nextboot — choose which macOS volume boots next (Intel Macs only).

  nextboot status            what runs now / what boots next
  nextboot list              bootable system volumes
  nextboot next  <slot|name> boot there next time only  (bless --nextonly)
  nextboot set   <slot|name> make it the default        (bless --setBoot)
  nextboot cancel            cancel a pending one-time boot
  nextboot init              write a config from the detected volumes
  nextboot icon [out.png]    render the menu-bar icon to a file

Slot numbers come from the config: run nextboot init, then edit
~/Library/Application Support/nextboot/config.yaml
`

const usageKO = `nextboot — 다음에 어느 macOS 볼륨으로 부팅할지 정한다 (Intel Mac 전용).

  nextboot status            현재 실행중 / 다음 부팅 대상
  nextboot list              부팅 가능한 시스템 볼륨
  nextboot next  <슬롯|이름>  다음 1회만 그 볼륨으로   (bless --nextonly)
  nextboot set   <슬롯|이름>  기본 부팅 볼륨을 영구 변경 (bless --setBoot)
  nextboot cancel            예약된 1회 부팅을 취소
  nextboot init              감지된 볼륨으로 설정 파일 생성
  nextboot icon [out.png]    메뉴바 아이콘을 파일로 렌더 (확인용)

슬롯 번호는 설정 파일에서 정한다:  nextboot init  후  ~/Library/Application Support/nextboot/config.yaml
`

func usage() string {
	if lang == i18n.KO {
		return usageKO
	}
	return usageEN
}

// lang is resolved once at start-up from the config.
var lang i18n.Lang

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if c, _, err := config.Load(); err == nil {
		lang = c.Language()
	} else {
		lang = i18n.Init("auto")
	}

	cmd := "status"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "-h", "--help", "help":
		fmt.Print(usage())
		return nil
	case "status":
		return cmdStatus()
	case "list":
		return cmdList()
	case "next", "set":
		if len(args) < 2 {
			return fmt.Errorf(i18n.T("err_usage"), cmd)
		}
		return cmdSelect(strings.Join(args[1:], " "), cmd == "next")
	case "cancel":
		return cmdCancel()
	case "init":
		return cmdInit()
	case "icon":
		out := "icon.png"
		if len(args) > 1 {
			out = args[1]
		}
		return cmdIcon(out)
	default:
		return fmt.Errorf(i18n.T("err_unknown_cmd"), cmd)
	}
}

func load() (config.Config, error) {
	c, _, err := config.Load()
	return c, err
}

func cmdStatus() error {
	st, _, err := boot.Read()
	if err != nil {
		return err
	}
	cfg, err := load()
	if err != nil {
		return err
	}

	fmt.Printf(i18n.T("cli_running"), describe(cfg, st.Running))
	fmt.Printf(i18n.T("cli_next"), describe(cfg, st.Next), st.Mode)

	if st.Mode == boot.OneTime {
		fmt.Print(i18n.T("cli_once_note"))
	}
	if st.Running != nil && st.Next != nil && st.Running.Dev != st.Next.Dev {
		fmt.Printf(i18n.T("cli_warn"), st.Next.Name)
	}
	return nil
}

func describe(cfg config.Config, v *boot.Volume) string {
	if v == nil {
		return "(" + i18n.T("unknown") + ")"
	}
	s := ""
	if n := cfg.SlotOf(v.Name); n > 0 {
		s = fmt.Sprintf("[%d] ", n)
	}
	s += fmt.Sprintf("%s (%s", v.Name, v.Dev)
	if v.OSVersion != "" {
		s += ", " + v.OSVersion
		if v.OSBuild != "" {
			s += " " + v.OSBuild
		}
	}
	return s + ")"
}

func cmdList() error {
	st, vols, err := boot.Read()
	if err != nil {
		return err
	}
	cfg, err := load()
	if err != nil {
		return err
	}

	fmt.Printf("  %-4s %-4s %-10s %-24s %-18s %s\n",
		i18n.T("col_slot"), "", "DEV", i18n.T("col_name"), "OS", i18n.T("col_mount"))
	for _, v := range vols {
		slot := "-"
		if n := cfg.SlotOf(v.Name); n > 0 {
			slot = strconv.Itoa(n)
		}
		mark := ""
		if st.Running != nil && st.Running.Dev == v.Dev {
			mark += "▶"
		}
		if st.Next != nil && st.Next.Dev == v.Dev {
			mark += "→"
		}
		os := v.OSVersion
		if v.OSBuild != "" {
			os += " (" + v.OSBuild + ")"
		}
		mp := v.MountPoint
		if mp == "" {
			mp = "-"
		}
		fmt.Printf("  %-4s %-4s %-10s %-24s %-18s %s\n", slot, mark, v.Dev, v.Name, os, mp)
	}
	fmt.Printf(i18n.T("cli_legend"), st.Mode)
	return nil
}

// resolve maps a slot number or (partial) volume name to a volume.
func resolve(cfg config.Config, vols []boot.Volume, arg string) (boot.Volume, error) {
	if n, err := strconv.Atoi(arg); err == nil {
		s, ok := cfg.Find(n)
		if !ok {
			return boot.Volume{}, fmt.Errorf(i18n.T("err_no_slot"), n)
		}
		arg = s.Volume
	}
	var hits []boot.Volume
	for _, v := range vols {
		if v.Name == arg {
			return v, nil
		}
		if strings.Contains(strings.ToLower(v.Name), strings.ToLower(arg)) {
			hits = append(hits, v)
		}
	}
	switch len(hits) {
	case 1:
		return hits[0], nil
	case 0:
		return boot.Volume{}, fmt.Errorf(i18n.T("err_no_such_volume"), arg)
	default:
		names := make([]string, len(hits))
		for i, h := range hits {
			names[i] = h.Name
		}
		return boot.Volume{}, fmt.Errorf(i18n.T("err_ambiguous"), strings.Join(names, ", "))
	}
}

func cmdSelect(arg string, oneTime bool) error {
	_, vols, err := boot.Read()
	if err != nil {
		return err
	}
	cfg, err := load()
	if err != nil {
		return err
	}
	v, err := resolve(cfg, vols, arg)
	if err != nil {
		return err
	}
	kind := i18n.T("kind_perm")
	if oneTime {
		kind = i18n.T("kind_once")
	}
	fmt.Printf(i18n.T("cli_switching"), v.Name, kind)
	if err := boot.Select(v, oneTime); err != nil {
		return err
	}
	fmt.Println(i18n.T("cli_done"))
	return cmdStatus()
}

func cmdCancel() error {
	if err := boot.CancelOneTime(); err != nil {
		return err
	}
	fmt.Println(i18n.T("cli_cancelled"))
	return cmdStatus()
}

func cmdInit() error {
	_, vols, err := boot.Read()
	if err != nil {
		return err
	}
	cfg, existed, err := config.Load()
	if err != nil {
		return err
	}
	if existed && len(cfg.Slots) > 0 {
		p, _ := config.Path()
		return fmt.Errorf(i18n.T("err_config_exists"), p)
	}
	cfg.Slots = nil
	for i, v := range vols {
		cfg.Slots = append(cfg.Slots, config.Slot{ID: i + 1, Volume: v.Name, Label: v.Name})
	}
	if err := config.Save(cfg); err != nil {
		return err
	}
	p, _ := config.Path()
	fmt.Printf(i18n.T("cli_created"), p)
	for _, s := range cfg.Slots {
		fmt.Printf("    [%d] %s\n", s.ID, s.Volume)
	}
	return nil
}

func cmdIcon(out string) error {
	st, _, err := boot.Read()
	cur, next := 0, 0
	mode := trayicon.Unknown
	if err == nil {
		cfg, _ := load()
		trayicon.Default = trayicon.ParseGlyph(cfg.Glyph)
		if st.Running != nil {
			cur = cfg.SlotOf(st.Running.Name)
		}
		if st.Next != nil {
			next = cfg.SlotOf(st.Next.Name)
		}
		if st.Mode == boot.OneTime {
			mode = trayicon.OneTime
		} else {
			mode = trayicon.Persistent
		}
	}
	// Render large so the layout is inspectable by eye.
	if err := os.WriteFile(out, trayicon.PNGSize(cur, next, mode, 352), 0o644); err != nil {
		return err
	}
	fmt.Printf("  %s (현재=%d, 다음=%d, %v)\n", out, cur, next, mode)
	return nil
}
