# IU0VYT Flash 4.60.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.60.0

### 새 기능
- **Radtel RT-950 Pro와 Ferrite 0.9.12**: Ferrite 카드에서 연결할 때마다 나타나던 “무전기 버전을 알 수 없음” 오류 수정(채널, 설정, .ffw 파일의 각 부분)
- **RT-950 Pro, 전체 메모리 사본 복원**: 첫 번째 시도에서 오류로 끝나지 않습니다. 서비스 펌웨어가 마지막 저장을 확인해 주지 않으므로 이제 프로그램이 기록한 모든 블록을 다시 읽어 확인한 뒤 스스로 완료합니다(테스트 버전 기능)
- **RT-950 Pro, 테스트 버전의 펌웨어 전환**: 순정 펌웨어, nicFW950, Ferrite 사이를 모든 방향으로 전환할 수 있으며, 단계별 안내 절차와 짧은 설명을 여는 작은 “i” 버튼이 있고, Ferrite가 관련된 전환 전에는 프로그램이 전체 메모리 사본을 확인합니다. 안정 버전에서는 순정과 nicFW950 사이의 전환만 유지됩니다
- 갤러리: 64개 브랜드 812개 모델(채널 762, 설정 676).

### 참고
- Ferrite가 관련된 전환과 전체 사본 복원은 테스트 기능입니다. 테스트 버전에서만 표시되며 시뮬레이션 무전기로 검증했습니다. 실제 무전기 시험은 진행 중입니다.
- 테스트 기능의 새 문구는 이탈리아어와 영어로 제공됩니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 1217건과 CHIRP과 동일한 읽기 / 쓰기 504건.
