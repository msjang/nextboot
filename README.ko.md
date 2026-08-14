# nextboot

[🇺🇸 English](README.md) · [🇰🇷 한국어](README.ko.md)

> macOS 듀얼부팅 머신에서 **다음에 어느 볼륨으로 부팅할지**를 메뉴바에서 보고 바꾼다.
> Linux 의 `efibootmgr -n` 에 해당하는 일을 눈에 보이게 만든 도구.

![platform](https://img.shields.io/badge/platform-macOS%20(Intel)-blue)
![license](https://img.shields.io/badge/license-MIT-green)

---

## 왜

macOS 에도 1회 부팅 예약(`bless --setBoot --nextonly`)이 있지만 **상태가 보이지 않는다.**
다음 부팅 대상은 `bless --getBoot`, 그게 영구인지 1회인지는 `nvram` 을 따로 봐야 안다.
그래서 "실행중은 1번인데 다음 부팅은 2번" 같은 상태를 모르고 지내기 쉽다.

nextboot 은 그 두 가지를 메뉴바 아이콘 하나에 넣는다.

```
   ⇄         전환 글리프
  1    2     왼쪽 = 지금 부팅된 슬롯 · 오른쪽 = 다음에 부팅될 슬롯
```

오른쪽 숫자의 **색이 곧 상태**다.

| 색 | 뜻 |
|---|---|
| 🟢 초록 | 영구 설정. 계속 그 볼륨으로 부팅한다. |
| 🟠 주황 | 1회 예약. 다음 부팅 후 원래 기본값으로 돌아간다. |
| 🔴 빨강 | 대상을 판별하지 못했다. |

숫자가 아니라 `—` 로 보이면 그 볼륨이 설정 파일의 슬롯에 매핑돼 있지 않다는 뜻이다.

글리프는 `glyph:` 로 고른다. 아이콘은 파일이 아니라 코드로 그리므로 슬롯이 몇 개든
따로 준비할 에셋이 없다.

| 값 | 모양 |
|---|---|
| `swap` (기본) | 좌우 반대 화살표 두 개. 22pt 에서도 "전환"으로 읽힌다. |
| `arrow` | 오른쪽 화살표 하나. |
| `ring` | 순환 화살표. 작은 크기에서 화살촉이 뭉개져 새로고침으로 읽히기 쉽다. |
| `inline` | 위쪽 글리프를 버리고 `1→2` 한 줄로. 숫자가 가장 크게 나온다. |

---

## 요구사항

**Intel Mac 전용이다.** `bless --nextonly` 는 EFI 기능이라 Apple Silicon 에는 존재하지
않는다. 그 경우 어설프게 동작하는 대신 실행 즉시 거부한다.

---

## 설치

```bash
git clone https://github.com/msjang/nextboot
cd nextboot
./scripts/build.sh              # bin/nextboot, bin/nextboot-gui
./scripts/package-macos.sh      # dist/nextboot.app (메뉴바 앱)
```

번들은 서명돼 있지 않다. 첫 실행은 우클릭 → 열기, 또는:

```bash
xattr -dr com.apple.quarantine dist/nextboot.app
```

---

## 사용

```bash
nextboot status            # 실행중 / 다음 부팅 대상
nextboot list              # 부팅 가능한 시스템 볼륨
nextboot next 2            # 다음 1회만 슬롯 2 로   (bless --nextonly)
nextboot set  1            # 기본 부팅 볼륨을 영구 변경
nextboot cancel            # 예약된 1회 부팅 취소
nextboot init              # 감지된 볼륨으로 설정 생성
nextboot icon out.png      # 아이콘 렌더 (확인용)
```

슬롯 번호 대신 볼륨 이름을 써도 된다 (부분 일치 허용):

```bash
nextboot next "Macintosh HD 2"
```

메뉴바 앱은 볼륨마다 **다음 1회만 / 영구 변경** 두 항목을 제공하고, 1회 예약이 걸려 있을
때만 "1회 예약 취소"가 활성화된다.

### 예시

```
$ nextboot status
  실행중    : [1] Macintosh HD (disk1s5, 15.7.9 24G830)
  다음 부팅 : [2] Macintosh HD 2 (disk1s10, 15.7.9 24G830)  [영구]

  ⚠ 지금 재부팅하면 "Macintosh HD 2" 로 넘어간다.
```

---

## 설정

`~/.config/nextboot/config.yaml` — 최초 실행 시 자동 생성된다.

`$XDG_CONFIG_HOME` 를 존중한다. 구 경로
`~/Library/Application Support/nextboot/` 에 있던 설정은 최초 실행 때 한 번 자동 이관된다.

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

`id` 가 아이콘에 표시되는 숫자다. `volume` 은 APFS 볼륨 이름이며 `nextboot list` 로 확인한다.
device identifier(`disk1s5`) 대신 이름을 쓰는 이유는 컨테이너 구성이 바뀌면 identifier 가
움직일 수 있기 때문이다.

`ui.language` 는 기본값이 `auto` 이며 시스템 로캘을 따른다.

---

## 권한

`bless` 는 root 가 필요하다. nextboot 은 전환할 때마다 macOS 표준 인증 프롬프트를 띄운다
(Touch ID 사용 가능). sudoers 를 건드리지 않고 권한을 상시 열어두지도 않는다.

---

## 동작 원리

| 목적 | Linux | nextboot 내부 |
|---|---|---|
| 부팅 항목 조회 | `efibootmgr -v` | `bless --getBoot` + `diskutil apfs list` |
| 기본 부팅 변경 | `efibootmgr -o` | `bless --mount <vol> --setBoot` |
| 다음 1회만 | `efibootmgr -n` | `bless --mount <vol> --setBoot --nextonly` |
| 예약 취소 | — | `nvram -d efi-boot-next` |

영구 설정은 NVRAM 의 `efi-boot-device`, 1회 예약은 `efi-boot-next` 에 기록된다.
**`efi-boot-next` 의 존재 여부가 곧 초록/주황의 판단 근거**다.

---

## 안 하는 것

부팅 시점에 뜨는 GRUB 같은 타임아웃 선택기는 넣지 않았다. macOS 에는 그 기능이 없고,
넣으려면 rEFInd 등을 EFI 파티션에 설치한 뒤 T2 보안 부팅을 낮춰야 한다. 판단 근거는
`prj/ADR.md` 의 ADR-0006 에 적어 뒀다.

부팅 중에 마음을 바꾸려면 전원을 켤 때 **Option(⌥)** 을 누르면 된다.

---

## 라이선스

MIT.
