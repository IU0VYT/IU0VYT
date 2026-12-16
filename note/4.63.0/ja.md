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
<td align="center"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub><b>日本語</b></sub></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

IU0VYT Flash V.4.63.0（Microsoft Windows 10/11 用）

### 新機能
- **RT-950 Pro、新しい選択肢「再書き込み」**：ファームウェアのウィンドウで、「更新」「置き換える」に加えて「再書き込み」を選ぶと、タブのファームウェア（純正、nicFW950、Ferrite）を同じバージョンでも書き戻せます。誤って書き込んだサービス用ファームウェア「Backup & Restore」から抜けるとき、または失敗した書き込みを直すときに使います
- **ファームウェアのウィンドウを簡素化**：説明と注記を短くし、技術的な注記や繰り返しの文を削除、サービス用ファームウェアとリンクの枠を折りたたみ式に
- **Hiram と Ferrite の派生ファームウェア**：チャンネルに加えて Ferrite と共通の設定も扱います。署名のない .ffw ファイル（hiram-tx.ffw）は Ferrite のタブから、警告付きで、ハッシュとメモリ領域の同じ確認を行って書き込めます
- **シリーズ 5 ブートローダーの Quansheng UV-K5**：フリーソフト K5TOOL（GNU GPL v3）が公開しているプロトコルに従い、暗号化転送でファームウェアを更新
- **プライバシー**：「Info」タブの注記と PRIVACY.md ファイル：プログラムはデータを収集しません。起動時の更新確認は無効にできます。不具合を報告した人の名前をコードのコメントから削除しました
- ギャラリー：64 ブランド 812 機種（チャンネル対応 762、設定対応 676）。

### 注意
- 新機能は模擬無線機で検証済みです。実際の Hiram のファイルはプログラムで確認しましたが、Hiram とシリーズ 5 ブートローダーは実機では未確認です。まず読み取りだけを試してください。
- パッケージにファームウェアは含まれていません。ファイルは各作者のページからダウンロードするもので、それぞれのライセンスが適用されます。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、1217 件の構造比較と CHIRP と同一の 504 件の読み込み / 書き込み。
