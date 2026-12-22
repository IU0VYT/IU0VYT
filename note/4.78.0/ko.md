# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.78.0

### 새 기능
- **BARA를 넣은 Radtel RT-950 Pro, 펌웨어 후 언어 텍스트**: 펌웨어를 올린 직후 텍스트 쓰기가 자동으로 시작될 때(예: Ferrite에서 BARA로 전환) 나타나던 “무전기의 BARA 펌웨어는 언어 파일을 사용하지 않습니다” 오류 수정: 방금 재시작한 무전기가 보낸 오류 줄을 무엇이든 너무 오래된 펌웨어로 판단했습니다. 이제 프로그램이 기다렸다가 다시 시도하고 무전기의 응답을 기록에 남깁니다
- **Radtel RT-950 Pro, 전체 복사본의 출처**: 전체 복사본마다 무전기에 어떤 펌웨어가 있을 때 만들었는지 기억하고(만든 탭. 직접 지정한 복사본은 물어봅니다), 사용하거나 복원하기 전에 Radtel 순정 펌웨어로 만든 복사본이 아니면 알려 줍니다
- **Kenwood TM-G707 및 TM-V7**: 두 차량용 무전기의 새 탭(무전기를 켠 상태에서 채널을 하나씩 읽고 씀. TM-V7은 밴드마다 탭 하나), 중계기 오프셋도 무전기에 기록합니다
- 갤러리: 64개 브랜드 831개 모델(채널 781, 설정 701).

### 참고
- BARA 텍스트 수정과 Kenwood 두 기종은 시뮬레이션 무전기로 시험했으며, 실제 무전기로는 아직 시험하지 않았습니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 테스트 통과: 일반 부분과 펌웨어 테스트. CHIRP와의 비교는 반복하지 않았습니다(드라이버 변경 없음).

---

이 버전에는 별도의 안정 릴리스가 없었던 4.71.0부터 4.77.0까지의 새 기능도 들어 있습니다. 최신 버전부터 정리했습니다.

## IU0VYT Flash 4.77.0

### 새 기능
- **BARA를 넣은 Radtel RT-950 Pro, 언어 선택**: «언어 선택…» 버튼의 «404 Not Found» 오류를 수정했습니다(언어 목록을 제작자 페이지에 잘못된 파일 이름으로 요청했습니다). 이제 이 상자에 언어를 선택하면 그 언어의 펌웨어와 텍스트를 스스로 내려받아 설치한다고 안내하며, 이미 내려받은 두 파일로 직접 하는 방법도 그대로 있습니다
- **Radtel RT-950 Pro, 메모리 전체 복사본**: 펌웨어 변경 절차에 필요한 복사본은 Radtel 순정 펌웨어 상태에서 만든 것임을 안내합니다. 순정 탭에서는 펌웨어를 바꾸기 전에 만들고, 다른 펌웨어(nicFW950, Ferrite, Hiram, BARA) 탭에서는 그 복사본을 지정하며 새로 만들라고 요구하지 않습니다
- **Bajeton BJ-8300, 펌웨어 창**: 펌웨어를 업데이트하고, 비순정 펌웨어 TEMPRA로 완전히 교체하고, 순정으로 되돌릴 수 있음을 안내하며 두 펌웨어를 내려받는 링크를 넣었습니다
- **Icom ID-31A, ID-51, ID-51 Plus, ID-51 Plus2**: 설정에 D-STAR 호출부호 목록(MYCALL, URCALL, 중계기)을 추가했습니다. CHIRP와 같이 읽기 전용입니다

### 참고
- BARA의 언어 선택은 제작자의 실제 페이지(BARA 2.2.9, 이탈리아어: 목록, 내려받기, 체크섬 확인)와 가상 무전기로 확인했으며, 실제 무전기에서는 아직 확인하지 않았습니다. D-STAR 목록은 CHIRP와 비교했습니다.

## IU0VYT Flash 4.76.0

### 새 기능
- **Radtel RT-950 Pro와 BARA, 언어 선택**: 펌웨어 창의 새 «BARA 언어» 상자가 제작자가 공개한 언어를 보여 주고, 고른 언어의 펌웨어와 텍스트 파일을 제작자 페이지에서 내려받아 제작자의 SHA-256 체크섬으로 확인한 뒤, 업데이트 후 무전기가 언어 텍스트를 쓰게 합니다. 이미 내려받은 .ext.bin 파일도 쓸 수 있습니다
- **RT-950 Pro 펌웨어**: 모든 카드(순정, nicFW950, Ferrite, Hiram, BARA)의 «펌웨어를 내려받는 곳» 링크에 이제 BARA 페이지도 있습니다
- **설정**: Kenwood TH-D74, TH-D75, TM-D750 및 Radioddity DB40-G에 추가

### 참고
- BARA 언어 선택은 시뮬레이션 무전기와 제작자의 실제 파일(BARA 2.2.7, 영어와 이탈리아어)로 확인했으며 실제 무전기에서는 아직 확인하지 않았습니다. 프로그램은 BARA 파일을 포함하지도 재배포하지도 않으며, 사용자가 선택하면 제작자 페이지에서 내려받습니다. 새 설정은 CHIRP와 비교했습니다.

## IU0VYT Flash 4.75.0

### 새 기능
- **BARA 펌웨어의 Radtel RT-950 Pro**: 새 탭 «RT-950 Pro (BARA 펌웨어)»: 채널 1~960, 설정(구역 이름 포함), «식별»로 자동 인식, 펌웨어. BARA는 자체 .btf 파일로 업데이트하고 다른 탭과 같은 규칙으로 정품 펌웨어, nicFW950, Ferrite, Hiram과 교체합니다. BARA로 켜진 무전기는 프로그램이 스스로 부트로더로 보냅니다
- **중계기 보관함**: 옆의 편집 패널은 패널 아래에 항상 보이는 새 «✕ 패널 닫기» 버튼이나 Esc 키로 닫습니다. 목록의 중계기를 클릭하면 다시 열립니다

### 참고
- BARA 탭은 모의 무전기와 실제 펌웨어 파일(BARA 2.2.7)로 확인했으며, 실제 무전기에서는 아직 확인하지 않았습니다: 먼저 읽기만 하십시오. BARA의 영어 외 언어 텍스트는 여전히 제작자의 BARA App 프로그램으로 올립니다.

## IU0VYT Flash 4.74.0

### 새 기능
- **Bajeton BJ-8300, 펌웨어**: 4.73.0에서 업데이트가 시작되지 않던 문제(「무전기가 업데이트 모드로 나타나지 않았습니다」)를 수정했습니다. 무전기를 수동으로 업데이트 모드로 두면(측면 PTT 키 두 개를 함께 누른 채 전원을 켬) 이제 프로그램이 제조사 프로그램처럼 시작 명령을 보냅니다. 업데이트, TEMPRA 설치, 순정 펌웨어 복귀에 모두 적용됩니다

### 참고
- 이 수정은 모의 무전기와 실제 펌웨어 파일 두 개(순정 V0.12, TEMPRA V4.6T)로 검증했습니다. 실제 무전기로는 아직 검증하지 않았습니다.

## IU0VYT Flash 4.73.0

### 새 기능
- **TEMPRA가 설치된 Bajeton BJ-8300, 「식별」**: TEMPRA 펌웨어 무전기가 이제 모든 케이블 속도(460800, 115200, 57600보)에서 자동으로 인식되고 해당 탭이 열립니다. 순정 펌웨어 탭으로 TEMPRA 무전기를 잘못 읽는 일이 없어졌으며, 프로그램이 올바른 탭을 알려 줍니다
- **Bajeton BJ-8300, 펌웨어**: 무전기는 수동으로만 업데이트 모드에 들어갑니다(측면 PTT 키 두 개를 함께 누른 채 전원 켜기). 창은 이제 업데이트, TEMPRA 설치, 순정 펌웨어 복귀 모두 이 절차만 안내합니다
- **TEMPRA**: 설정에 APRS 호출부호, 수신자, 마지막 메시지, 마지막 모스 메시지, C 채널, C의 VFO 추가
- **deltafw 펌웨어의 Quansheng UV-K1 / UV-K5 V3**: 새 탭: 채널, 기본 설정, 자동 인식, deltafw .bin 파일 올리기. 순정이나 다른 펌웨어로 돌아가는 방법은 다른 탭과 같습니다
- **중계기 보관함**: 「로케이터」 열은 계속 보이지만 행에서 더 이상 편집하지 않습니다. 로케이터는 중계기의 옆 패널에서 고칩니다

### 참고
- 새 기능은 모의 무전기로 검증했습니다(TEMPRA는 제작자의 CHIRP 모듈로도, deltafw는 펌웨어 소스로 확인). 실제 무전기로는 아직 검증하지 않았습니다. 먼저 읽기만 하세요.

## IU0VYT Flash 4.72.0

### 새 기능
- **중계기 보관함**: 보관함 표와 «중계기를 보관함으로 가져오기» 창에 «로케이터» 열 추가. 로케이터는 가져오기 전에도 두 번 클릭해 직접 고칠 수 있습니다
- **TEMPRA 펌웨어를 넣은 Bajeton BJ-8300**: tempraturbo의 비순정 펌웨어(V3.8T부터 V4.6T)용 새 탭: 채널, 뱅크 16개(«뱅크» 열: 한 채널이 여러 뱅크에 속할 수 있음), 뱅크 이름과 설정. .anc 파일로 TEMPRA 업데이트 및 순정 펌웨어로 복귀
- **비순정 펌웨어마다 탭 하나**: Quansheng UV-K5 / UV-K6 / UV-5R Plus의 F4HWN, egzumer, IJV V3, UV-K1 / UV-K5 V3의 F4HWN Fusion과 IJV V4, V5, V6, TIDRADIO TD-H8의 nicsure 수정판: 각 탭이 자기 펌웨어의 채널, 설정, 펌웨어를 관리합니다
- **«클론 모드»의 Kenwood TM-D710과 TM-D710G**: 무전기 설정(66개 항목)

### 참고
- TEMPRA 탭은 시뮬레이션 무전기와 제작자의 CHIRP용 모듈(케이블상의 바이트가 동일)로 검증했으며, 실제 무전기에서는 아직 시험하지 않았습니다: 먼저 읽기만 하세요.

## IU0VYT Flash 4.71.0

### 새 기능
- **Ferrite 및 Hiram을 올린 Radtel RT-950 Pro, “Local zone”**: 채널 표에 새 열 “로케이터”: 중계기 위치(로케이터 또는 위도와 경도)를 케이블로 읽고 쓰며, 무전기는 이 값으로 가까운 중계기 존을 만듭니다. 중계기 보관함에서 보낸 중계기는 목록의 로케이터(예: IK2ANE 목록의 “QRA (L)oc” 열)를 함께 가져갑니다
- **Ferrite와 Hiram의 설정**: 새 항목 “고정 위치”(로케이터 또는 좌표): GPS가 잡히지 않을 때 무전기가 사용합니다. “Local zone” 항목(끔, 10, 20, 30, 50, 80 km)은 이제 이 이름으로 표시됩니다
- **OpenGD77**: 펌웨어가 채널마다 보관하는 중계기 위치를 위한 같은 “로케이터” 열

### 참고
- 채널 위치는 모의 무전기에서 검증했으며 실제 무전기에서는 아직 시험하지 않았습니다. 먼저 읽기만 하세요.
