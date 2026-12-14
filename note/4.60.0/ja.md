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
<td align="center"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub><b>日本語</b></sub></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

IU0VYT Flash V.4.60.0（Microsoft Windows 10/11 用）

### 新機能
- **Radtel RT-950 Pro と Ferrite 0.9.12**：Ferrite カードから接続するたびに表示されていた「無線機のバージョンが不明」エラーを修正（チャンネル、設定、.ffw ファイルの各パート）
- **RT-950 Pro、メモリ全体コピーの復元**：最初の試行でエラーになって終わることがなくなりました。サービス用ファームウェアは最後の保存を確認しないため、プログラムが書き込んだすべてのブロックを読み直して確認し、自動的に完了します（テスト版の機能）
- **RT-950 Pro、テスト版でのファームウェア切り替え**：純正ファームウェア、nicFW950、Ferrite をどの方向にも切り替え可能。手順を一つずつ案内し、短い説明を開く小さな「i」ボタンを備え、Ferrite が関わる切り替えの前にはプログラムがメモリ全体コピーを確認します。安定版では純正と nicFW950 の間の切り替えのみです
- ギャラリー：64 ブランド 812 機種（チャンネル対応 762、設定対応 676）。

### 注意
- Ferrite が関わる切り替えと全体コピーの復元はテスト機能です。テスト版にのみ表示され、シミュレートした無線機で検証済みです。実機での試験は進行中です。
- テスト機能の新しい文言はイタリア語と英語です。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、1217 件の構造比較と CHIRP と同一の 504 件の読み込み / 書き込み。
