# IU0VYT Flash 4.63.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.63.0

### 새 기능
- **RT-950 Pro, 새 선택 «다시 기록»**: 펌웨어 창에서 «업데이트», «교체»와 함께 «다시 기록»을 고르면 탭의 펌웨어(정품, nicFW950, Ferrite)를 같은 버전이라도 다시 넣습니다. 실수로 기록한 서비스 펌웨어 «Backup & Restore»에서 나오거나 실패한 기록을 바로잡는 방법입니다
- **더 단순한 펌웨어 창**: 설명과 캡션을 줄이고, 기술 메모와 반복 문장을 없앴으며, 서비스 펌웨어와 링크 상자를 접을 수 있게 했습니다
- **Hiram 및 Ferrite 파생 펌웨어**: 채널 외에 Ferrite와 공통인 설정도 관리합니다. 서명 없는 .ffw 파일(hiram-tx.ffw)은 Ferrite 탭에서 경고와 함께, 해시와 메모리 영역을 똑같이 확인한 뒤 기록할 수 있습니다
- **시리즈 5 부트로더가 있는 Quansheng UV-K5**: 자유 소프트웨어 K5TOOL(GNU GPL v3)이 공개한 프로토콜에 따라 암호화 전송으로 펌웨어 업데이트
- **개인정보**: «Info» 탭의 안내와 PRIVACY.md 파일: 프로그램은 데이터를 수집하지 않습니다. 시작 시 업데이트 확인을 끌 수 있습니다. 결함을 알려 준 사람의 이름을 코드 주석에서 삭제했습니다
- 갤러리: 64개 브랜드 812개 모델(채널 762, 설정 676).

### 참고
- 새 기능은 모의 무전기에서 검증했습니다. 실제 Hiram 파일은 프로그램으로 확인했지만, Hiram과 시리즈 5 부트로더는 실제 무전기에서 시험하지 않았습니다. 먼저 읽기만 해 보세요.
- 패키지에는 어떤 펌웨어도 들어 있지 않습니다. 파일은 각 제작자의 페이지에서 내려받으며 해당 라이선스가 그대로 적용됩니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 1217건과 CHIRP과 동일한 읽기 / 쓰기 504건.
