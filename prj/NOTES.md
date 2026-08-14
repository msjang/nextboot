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
