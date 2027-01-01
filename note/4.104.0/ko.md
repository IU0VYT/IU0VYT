# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.104.0

### 새 기능
- **Retevis RT80: 새 무전기, 읽기 전용**: 채널의 주파수, 톤, 이름을 읽어 저장하거나 다른 무전기로 복사할 수 있습니다. 쓰기는 꺼져 있습니다. 프로토콜은 제조사 프로그램에서 얻었습니다.
- **DMR 채널: 모든 계열에 색상 코드, 슬롯, 연락처**: 세 열이 Baofeng RD-5R, DM-1801, DR-1801UV, DM-32UV, OpenGD77과 OpenUV380, AnyTone 계열과 BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4, P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000에도 생겼습니다. 무전기에 없는 연락처는 추가됩니다.
- **새 «수신 그룹» 열**: DMR 채널이 듣는 그룹을 쉼표로 구분한 번호로 입력합니다. TYT와 같은 계열(MD-UV380, MD-380 등), Baofeng RD-5R과 DM-1801, Retevis HD1과 HD2가 대상입니다. 없는 목록과 연락처는 추가됩니다. «정렬» 메뉴는 그룹으로도 정렬합니다.
- **Retevis RT73과 Radioddity DB25-D**: DMR 채널의 연락처와 읽기·쓰기 체크섬을 실제 무전기의 메모리로 확인했습니다.
- **Retevis HD1과 HD2**: 설정에 그 밖의 DMR ID가 추가되었습니다. HD1은 무전기가 다시 시작된 뒤 10초를 기다렸다가 씁니다.
- **표 내보내기와 DR-1801UV**: Excel과 CSV 파일에 DMR 열도 들어갑니다. DR-1801UV에서 새 DMR 채널은 슬롯 1로 만들어집니다.
- 갤러리: 64개 브랜드 902개 모델(채널 851, 설정 771).

### 참고
- 새 열과 RT80은 아직 실제 무전기로 시험하지 않았습니다: 먼저 읽기만 하세요. 처음 쓴 뒤에는 무전기에서 채널, 연락처, 목록을 확인하세요.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 통과한 테스트: 전체 스위트(CHIRP와의 바이트 단위 비교 포함).
