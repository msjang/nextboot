# NOTES — nextboot

## OBS-20260814-01 — 실행중 볼륨과 다음 부팅 볼륨은 다를 수 있다

조사 시점의 iMac Pro 상태가 그랬다. 실행중은 `disk1s5` Macintosh HD 인데
`bless --getBoot` 는 `disk1s10` Macintosh HD 2 를 가리켰다. `bless --getBoot` 는
"지금 실행중인 것"이 아니라 **"다음에 부팅할 것"** 을 알려준다. 이 앱의 출발점이 된 관찰.

## OBS-20260814-02 — / 는 봉인 스냅샷이라 볼륨 자체가 아니다

`diskutil info -plist /` 의 `DeviceIdentifier` 는 `disk1s5s1` 이고 `APFSSnapshot` 이 true 다.
시스템 볼륨을 얻으려면 뒤의 `sN` 을 떼야 한다(`disk1s5`). 떼고도 못 찾으면 `VolumeName`
으로 대조하는 경로를 남겨뒀다.

## OBS-20260814-03 — diskutil apfs list -plist 에는 MountPoint 가 없다

`Volumes[]` 항목에 `DeviceIdentifier` `Name` `Roles` 는 있으나 마운트 포인트는 없다.
볼륨별로 `diskutil info -plist <dev>` 를 한 번 더 불러야 한다.

## OBS-20260814-05 — Rosetta 때문에 runtime.GOARCH 로는 Apple Silicon 을 못 거른다

배포 바이너리가 amd64 단일이므로 Apple Silicon 에서는 Rosetta 로 실행된다. 그때
`runtime.GOARCH` 는 `amd64` 를 돌려주므로 arm64 검사를 통과해 버리고, 실패는 한참 뒤
`bless` 안에서 엉뚱한 모습으로 나타난다.

하드웨어를 직접 본다: `sysctl -n hw.optional.arm64` 가 `1` 이면 Apple Silicon 이고,
Intel 에서는 키 자체가 없어 명령이 실패한다. Homebrew 쪽에서도 `depends_on arch: :x86_64`
로 한 겹 더 막는다.
