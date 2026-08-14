# TASKS — nextboot

## T-0001 — bless/nvram 래퍼 · DONE
볼륨 열거, 실행중/다음 부팅 판별, 영구/1회 구분, 전환, 1회 예약 취소. `internal/boot`.

## T-0002 — 설정 스키마 · DONE
슬롯↔볼륨 매핑, 갱신 주기, 기본 모드. `internal/config`.

## T-0003 — 메뉴바 아이콘 렌더러 · DONE
전환 글리프 + 두 자리 슬롯 표시, 모드별 색상. `internal/trayicon`.

## T-0004 — CLI · DONE
`status` `list` `next` `set` `cancel` `init` `icon`.

## T-0005 — 메뉴바 앱 · DONE
아이콘 자동 갱신, 볼륨별 서브메뉴(1회/영구), 1회 예약 취소, 설정 열기.

## T-0006 — 패키징 · DONE
`scripts/build.sh` `make-icns.sh` `package-macos.sh`, `LSUIElement` 번들.

## T-0010 — i18n · DONE
`ui.language: auto|en|ko`. 메뉴·CLI·프롬프트·설정 주석 번역, README 2개 언어.

## T-0011 — 설정 경로를 XDG 로 · DONE
`~/.config/nextboot/config.yaml`. `XDG_CONFIG_HOME` 존중, 구 경로에서 1회 자동 이관.
ADR-0009.

## T-0012 — GitHub 배포 + Homebrew tap · DOING
CI/릴리스 워크플로, 태그 푸시 시 `.app` zip + CLI 첨부, `msjang/homebrew-tap` 에
cask(앱)와 formula(CLI) 등록. ADR-0010.

## T-0007 — 로그인 항목 등록 · TODO
pathguard 의 `loginitem_darwin.go` 처럼 로그인 시 자동 시작 토글을 메뉴에 추가한다.

## T-0008 — 실기 검증 · TODO
`next` 로 1회 예약 → 아이콘이 주황으로 바뀌는지, 재부팅 후 원래 슬롯으로 돌아오는지 확인.
재부팅이 필요해 사용자 판단 대기.

## T-0009 — 코드 서명 / notarization · DROP
Apple Developer Program 연회비가 든다. 개인 도구에 그만한 값을 쓰지 않기로 했다.
대신 Homebrew cask 의 `postflight` 에서 quarantine 속성을 제거해 Gatekeeper 를 통과시킨다
(pathguard 와 같은 방식). 직접 내려받아 쓸 때는 우클릭 → 열기.
