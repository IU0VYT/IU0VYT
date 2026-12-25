# IU0VYT Flash 4.85.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.85.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.85.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.85.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.85.0

### 새 기능
- **Icom IC-F621-2**: 업무용 UHF 차량용 무전기(440-490 MHz), CHIRP 드라이버 사용: 채널 256개, 이름 10자, 송신 톤과 수신 톤은 서로 독립, 설정 68개(키, 표시, 비프, 스켈치, 타이머, 스크램블러). CHIRP와 같이 무전기의 뱅크는 256채널 하나로 합쳐집니다.
- **Retevis RB68 / RB668**: 채널(16개, 이름 없음), 프로토콜은 제조사 프로그램에서 알아냈습니다. 이미 설정된 프로그래밍 비밀번호가 있어도 읽기와 쓰기는 멈추지 않습니다. 현재는 설정을 지원하지 않습니다.
- **수정**: 설정에서 공백으로 채워진 여러 단어의 텍스트가 첫 공백까지만 읽혔습니다(Icom IC-T10의 주석). 이제 전체가 읽힙니다.
- 갤러리: 64개 브랜드 850개 모델(채널 800, 설정 709).

### 참고
- IC-F621-2, RB68, RB668은 가상 무전기로 시험했습니다(IC-F621-2는 CHIRP와 바이트 단위 비교도, RB68 / RB668은 제조사의 출고 파일로도 확인). 실제 무전기로는 아직 시험하지 않았습니다: 처음에는 읽기만 하세요.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 통과한 테스트: 전체 스위트(CHIRP와의 바이트 단위 비교 포함).
