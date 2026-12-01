# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub><b>한국어</b></sub></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.49.0

### 새 기능
- **nicFW950 펌웨어(버전 4, 5, 6)를 쓰는 Radtel RT-950 Pro**: 이 탭은 이제 이 펌웨어의 데이터(채널 위치, 출력 단계, 자동 대역폭, 통신 방식)를 사용하며 자체 설정 표가 있습니다. 이전에는 이 버전들의 채널을 올바르게 읽지 못했습니다. nicFW880을 쓰는 RT-880은 달라지지 않습니다.
- **Ferrite 펌웨어를 쓰는 Radtel RT-950 Pro**: 채널(최대 4000개)을 읽고 쓰는 새로운 실험용 탭입니다. 직접 선택합니다.
- **Radtel RT-950 Pro, 메모리 전체 복사(4 MiB)**: 펌웨어 창에 새 버튼이 생겼습니다. nicFW 제작자의 «Backup & Restore» 펌웨어와 함께 사용합니다. .950spi 파일을 저장합니다. 읽기 전용이며 복원 기능은 아직 없습니다.
- **RT-950 Pro용 nicFW 제작자의 펌웨어**: nicFW950 6.00.19d, «Backup & Restore», «recovery», 시험용 펌웨어를 인식하고 설명을 보여 줍니다.
- **Retevis, 제조사 프로그램에서 가져온 새 모델 4종**: H777D의 FRS 및 PMR 버전(이름이 있는 채널 16개), RT22MAX(채널 14개, 설정 7개, 프로그래밍 비밀번호는 설정 안에 표시), RT7(채널 16개와 설정 15개).
- **무전기 탭이 이미 열려 있을 때 «식별»을 직접 누른 경우**: 더 이상 메모리 전체를 다시 읽지 않습니다. 짧게 확인한 뒤 무전기가 이미 식별되었다고 알려 줍니다(Bajeton BJ-9000에서 확인하고 시험함). 새 버튼 «이미 인식한 무전기 잊기».
- **자동 식별**: 무전기가 응답하고 프로그램이 모델을 찾는 동안 «무전기 감지됨: 모델을 찾는 중. 잠시 기다려 주세요.» 알림이 나타납니다.
- 갤러리: 54개 브랜드 710개 모델(채널 660, 설정 606).

### 참고
- RT-950 Pro의 새 기능(nicFW950, Ferrite, 전체 복사)은 실제 무전기로 시험하지 않았습니다: 먼저 읽기만 하세요. «Backup & Restore» 펌웨어는 RT-950 Pro에서만 사용해야 합니다.
- Retevis 모델 4종은 모두 실제 무전기로 시험하지 않았습니다: 먼저 읽기만 하세요. H777D와 RT22MAX는 직접 선택합니다(«식별»은 이들을 구별하지 못합니다).
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 915건과 CHIRP과 동일한 읽기 / 쓰기 380건.
