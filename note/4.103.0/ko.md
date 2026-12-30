# IU0VYT Flash 4.103.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.103.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.103.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.103.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.103.0

### 새 기능
- **Retevis (Ailunce) HD1 및 HD2: 새 무전기**: 아날로그 및 DMR 채널 3000개를 만들고 수정하고 삭제할 수 있습니다. «구역», «색상 코드», «슬롯», «연락처» 열이 있으며, 설정에는 DMR ID와 무전기 이름, 스켈치, 음성 안내, 구역 이름이 있습니다. 프로토콜과 메모리는 자유 출처(qdmr)에서 얻었습니다.
- **Retevis RT73, Radioddity DB25-D, Retevis RB22(Kydera 계열): 새 무전기**: RT73과 DB25-D는 무전기에 이미 있는 채널을 수정할 수 있습니다(이름, 주파수, 출력, 대역폭, 수신 전용, 톤). RB22는 지금은 읽기 전용입니다.
- **Retevis RA619(PMR446): 새 무전기**: 무전기에 이미 있는 16개 채널의 주파수, 톤, 스캔. 제조사 프로그램에서 알아냈습니다.
- **DMR 채널: 탭의 색상 코드, 슬롯, 연락처**: 다음 모델에도 세 열이 추가되었습니다: TYT MD-UV380, MD-UV390, MD-2017, MD-9600, MD-380, MD-390, Baofeng DM-1701, Retevis RT84, RT3S, RT82, RT90, RT3, RT8, Zastone D900, DP880, Radtel RT-27D. «연락처» 열에는 그룹 번호, 개별 호출은 «P»와 번호, 전체 호출은 «*»를 입력하며, 무전기에 없는 연락처는 추가됩니다. «정렬» 메뉴에서도 이 값으로 정렬할 수 있습니다.
- 갤러리: 64개 브랜드 901개 모델(채널 850, 설정 771).

### 참고
- 새 무전기와 열은 아직 실제 무전기로 시험하지 않았습니다: 먼저 읽기만 하고, 첫 쓰기 뒤에는 무전기에서 채널, 구역, 연락처를 확인하세요.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 통과한 테스트: 전체 스위트(CHIRP와의 바이트 단위 비교 포함).
