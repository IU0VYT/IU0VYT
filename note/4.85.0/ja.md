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
<td align="center"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub><b>日本語</b></sub></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.85.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.85.0)

IU0VYT Flash V.4.85.0（Microsoft Windows 10/11 用）

### 新機能
- **Icom IC-F621-2**：業務用 UHF 車載無線機（440-490 MHz）、CHIRP のドライバー使用：256 チャンネル、名前は 10 文字、送信トーンと受信トーンは独立、設定 68 項目（キー、表示、ビープ、スケルチ、タイマー、スクランブラー）。CHIRP と同じく、無線機のバンクは 256 チャンネルの 1 つにまとめられます。
- **Retevis RB68 / RB668**：チャンネル（16、名前なし）。プロトコルはメーカーのプログラムから調べました。すでにプログラミング用パスワードがあっても、読み込みと書き込みは止まりません。今のところ設定には対応していません。
- **修正**：設定で、空白で埋められた複数語のテキストが最初の空白までしか読まれませんでした（Icom IC-T10 のコメント）。全体が読まれるようになりました。
- ギャラリー：64 ブランド 850 機種（チャンネル対応 800、設定対応 709）。

### 注意
- IC-F621-2、RB68、RB668 は模擬無線機でテスト済みです（IC-F621-2 は CHIRP とのバイト単位の比較も、RB68 / RB668 はメーカーの出荷時ファイルでも確認）。実機では未確認です。最初は読み込みだけにしてください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
