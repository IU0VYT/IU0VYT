# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.62.0

### 새 기능
- **RT-950 Pro: 모든 펌웨어를 안정 버전에서도 사용 가능**: 메모리 전체 복사와 복원, 순정 펌웨어·nicFW950·Ferrite 사이의 전환, .ffw 파일의 파트 기록은 더 이상 테스트 기능이 아닙니다. 제작자가 2026년 12월 15일에 실제 RT-950 Pro에서 시험했고 모두 첫 시도에 성공했습니다
- **RT-950 Pro의 펌웨어 창**: Ferrite 파트 버튼 옆에 설명 추가(.ffw 파일을 선택한 뒤 활성화됨), 서비스 펌웨어 «Backup & Restore»에 대한 주의(필요하지 않으면 기록하지 말 것, 그리고 해결 방법), .ffw 파일의 안내문 갱신
- **Ferrite에서 파생된 펌웨어(예: Hiram)**: 무전기를 «비공식 빌드»로 인식하고 채널만 다룹니다. 설정은 위치가 다를 수 있으므로 읽지도 기록하지도 않습니다. Ferrite 제작자의 서명이 없는 .ffw 파일은 기록하지 않습니다
- **백업 복사본**: 케이블 창에 새 버튼 «백업 복사본 내보내기…»: 복사본의 사본을 원하는 곳에 저장하고 다시 읽어 비교합니다. 원본은 원래 폴더에 그대로 남습니다
- **번역과 라이선스**: RT-950 Pro 펌웨어 창의 모든 문구가 이제 12개 언어로 번역되었습니다. AUTHORS_AND_LICENSES는 nicFW950, Ferrite, Hiram, K5TOOL 프로젝트에서 무엇을 가져왔는지(기술적 사실만, 코드 없음)와 Ferrite가 PolyForm Noncommercial 라이선스라는 점을 정확히 밝힙니다. Quansheng: 5 시리즈 부트로더가 있는 무전기를 인식하고 프로그램이 분명한 메시지와 함께 멈춥니다
- 갤러리: 64개 브랜드 812개 모델(채널 762, 설정 676).

### 참고
- RT-950 Pro의 기능은 제작자가 4.61.0으로 실제 무전기(순정 펌웨어 V0.30, nicFW950, Ferrite 0.9.12)에서 시험했습니다. 이 버전의 새 기능(Ferrite 파생 펌웨어, 복사본 내보내기, 5 시리즈 부트로더)은 모의 무전기에서 확인했습니다. Hiram은 실제 무전기에서 시험하지 않았습니다.
- 패키지에는 어떤 펌웨어도 들어 있지 않습니다. 파일은 각 제작자의 페이지에서 내려받으며 해당 라이선스가 그대로 적용됩니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 전체 테스트 통과: 일반 부분, 구조 비교 1217건과 CHIRP과 동일한 읽기 / 쓰기 504건.
