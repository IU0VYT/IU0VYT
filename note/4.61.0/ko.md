# IU0VYT Flash 4.61.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.61.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.61.0

### 새 기능
- **RT-950 Pro, 전체 메모리 복사본 복원**: 첫 번째 시도에서 성공합니다. 블록의 최종 확인을 이제 쓰기 직후에 합니다. 이전에는 대기 후에 확인했는데, 그 사이 서비스 펌웨어가 처음 속도로 돌아가 무전기가 응답하지 않는 것처럼 보였습니다(시험판 기능)
- **Ferrite가 들어 있는 RT-950 Pro**: 「식별」과 자동 식별이 무전기를 인식합니다. 이전에는 탭을 직접 골라야 했고 「장치가 응답하지만 읽을 수 없습니다」라는 알림이 나타났습니다
- **탭이 이미 열려 있을 때의 「식별」**: nicFW950 또는 Ferrite가 들어 있는 RT-950 Pro와 nicFW 무전기는 전체 메모리를 다시 읽지 않고 짧은 확인만으로 충분합니다
- **RT-950 Pro의 펌웨어 창**: 서비스 펌웨어 「Backup & Restore」 안내 상자(언제 필요한지, 사용 방법, 내려받기 버튼), 순정 펌웨어·nicFW950·Ferrite·서비스 펌웨어의 최신 버전을 내려받을 수 있는 페이지 링크, 「로그 복사」 버튼 추가. 한 번의 복원은 한 번의 펌웨어 교체에만 유효합니다
- 갤러리: 64개 브랜드 812개 모델(채널 762, 설정 676).

### 참고
- 전체 복사본 복원과 Ferrite가 관련된 단계는 계속 시험 기능입니다. 제작자가 4.60.0으로 실제 RT-950 Pro에서 시험했으며, 이번 버전의 수정은 실제 무전기처럼 동작하는 모의 무전기에서 확인했습니다.
- 펌웨어 창의 새 문구는 이탈리아어와 영어입니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 1217건과 CHIRP과 동일한 읽기 / 쓰기 504건.
