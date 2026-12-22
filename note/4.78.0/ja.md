# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub><b>日本語</b></sub></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0（Microsoft Windows 10/11 用）

### 新機能
- **BARA を入れた Radtel RT-950 Pro、ファームウェア後の言語テキスト**：ファームウェアの書き込み直後にテキストの書き込みが自動で始まるとき（例：Ferrite から BARA への切り替え）に出ていたエラー「無線機の BARA ファームウェアは言語ファイルを使いません」を修正：再起動直後の無線機からのエラー行が何であっても、古すぎるファームウェアと見なしていました。現在は待機して再試行し、無線機の応答をログに記録します
- **Radtel RT-950 Pro、全体コピーの作成元**：全体コピーごとに、無線機にどのファームウェアが入っているときに作成したかを記憶し（作成元のタブ。手動で指定したコピーは質問します）、使用または復元の前に、Radtel の純正ファームウェアで作成したコピーでない場合は警告します
- **Kenwood TM-G707 と TM-V7**：2 機種のモービル機用の新しいタブ（無線機の電源を入れたままチャンネルを 1 つずつ読み書き。TM-V7 はバンドごとに 1 タブ）。レピーターのシフトも無線機に書き込みます
- ギャラリー：64 ブランド 831 機種（チャンネル対応 781、設定対応 701）。

### 注意
- BARA のテキストの修正と Kenwood の 2 機種は、シミュレートした無線機で確認済みで、実機ではまだ確認していません。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- テスト合格：一般部分とファームウェアのテスト。CHIRP との比較は繰り返していません（ドライバーは変更なし）。
