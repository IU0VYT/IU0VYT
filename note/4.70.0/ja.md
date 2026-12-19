# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0（Microsoft Windows 10/11 用）

### 新機能
- **Dondji ファームウェアの Quansheng UV-K5 / UV-K6 V3**：CHIRP ドライバーによる新しいタブ：1024 チャンネル、名前は漢字も使用可。書き込むのはチャンネルだけで、設定と校正データは決して書き込みません
- **「クローンモード」の Kenwood TM-D710 と TM-D710G**：CHIRP ドライバーによる新しい「全体コピー」タブを 2 つ追加（1 チャンネルずつ読み取るタブと併用）：メモリー全体を一度に読み書き。1000 チャンネル、トーン、DCS、送信周波数の個別設定。無線機から読み取った設定はそのまま書き戻されます
- **ホームタブ**：ブランド枠の 2 体のインベーダーを、サイトのホームページと同じ 2 台の小さな無線機に変更
- **セキュリティ**：翻訳のテストベンチから「eval」を削除（CodeQL 警告 64 番）
- ギャラリー：64 ブランド 820 機種（チャンネル対応 770、設定対応 684）。

### 注意
- 3 つの新しいタブはシミュレートした無線機で検証し、CHIRP とバイト単位で比較しています。実機での確認はまだありません。まず読み取りだけを行ってください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
