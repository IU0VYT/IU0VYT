# IU0VYT Flash 4.50.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.50.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.50.0

### 새 기능
- **포트가 열리지 않을 때의 '식별'**: 검색이 바로 멈추고 이유를 알려 줍니다. 전에는 모든 시도를 순식간에 지나가고 '175회 시도 후에도 무전기를 인식하지 못했습니다(0초)'로 끝났습니다(USB 허브에 연결한 케이블, 사용자 제보). '중지'는 이제 포트를 기다리는 검색도 멈춥니다. 전에는 쓰기는 중단할 수 없다고 응답했습니다.
- **다른 언어에 남아 있던 이탈리아어**: '무전기를 인식하지 못했습니다…' 메시지가 절반은 이탈리아어로 남던 문제를 고쳤습니다(사용자 제보).
- **Baofeng UV-5R5**: 이제 'UV-5RX (5RX)' 탭의 모델에 포함됩니다. 한 사용자가 이 탭으로 읽기와 쓰기에 성공했습니다.
- **차량용 무전기, CHIRP 드라이버를 쓰는 새 모델 33종(채널과 설정)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1, GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12, KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV(VOX 버전 포함), Midland DBR2500, Yedro YC-M04VUS.
- **Kenwood, 새 차량용 무전기 6종**: TM-271, TM-281, TM-471, TM-V71, TM-D710, TM-D710G. PC 단자로 채널을 하나씩 프로그래밍합니다(채널만).
- 갤러리: 58개 브랜드 744개 모델(채널 694, 설정 633).

### 참고
- 새 모델은 모두 실제 무전기에서 시험하지 않았습니다. 먼저 읽기만 하세요. 같은 계열의 다른 모델로 응답하는 무전기는 직접 고릅니다.
- Kenwood TM-V71 / TM-D710: 채널 1000개를 읽는 데 몇 분이 걸립니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 986건과 CHIRP과 동일한 읽기 / 쓰기 413건.
