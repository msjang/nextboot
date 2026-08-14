// Package boot wraps the macOS boot-selection facilities: enumerating bootable
// APFS system volumes, reading which one boots next, and changing that.
//
// The Linux analogue is efibootmgr. On Intel Macs bless(8) plays that role:
//
//	efibootmgr -o …   ->  bless --mount <vol> --setBoot
//	efibootmgr -n …   ->  bless --mount <vol> --setBoot --nextonly
//
// A one-time selection is recorded in the NVRAM variable efi-boot-next; the
// persistent one lives in efi-boot-device. So the presence of efi-boot-next is
// what distinguishes "boots there once" from "boots there from now on"
// (ADR-0002).
//
// bless --nextonly is EFI-only and unsupported on Apple Silicon, so this package
// refuses to run there rather than silently doing the wrong thing.
package boot

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"runtime"
	"strings"

	"github.com/msjang/nextboot/internal/i18n"
)

// Volume is a bootable macOS system volume.
type Volume struct {
	Dev        string // APFS device identifier, e.g. "disk1s5"
	Name       string // volume name, e.g. "Macintosh HD"
	MountPoint string // empty if not mounted
	OSVersion  string // e.g. "15.7.9"
	OSBuild    string // e.g. "24G830"
}

// Mode describes how the next-boot target was selected.
type Mode int

const (
	// Persistent means efi-boot-device decides; it survives reboots.
	Persistent Mode = iota
	// OneTime means efi-boot-next is set and is consumed by the next boot.
	OneTime
)

func (m Mode) String() string {
	if m == OneTime {
		return i18n.T("mode_once")
	}
	return i18n.T("mode_persistent")
}

// State is a snapshot of what the firmware will do next.
type State struct {
	Running *Volume // currently booted system volume (nil if undetermined)
	Next    *Volume // volume the firmware will boot next (nil if undetermined)
	Mode    Mode
}

// ErrUnsupported is returned on platforms where bless --nextonly does not apply.
type ErrUnsupported struct{ Reason string }

func (e *ErrUnsupported) Error() string { return e.Reason }

// appleSilicon reports whether the host CPU is Apple Silicon, regardless of the
// architecture this binary was built for. Checking runtime.GOARCH alone is not
// enough: the amd64 build runs under Rosetta on those machines and would report
// "amd64", sailing past the guard and failing later inside bless (OBS-05).
func appleSilicon() bool {
	if runtime.GOARCH == "arm64" {
		return true
	}
	// The key does not exist at all on Intel Macs.
	out, err := exec.Command("sysctl", "-n", "hw.optional.arm64").Output()
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "1"
}

// Supported reports whether this host can be driven by this package.
func Supported() error {
	if runtime.GOOS != "darwin" {
		return &ErrUnsupported{i18n.T("err_unsupported_os")}
	}
	if appleSilicon() {
		return &ErrUnsupported{i18n.T("err_unsupported_arch")}
	}
	return nil
}

func run(name string, args ...string) (string, error) {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return string(out), nil
}

// plistJSON runs a diskutil command that emits a plist and decodes it as JSON.
func plistJSON(args ...string) (map[string]any, error) {
	raw, err := run("diskutil", args...)
	if err != nil {
		return nil, err
	}
	conv := exec.Command("plutil", "-convert", "json", "-o", "-", "-")
	conv.Stdin = strings.NewReader(raw)
	js, err := conv.Output()
	if err != nil {
		return nil, fmt.Errorf("plutil: %w", err)
	}
	var m map[string]any
	if err := json.Unmarshal(js, &m); err != nil {
		return nil, fmt.Errorf("decode plist json: %w", err)
	}
	return m, nil
}

func str(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// Volumes lists APFS volumes carrying the System role, i.e. the ones that can
// be booted. Order follows diskutil, which is container order.
func Volumes() ([]Volume, error) {
	if err := Supported(); err != nil {
		return nil, err
	}
	m, err := plistJSON("apfs", "list", "-plist")
	if err != nil {
		return nil, err
	}
	containers, _ := m["Containers"].([]any)

	var vols []Volume
	for _, c := range containers {
		cm, _ := c.(map[string]any)
		list, _ := cm["Volumes"].([]any)
		for _, v := range list {
			vm, _ := v.(map[string]any)
			roles, _ := vm["Roles"].([]any)
			isSystem := false
			for _, r := range roles {
				if s, _ := r.(string); s == "System" {
					isSystem = true
				}
			}
			if !isSystem {
				continue
			}
			vol := Volume{Dev: str(vm, "DeviceIdentifier"), Name: str(vm, "Name")}
			vol.MountPoint = mountPoint(vol.Dev)
			vol.OSVersion, vol.OSBuild = osVersion(vol.MountPoint)
			vols = append(vols, vol)
		}
	}
	if len(vols) == 0 {
		return nil, fmt.Errorf("%s", i18n.T("err_no_volumes"))
	}
	return vols, nil
}

func mountPoint(dev string) string {
	m, err := plistJSON("info", "-plist", dev)
	if err != nil {
		return ""
	}
	return str(m, "MountPoint")
}

// Mount mounts the volume if needed and returns its mount point.
func Mount(dev string) (string, error) {
	if mp := mountPoint(dev); mp != "" {
		return mp, nil
	}
	if _, err := run("diskutil", "mount", dev); err != nil {
		return "", err
	}
	if mp := mountPoint(dev); mp != "" {
		return mp, nil
	}
	return "", fmt.Errorf(i18n.T("err_mount"), dev)
}

func osVersion(mp string) (version, build string) {
	if mp == "" {
		return "", ""
	}
	p := mp + "/System/Library/CoreServices/SystemVersion.plist"
	get := func(key string) string {
		out, err := run("plutil", "-extract", key, "raw", "-o", "-", p)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(out)
	}
	return get("ProductVersion"), get("ProductBuildVersion")
}

var snapshotSuffix = regexp.MustCompile(`s\d+$`)

// Running returns the system volume the machine is currently booted from.
// The root filesystem is a sealed snapshot (e.g. disk1s5s1), so the trailing
// snapshot component is stripped to get the volume itself (disk1s5).
func Running(vols []Volume) *Volume {
	m, err := plistJSON("info", "-plist", "/")
	if err != nil {
		return nil
	}
	dev := str(m, "DeviceIdentifier")
	if snap, _ := m["APFSSnapshot"].(bool); snap {
		dev = snapshotSuffix.ReplaceAllString(dev, "")
	}
	for i := range vols {
		if vols[i].Dev == dev {
			return &vols[i]
		}
	}
	// Fall back to the volume name, which diskutil reports for the snapshot too.
	name := str(m, "VolumeName")
	for i := range vols {
		if vols[i].Name == name {
			return &vols[i]
		}
	}
	return nil
}

// oneTimePending reports whether a one-time selection is armed in NVRAM.
func oneTimePending() bool {
	// nvram exits non-zero when the variable does not exist.
	return exec.Command("nvram", "efi-boot-next").Run() == nil
}

// Next returns the volume the firmware will boot next and how it was selected.
func Next(vols []Volume) (*Volume, Mode) {
	mode := Persistent
	if oneTimePending() {
		mode = OneTime
	}
	out, err := run("bless", "--getBoot")
	if err != nil {
		return nil, mode
	}
	dev := strings.TrimSpace(out)
	dev = strings.TrimPrefix(dev, "/dev/")
	for i := range vols {
		if vols[i].Dev == dev {
			return &vols[i], mode
		}
	}
	return nil, mode
}

// Read returns a full snapshot in one call.
func Read() (State, []Volume, error) {
	vols, err := Volumes()
	if err != nil {
		return State{}, nil, err
	}
	next, mode := Next(vols)
	return State{Running: Running(vols), Next: next, Mode: mode}, vols, nil
}

// shellQuote wraps s for safe use inside a POSIX shell single-quoted string.
func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// runPrivileged executes cmd as root via the standard macOS authorization
// prompt (Touch ID or password). Nothing is stored and no sudoers entry is
// needed (ADR-0004).
func runPrivileged(cmd, prompt string) error {
	script := fmt.Sprintf(
		`do shell script %s with prompt %s with administrator privileges`,
		appleScriptString(cmd), appleScriptString(prompt),
	)
	out, err := exec.Command("osascript", "-e", script).CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if strings.Contains(msg, "-128") || strings.Contains(msg, "User canceled") {
			return fmt.Errorf("%s", i18n.T("err_cancelled"))
		}
		if msg == "" {
			msg = err.Error()
		}
		return fmt.Errorf(i18n.T("err_privileged"), msg)
	}
	return nil
}

// appleScriptString quotes a Go string as an AppleScript string literal.
func appleScriptString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	return `"` + r.Replace(s) + `"`
}

// Select points the firmware at v. With oneTime the choice is consumed by the
// next boot and the previous persistent target returns afterwards.
func Select(v Volume, oneTime bool) error {
	if err := Supported(); err != nil {
		return err
	}
	mp, err := Mount(v.Dev)
	if err != nil {
		return err
	}
	if _, err := run("test", "-f", mp+"/System/Library/CoreServices/boot.efi"); err != nil {
		return fmt.Errorf(i18n.T("err_not_bootable"), mp)
	}

	cmd := "/usr/sbin/bless --mount " + shellQuote(mp) + " --setBoot"
	key := "prompt_permanent"
	if oneTime {
		cmd += " --nextonly"
		key = "prompt_once"
	}
	return runPrivileged(cmd, fmt.Sprintf(i18n.T(key), v.Name))
}

// CancelOneTime clears a pending one-time selection, restoring the persistent
// target. It is a no-op when nothing is armed.
func CancelOneTime() error {
	if err := Supported(); err != nil {
		return err
	}
	if !oneTimePending() {
		return nil
	}
	return runPrivileged("/usr/sbin/nvram -d efi-boot-next", i18n.T("prompt_cancel"))
}
