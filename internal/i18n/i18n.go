// Package i18n is a tiny message catalog (ADR-0008). Language is auto (system
// locale), en, or ko. Kept intentionally small — menu labels and the handful of
// lines the CLI prints.
//
// Values containing %s are format strings; callers pass them to fmt.Sprintf.
package i18n

import (
	"os"
	"strings"
)

type Lang string

const (
	EN Lang = "en"
	KO Lang = "ko"
)

var catalog = map[string]map[Lang]string{
	// ── menu ────────────────────────────────────────────────────────────────
	"menu_once":        {EN: "Next boot only", KO: "다음 1회만"},
	"menu_permanent":   {EN: "Set as default", KO: "영구 변경"},
	"menu_cancel":      {EN: "Cancel one-time boot", KO: "1회 예약 취소"},
	"menu_refresh":     {EN: "Refresh", KO: "새로고침"},
	"menu_open_config": {EN: "Open config file", KO: "설정 파일 열기"},
	"menu_quit":        {EN: "Quit", KO: "종료"},

	// ── status ──────────────────────────────────────────────────────────────
	"hdr_running":     {EN: "Running: %s", KO: "실행중: %s"},
	"hdr_next":        {EN: "Next boot: %s (%s)", KO: "다음 부팅: %s (%s)"},
	"mode_persistent": {EN: "persistent", KO: "영구"},
	"mode_once":       {EN: "one-time", KO: "1회 예약"},
	"unknown":         {EN: "unknown", KO: "알 수 없음"},
	"tooltip":         {EN: "nextboot — running %s / next %s (%s)", KO: "nextboot — 실행중 %s / 다음 %s (%s)"},
	"err_read":        {EN: "Could not read boot state", KO: "상태를 읽지 못했다"},

	// ── authorization prompts ───────────────────────────────────────────────
	"prompt_once":      {EN: "nextboot: boot from %q on the next start only", KO: "nextboot: 다음 1회만 %q 로 부팅한다"},
	"prompt_permanent": {EN: "nextboot: make %q the default boot volume", KO: "nextboot: 기본 부팅 볼륨을 %q 로 바꾼다"},
	"prompt_cancel":    {EN: "nextboot: cancel the pending one-time boot", KO: "nextboot: 예약된 1회 부팅을 취소한다"},

	// ── CLI ─────────────────────────────────────────────────────────────────
	"cli_running":   {EN: "  running   : %s\n", KO: "  실행중    : %s\n"},
	"cli_next":      {EN: "  next boot : %s  [%s]\n", KO: "  다음 부팅 : %s  [%s]\n"},
	"cli_once_note": {EN: "\n  A one-time boot is armed. The default returns after the next reboot.\n", KO: "\n  1회 예약 상태다. 다음 부팅 후 원래 기본값으로 돌아간다.\n"},
	"cli_warn":      {EN: "\n  ⚠ Rebooting now would switch to %q.\n", KO: "\n  ⚠ 지금 재부팅하면 %q 로 넘어간다.\n"},
	"cli_legend":    {EN: "\n  ▶ running   → next boot (%s)\n", KO: "\n  ▶ 실행중   → 다음 부팅 (%s)\n"},
	"cli_switching": {EN: "  Switching to %q (%s)…\n", KO: "  %q 로 전환 (%s)…\n"},
	"cli_done":      {EN: "  Done.", KO: "  완료."},
	"cli_cancelled": {EN: "  Cancelled the pending one-time boot.", KO: "  예약된 1회 부팅을 취소했다."},
	"cli_created":   {EN: "  Wrote config: %s\n", KO: "  설정을 만들었다: %s\n"},
	"kind_once":     {EN: "next boot only", KO: "다음 1회만"},
	"kind_perm":     {EN: "permanent", KO: "영구"},

	// column headings
	"col_slot":  {EN: "SLOT", KO: "슬롯"},
	"col_name":  {EN: "NAME", KO: "이름"},
	"col_mount": {EN: "MOUNT", KO: "마운트"},

	// ── errors ──────────────────────────────────────────────────────────────
	"err_unsupported_os":   {EN: "macOS only", KO: "macOS 전용"},
	"err_unsupported_arch": {EN: "Apple Silicon does not support bless --nextonly", KO: "Apple Silicon 은 bless --nextonly 를 지원하지 않는다"},
	"err_no_volumes":       {EN: "found no bootable system volume", KO: "부팅 가능한 시스템 볼륨을 찾지 못했다"},
	"err_cancelled":        {EN: "cancelled by user", KO: "사용자가 취소했다"},
	"err_privileged":       {EN: "privileged command failed: %s", KO: "권한 실행 실패: %s"},
	"err_not_bootable":     {EN: "not a bootable macOS volume (no boot.efi): %s", KO: "부팅 가능한 macOS 볼륨이 아니다 (boot.efi 없음): %s"},
	"err_mount":            {EN: "could not mount %s", KO: "%s 를 마운트하지 못했다"},
	"err_no_such_volume":   {EN: "no such volume: %s", KO: "그런 볼륨이 없다: %s"},
	"err_ambiguous":        {EN: "several volumes match: %s", KO: "여러 개가 일치한다: %s"},
	"err_no_slot":          {EN: "slot %d is not in the config (run nextboot init, then edit config.yaml)", KO: "슬롯 %d 이 설정에 없다 (nextboot init 후 config.yaml 확인)"},
	"err_config_exists":    {EN: "config already exists: %s (edit it directly)", KO: "설정이 이미 있다: %s (직접 편집할 것)"},
	"err_usage":            {EN: "usage: nextboot %s <slot|volume-name>", KO: "사용법: nextboot %s <슬롯번호|볼륨이름>"},
	"err_unknown_cmd":      {EN: "unknown command: %s (nextboot --help)", KO: "알 수 없는 명령: %s (nextboot --help)"},

	// ── config file header ──────────────────────────────────────────────────
	"cfg_h1": {EN: "# nextboot — which slot number maps to which boot volume.", KO: "# nextboot — 슬롯 번호와 부팅 볼륨의 대응."},
	"cfg_h2": {EN: "# id is the single digit (1..9) drawn on the menu-bar icon.", KO: "# id 는 메뉴바 아이콘에 표시되는 한 자리 숫자(1..9)다."},
	"cfg_h3": {EN: "# volume is the APFS volume name; see `nextboot list`.", KO: "# volume 은 APFS 볼륨 이름이며 `nextboot list` 로 확인할 수 있다."},
	"cfg_h4": {EN: "# default_mode: once | permanent", KO: "# default_mode: once(다음 1회만) | permanent(영구)"},
	"cfg_h5": {EN: "# glyph: swap | ring | arrow | inline", KO: "# glyph: swap(⇄) | ring(순환화살표) | arrow(→) | inline(1→2, 숫자 크게)"},
	"cfg_h6": {EN: "# ui.language: auto | en | ko", KO: "# ui.language: auto(시스템 로캘) | en | ko"},
}

// Resolve turns a config language value ("auto"|"en"|"ko") into a concrete Lang,
// falling back to the system locale for "auto" and to EN otherwise.
func Resolve(cfgLang string) Lang {
	switch strings.ToLower(cfgLang) {
	case "ko":
		return KO
	case "en":
		return EN
	default: // auto
		if isKoreanLocale() {
			return KO
		}
		return EN
	}
}

func isKoreanLocale() bool {
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" {
			return strings.HasPrefix(strings.ToLower(v), "ko")
		}
	}
	return false
}

// Translator returns a T(key) function bound to a language.
func Translator(lang Lang) func(string) string {
	return func(key string) string {
		if m, ok := catalog[key]; ok {
			if s, ok := m[lang]; ok {
				return s
			}
			if s, ok := m[EN]; ok {
				return s
			}
		}
		return key
	}
}

// T is the package-level translator, set by Init. It defaults to the system
// locale so packages that run before config is read still say something sane.
var T = Translator(Resolve("auto"))

// Init binds the package-level translator to a config language value.
func Init(cfgLang string) Lang {
	l := Resolve(cfgLang)
	T = Translator(l)
	return l
}
