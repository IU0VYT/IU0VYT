# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.48.0

### 새 기능
- **백업 후 쓰기**: «먼저 무전기를 읽고 백업 저장»을 선택하면 쓰기가 곧바로 «무전기가 응답하지 않습니다»로 끝날 수 있었습니다. 일부 무전기는 연결할 때마다, 읽기만 한 뒤에도 다시 시작합니다(Baofeng UV-5R III와 UV-5R5에서 확인, 사용자 두 명이 알려 줌). 이제 프로그램은 무전기가 다시 준비될 때까지 기다렸다가 다시 시도합니다(최대 45초). 이 수정은 모든 무전기에 적용됩니다.
- **인터페이스 언어**: 다른 12개 언어에 남아 있던 이탈리아어를 없앴습니다: 오류 메시지, 읽기·쓰기 창의 제목, 진행 표시줄(«읽는 중… 90%»).
- **Retevis, 제조사 프로그램에서 가져온 새 모델 8종**: RT17, RT617, RT67, RT667, RB635, RT618(채널과 설정); B3S와 B63S(채널과 설정 9개).
- **프로그래밍 비밀번호**: Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000, Baofeng BF-T17 / BF-T18 / GT-18 계열에서 더 이상 읽기와 쓰기를 막지 않습니다. 비밀번호는 그대로 남습니다.
- **Baofeng UV-5R5**: 이제 모델 목록의 UV-5R 탭에 있습니다.
- 갤러리: 54개 브랜드 705개 모델(채널 655, 설정 604).

### 참고
- 백업 후 쓰기 수정은 시뮬레이션 무전기로 시험했으며, 실제 무전기로는 아직 시험하지 않았습니다.
- Retevis 8개 모델은 모두 실제 무전기로 시험하지 않았습니다: 먼저 읽기만 하세요. B3S와 B63S는 Baofeng UV-5R처럼 응답합니다: 탭은 직접 선택해야 합니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 915건과 CHIRP과 동일한 읽기 / 쓰기 380건.
