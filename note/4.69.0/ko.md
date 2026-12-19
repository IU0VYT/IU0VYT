# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 릴리스 페이지(영어), 내려받기 포함: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

Microsoft Windows 10/11용 IU0VYT Flash V.4.69.0

### 새 기능
- **보안: CodeQL 경고 수정 (5/6)**: RT-950 Pro 메모리 전체 복사의 복원은 사용자가 선택한 파일만 읽으며, 요청과 함께 전송된 경로는 사용하지 않습니다. 테스트용 빌드(Linux)에서는 모의 서버 주소가 이 컴퓨터를 가리킬 때만 허용됩니다. 번역 테스트 도구는 더 이상 명령줄에서 폴더와 언어를 받지 않습니다
- 갤러리: 64개 브랜드 820개 모델(채널 770, 설정 684).

### 참고
- 사용 방법은 바뀌지 않습니다. 메모리 전체 복사는 이전과 같이 복원됩니다.
- 이 프로그램은 독립적이며 무전기 제조사와 관계가 없습니다.
- 테스트 통과: 테스트 모음의 일반 부분. 무전기 드라이버는 4.68.0과 비교해 바뀌지 않았습니다(CHIRP와의 비교는 다시 하지 않음).

---

이 버전에는 별도의 안정 릴리스가 없었던 4.68.0의 새 기능도 들어 있습니다. 내용은 다음과 같습니다.

## IU0VYT Flash 4.68.0

### 새 기능
- **CHIRP 드라이버를 사용하는 새 무전기 4종**: 4 m 대역 차량용 무전기 AnyTone AT-5189(채널 250개), Wouxun KG-989G(GMRS, 채널 400개), Retevis RB48 Plus(GMRS, 고정 주파수 채널 30개), WLN KD-C1T(PMR446, 채널 16개). 채널과 설정 지원
- **2026년 12월 CHIRP에 맞춤**: Yaesu VX-6(12.5 kHz 스텝의 주파수), FTM-300DR과 FTM-150(항공 대역의 8.33 kHz 채널, 12.75 MHz를 넘는 오프셋, 일본어 문자가 들어간 이름. FTM-150은 이제 R 버전에도 쓰이며 이름은 8자, 수신은 550 MHz까지), Kenwood TH-D74, TH-D75, TM-D750(TM-D750에서 협대역 FM과 DR 모드가 이제 올바른 값으로 기록됨)
- **Ferrite와 Hiram: 펌웨어 변경 후의 SSB 모듈**: Ferrite와 Hiram으로 가는 안내 절차가 마지막 단계에서 SSB 모듈 설치를 알려 줍니다. 정품 펌웨어로 돌아갈 때마다 무전기에서 지워지기 때문입니다(RT-950 Pro에서 확인)
- **Hiram을 실제 무전기에서 시험**: 카드에서 «시험하지 않음» 안내를 뺐습니다. 채널, 구역, SSB 모듈, 펌웨어 변경을 제작자가 RT-950 Pro에서 시험했습니다

### 참고
- 새 무전기 4종은 모의 무전기에서 검증하고 CHIRP와 바이트 단위로 비교했습니다. 실제 무전기에서 시험한 것은 없습니다. 먼저 읽기만 하십시오.
- Kenwood TM-D750: 이전 버전으로 기록한 협대역 FM 또는 DR 모드 채널은 확인한 뒤 다시 기록하십시오.
