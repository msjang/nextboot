// Package config loads and persists the nextboot YAML config, applying defaults
// for missing keys. The config maps small slot numbers (what the menu-bar icon
// shows) to volume names (what bless needs). See ADR-0003 for the schema.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/msjang/nextboot/internal/i18n"
)

const appDir = "nextboot"

// Slot binds a one-digit label to a bootable volume.
type Slot struct {
	ID     int    `yaml:"id"`     // 1..9, shown on the icon
	Volume string `yaml:"volume"` // APFS volume name, e.g. "Macintosh HD"
	Label  string `yaml:"label"`  // optional friendly name for the menu
}

// Config is the on-disk schema.
type Config struct {
	Slots []Slot `yaml:"slots"`
	// Refresh is how often the menu bar re-reads firmware state.
	Refresh string `yaml:"refresh"`
	// DefaultMode is what a plain click applies: "once" or "permanent".
	DefaultMode string `yaml:"default_mode"`
	// Glyph selects the menu-bar symbol: swap | ring | arrow | inline.
	Glyph string `yaml:"glyph"`
	// UI holds presentation settings.
	UI UI `yaml:"ui"`
}

// UI holds presentation settings.
type UI struct {
	Language string `yaml:"language"` // auto | en | ko
}

// Defaults returns a config with no slots but sane knobs.
func Defaults() Config {
	return Config{Refresh: "10s", DefaultMode: "once", Glyph: "swap", UI: UI{Language: "auto"}}
}

// Dir is the per-user config directory, resolved XDG-style (ADR-0009):
//
//	$XDG_CONFIG_HOME/nextboot   when that variable is set
//	~/.config/nextboot          otherwise
//
// Go's os.UserConfigDir would give ~/Library/Application Support on macOS, but
// this is a CLI-first tool and ~/.config keeps it alongside everything else the
// terminal uses.
func Dir() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, appDir), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", appDir), nil
}

// Path is the config file location.
func Path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.yaml"), nil
}

// legacyPath is where releases before the XDG move kept the config.
func legacyPath() (string, error) {
	base, err := os.UserConfigDir() // ~/Library/Application Support on macOS
	if err != nil {
		return "", err
	}
	return filepath.Join(base, appDir, "config.yaml"), nil
}

// migrateLegacy moves a pre-XDG config to the new location, once. It is a no-op
// when the new file already exists or the old one does not.
func migrateLegacy() {
	newP, err := Path()
	if err != nil {
		return
	}
	if _, err := os.Stat(newP); err == nil {
		return // new location wins
	}
	oldP, err := legacyPath()
	if err != nil || oldP == newP {
		return
	}
	b, err := os.ReadFile(oldP)
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(newP), 0o755) != nil {
		return
	}
	if os.WriteFile(newP, b, 0o644) != nil {
		return
	}
	// Leave the old file in place but mark it, so a downgrade still works and
	// nobody edits the wrong copy for long.
	_ = os.Rename(oldP, oldP+".migrated")
}

// Load reads the config, returning defaults when the file does not exist yet.
// The bool reports whether a file was actually found.
func Load() (Config, bool, error) {
	c := Defaults()
	migrateLegacy()
	p, err := Path()
	if err != nil {
		return c, false, err
	}
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		// Accept config.yml too; write-back always uses config.yaml.
		if alt, aerr := os.ReadFile(filepath.Join(filepath.Dir(p), "config.yml")); aerr == nil {
			b, err = alt, nil
		} else {
			return c, false, nil
		}
	}
	if err != nil {
		return c, false, err
	}
	if err := yaml.Unmarshal(b, &c); err != nil {
		return c, true, fmt.Errorf("%s: %w", p, err)
	}
	if c.Refresh == "" {
		c.Refresh = Defaults().Refresh
	}
	if c.DefaultMode == "" {
		c.DefaultMode = Defaults().DefaultMode
	}
	if c.Glyph == "" {
		c.Glyph = Defaults().Glyph
	}
	if c.UI.Language == "" {
		c.UI.Language = Defaults().UI.Language
	}
	return c, true, nil
}

// Save writes the config, creating the directory as needed.
func Save(c Config) error {
	d, err := Dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d, 0o755); err != nil {
		return err
	}
	p, err := Path()
	if err != nil {
		return err
	}
	b, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	var head strings.Builder
	for _, k := range []string{"cfg_h1", "cfg_h2", "cfg_h3", "cfg_h4", "cfg_h5", "cfg_h6"} {
		head.WriteString(i18n.T(k))
		head.WriteByte('\n')
	}
	head.WriteByte('\n')
	return os.WriteFile(p, append([]byte(head.String()), b...), 0o644)
}

// RefreshInterval parses Refresh, falling back to 10s when malformed.
func (c Config) RefreshInterval() time.Duration {
	d, err := time.ParseDuration(c.Refresh)
	if err != nil || d <= 0 {
		return 10 * time.Second
	}
	return d
}

// OneTimeDefault reports whether a plain click should be a one-time switch.
func (c Config) OneTimeDefault() bool { return c.DefaultMode != "permanent" }

// SlotOf returns the slot number bound to a volume name, or 0 when unmapped.
func (c Config) SlotOf(volume string) int {
	for _, s := range c.Slots {
		if s.Volume == volume {
			return s.ID
		}
	}
	return 0
}

// Find returns the slot with the given ID.
func (c Config) Find(id int) (Slot, bool) {
	for _, s := range c.Slots {
		if s.ID == id {
			return s, true
		}
	}
	return Slot{}, false
}

// Language resolves the configured UI language and binds the i18n translator.
func (c Config) Language() i18n.Lang { return i18n.Init(c.UI.Language) }
