# nextboot

[🇺🇸 English](README.md) · [🇰🇷 한국어](README.ko.md)

> See and change **which macOS volume boots next** — from the menu bar.
> What `efibootmgr -n` does on Linux, made visible.

![platform](https://img.shields.io/badge/platform-macOS%20(Intel)-blue)
![license](https://img.shields.io/badge/license-MIT-green)

---

## Why

macOS can already schedule a one-shot boot (`bless --setBoot --nextonly`), but **you cannot
see the result.** The next-boot target needs `bless --getBoot`, and whether that choice is
permanent or one-time needs a separate look at `nvram`. So it is easy to sit at a machine
that is running system 1 while quietly set to boot system 2 next.

nextboot puts both facts in a single menu-bar icon.

```
   ⇄         switch glyph
  1    2     left = slot booted now · right = slot that boots next
```

The **colour of the right digit is the state**:

| Colour | Meaning |
|---|---|
| 🟢 green | Persistent. It keeps booting that volume. |
| 🟠 amber | One-time. The default returns after the next reboot. |
| 🔴 red | Target could not be determined. |

A `—` instead of a digit means that volume is not mapped to a slot in the config.

The glyph is selectable via `glyph:`. Icons are drawn in code rather than shipped as
files, so no assets need preparing however many slots you have.

| Value | Shape |
|---|---|
| `swap` (default) | Two opposed arrows. Still reads as "switch" at 22pt. |
| `arrow` | A single rightward arrow. |
| `ring` | Circular arrows. At small sizes the heads blur and it reads as "refresh". |
| `inline` | Drops the top glyph for a single `1→2` row. Largest digits. |

---

## Requirements

**Intel Macs only.** `bless --nextonly` is an EFI facility and does not exist on Apple
Silicon; nextboot refuses to start there rather than doing something subtly wrong.

---

## Install

```bash
git clone https://github.com/msjang/nextboot
cd nextboot
./scripts/build.sh              # bin/nextboot, bin/nextboot-gui
./scripts/package-macos.sh      # dist/nextboot.app (menu-bar app)
```

The bundle is unsigned. On first launch use right-click → Open, or:

```bash
xattr -dr com.apple.quarantine dist/nextboot.app
```

---

## Use

```bash
nextboot status            # what runs now / what boots next
nextboot list              # bootable system volumes
nextboot next 2            # boot slot 2 next time only  (bless --nextonly)
nextboot set  1            # make slot 1 the default
nextboot cancel            # cancel a pending one-time boot
nextboot init              # write a config from the detected volumes
nextboot icon out.png      # render the icon to a file
```

A volume name works anywhere a slot number does (substring match allowed):

```bash
nextboot next "Macintosh HD 2"
```

The menu-bar app offers **Next boot only / Set as default** per volume, and enables
"Cancel one-time boot" only while one is armed.

### Example

```
$ nextboot status
  running   : [1] Macintosh HD (disk1s5, 15.7.9 24G830)
  next boot : [2] Macintosh HD 2 (disk1s10, 15.7.9 24G830)  [persistent]

  ⚠ Rebooting now would switch to "Macintosh HD 2".
```

---

## Configuration

`~/.config/nextboot/config.yaml` — created on first run.

`$XDG_CONFIG_HOME` is honoured. A config left at the old
`~/Library/Application Support/nextboot/` location is migrated across once, automatically.

```yaml
slots:
    - id: 1
      volume: Macintosh HD
      label: Macintosh HD
    - id: 2
      volume: Macintosh HD 2
      label: Macintosh HD 2
refresh: 10s
default_mode: once      # once | permanent
glyph: swap             # swap | arrow | ring | inline
ui:
    language: auto      # auto | en | ko
```

`id` is the digit drawn on the icon. `volume` is the APFS volume name — see
`nextboot list`. Names are used rather than device identifiers (`disk1s5`) because
identifiers can shift when the container changes.

`ui.language` is `auto` by default, which follows the system locale.

---

## Privileges

`bless` needs root. nextboot raises the standard macOS authorization prompt on each
switch (Touch ID works). It does not touch sudoers and leaves no standing privilege.

---

## How it works

| Purpose | Linux | nextboot internally |
|---|---|---|
| List boot entries | `efibootmgr -v` | `bless --getBoot` + `diskutil apfs list` |
| Change the default | `efibootmgr -o` | `bless --mount <vol> --setBoot` |
| Next boot only | `efibootmgr -n` | `bless --mount <vol> --setBoot --nextonly` |
| Cancel that | — | `nvram -d efi-boot-next` |

The persistent choice lives in the NVRAM variable `efi-boot-device`; a one-time choice
lives in `efi-boot-next`. **The presence of `efi-boot-next` is what decides green vs amber.**

---

## What it deliberately does not do

There is no GRUB-style timed picker at boot. macOS has no such facility, and adding one
means installing something like rEFInd onto the EFI partition and lowering T2 Secure Boot.
The reasoning is recorded in `prj/ADR.md` as ADR-0006.

To change your mind during boot, hold **Option (⌥)** at power-on.

---

## License

MIT.
