# ADR — nextboot

## ADR-0001 — bless 를 부팅 제어 수단으로 쓴다 · Accepted

`systemsetup -setstartupdisk` 는 APFS 에서 신뢰하기 어렵고, `nvram efi-boot-device` 는 값이
바이너리 EFI device path 라 직접 만들 게 못 된다. `bless` 가 이 둘을 대신 처리해 주며
`--nextonly` 라는 1회 부팅 옵션까지 제공한다.

## ADR-0002 — 영구/1회 판별은 efi-boot-next 존재 여부로 한다 · Accepted

`strings /usr/sbin/bless` 로 확인한 결과 bless 는 `efi-boot-device` 와 `efi-boot-next` 를
모두 참조한다. 영구 설정은 전자, `--nextonly` 는 후자에 쓴다. 따라서
`nvram efi-boot-next` 의 종료 코드만으로 두 상태를 구분할 수 있다.

대상 볼륨 자체는 `bless --getBoot` 가 `/dev/diskXsY` 로 이미 해석해 주므로 device path 를
직접 파싱하지 않는다.

## ADR-0003 — 슬롯 번호는 설정 파일에서 볼륨 이름에 묶는다 · Accepted

아이콘에 표시할 수 있는 것은 한 자리 숫자뿐이므로, 사람이 정한 번호와 볼륨을 잇는 표가
필요하다. device identifier(`disk1s5`)는 컨테이너 변화에 따라 움직일 수 있어 **볼륨 이름**을
키로 쓴다. 최초 실행 시 감지된 System 볼륨을 1..N 으로 자동 배정한다.

## ADR-0004 — 권한은 매번 인증 프롬프트로 받는다 · Accepted

`bless` 는 root 가 필요하다. 선택지는 (a) osascript `with administrator privileges`,
(b) sudoers NOPASSWD, (c) SMJobBless 권한 헬퍼였다.

(a)를 택한다. 추가 설치물이 없고, 권한이 상시 열리지 않으며, Touch ID 를 쓸 수 있다.
(b)는 그 명령에 한해 암호 없이 root 가 되므로 상시 노출이 생긴다. (c)는 코드 서명이 필요해
개인 도구에 과하다.

## ADR-0005 — 아이콘은 폰트 없이 도형으로 그린다 · Accepted

메뉴바 아이콘은 상단 절반에 전환 글리프, 하단 절반에 숫자 두 개(왼쪽=현재, 오른쪽=다음)를
배치한다. 오른쪽 숫자의 색이 영구(초록)/1회(주황)를 나타낸다 — 이 앱의 존재 이유가 그
구분이므로 가장 눈에 띄는 자리에 색으로 넣는다.

숫자는 폰트 대신 7-세그먼트 도형으로 그린다. 폰트 의존이 없어지고 22pt 크기에서 판독이
안정적이다. 단 `1` 은 7-세그먼트 규칙대로 그리면 오른쪽에 치우쳐 두 글자 배치의 균형이
깨지므로 가운데 정렬로 예외 처리한다. 4× 렌더 후 박스 다운샘플로 안티에일리어싱한다.

## ADR-0006 — 부팅 시점 선택기(rEFInd)는 넣지 않는다 · Accepted

타임아웃 있는 GRUB 유사 선택기를 원하면 rEFInd 를 EFI 파티션에 설치하고 T2 보안 부팅을
낮춰야 한다. 비용이 크다 — Recovery 에서 손으로 해야 하고, 이 머신은 이미 SIP 가 대부분
해제된 상태이며, Activation Lock 이 켜져 있고, macOS 대규모 업데이트가 EFI 를 갱신하면서
되돌리는 경우가 있다.

`--nextonly` + 메뉴바 표시로 "재부팅 전에 목적지를 고르고 그 상태를 눈으로 확인한다"는
핵심 요구는 충족된다. 화면에 메뉴가 안 뜰 뿐이고, 필요하면 부팅 시 Option 키를 쓰면 된다.

## ADR-0007 — 기본 글리프는 순환 화살표가 아니라 좌우 반대 화살표 · Accepted

처음에는 순환 화살표(`ring`)를 썼으나 실제 22pt 로 렌더해 보니 화살촉이 뭉개져 그냥 원으로
보였고, 읽히더라도 "새로고침" 쪽으로 해석됐다. 이 앱은 두 대상 사이를 오가는 도구이므로
좌우 반대 화살표(`swap`)가 의미에 맞고 작은 크기에서도 형태가 유지된다.

네 가지(`swap` `arrow` `ring` `inline`)를 모두 구현해 `glyph:` 로 고를 수 있게 두고 기본을
`swap` 으로 한다. `inline` 은 위쪽 글리프를 버리는 대신 숫자를 크게 쓸 수 있어 판독성이 가장
좋지만, 앱 고유의 형태가 사라져 메뉴바에서 눈에 덜 띈다 — 취향으로 남긴다.

아이콘을 코드로 그리기 때문에 슬롯 숫자가 늘어도 준비할 에셋이 없다(7-세그먼트로 0..9 지원).

## ADR-0008 — i18n 은 작은 카탈로그 하나로, `auto|en|ko` · Accepted

pathguard 와 같은 방식을 쓴다. `internal/i18n` 에 map 기반 카탈로그를 두고 `ui.language`
설정값을 `Resolve` 로 구체 언어로 바꾼다. `auto` 는 `LC_ALL`/`LC_MESSAGES`/`LANG` 을 보고
한국어 로캘이면 KO, 아니면 EN.

번역 대상은 메뉴 라벨, 상태 문자열, 인증 프롬프트, CLI 출력, 사용자에게 보이는 오류,
그리고 생성되는 config.yaml 의 주석 헤더다. 패키지 주석과 내부 로그는 영어로 남긴다 —
코드를 읽는 사람과 앱을 쓰는 사람은 다르다.

`i18n.T` 는 패키지 전역 변수라 config 를 읽기 전에 호출돼도 시스템 로캘 기준으로 답한다.
`boot` 패키지가 config 를 import 하지 않고도 번역된 오류를 낼 수 있게 하기 위한 선택이다
(반대로 하면 config → boot → config 순환이 생긴다).

문서는 `README.md`(영어)와 `README.ko.md`(한국어) 두 벌을 유지하고 서로 링크한다.

## ADR-0009 — 설정은 `~/.config/nextboot/` 에 둔다 · Accepted

Go 의 `os.UserConfigDir()` 은 macOS 에서 `~/Library/Application Support` 를 준다. 하지만
nextboot 은 CLI 가 먼저인 도구이고, 터미널에서 쓰는 다른 설정들과 같은 자리에 있는 편이
찾기 쉽다. 그래서 XDG 규약을 따른다 — `$XDG_CONFIG_HOME` 이 있으면 그 아래, 없으면
`~/.config/nextboot/config.yaml`.

구 경로에 파일이 있고 새 경로에 없으면 최초 로드 때 한 번 복사하고, 원본은 지우지 않고
`.migrated` 로 이름만 바꾼다. 되돌릴 여지를 남기고, 두 벌을 동시에 편집하는 사고를 막기
위해서다. 읽기는 `config.yml` 도 받아주되 쓰기는 항상 `config.yaml` 로 한다.

## ADR-0010 — 서명하지 않고 Homebrew 로 배포한다 · Accepted

코드 서명과 notarization 에는 Apple Developer Program 연회비가 든다. 개인 도구에 그만한
값을 쓰지 않기로 했다(T-0009 DROP).

대신 pathguard 와 같은 경로를 쓴다 — 태그를 푸시하면 GitHub Actions 가 `.app` zip 과 CLI
바이너리를 릴리스에 붙이고, `msjang/homebrew-tap` 의 cask 가 그것을 받아 설치한 뒤
`postflight` 에서 `xattr -dr com.apple.quarantine` 로 격리 속성을 제거한다. 이것은 서명의
대체물이 아니라 우회다 — 사용자가 tap 을 신뢰한다는 전제가 깔린다. 서명을 하게 되면
`postflight` 를 먼저 걷어내야 한다.

CLI 만 필요한 경우를 위해 formula 도 함께 둔다. formula 는 소스에서 빌드하므로 서명
문제 자체가 없다.

빌드는 Intel 전용이다. 유니버설 바이너리를 만들 이유가 없다 — `bless --nextonly` 가
Apple Silicon 에서 동작하지 않으므로 arm64 산출물은 실행 즉시 거부만 하게 된다.
