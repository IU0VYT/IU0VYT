# IU0VYT Flash 4.99.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.99.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0)

IU0VYT Flash V.4.99.0（Microsoft Windows 10/11 用）

### 新機能
- **Retevis RT27 (PMR446)**：新しいカード。メーカーのプログラムから作成：16 チャンネル（出力、帯域幅、トーン、スキャン）。各チャンネルの最後の 3 バイトは無線機の工場調整値によって決まり、メーカーのプログラムと同じ方法で計算します。そのため、ファイルは読み込んだ元の無線機にのみ書き込めます。その他の設定と調整値には手を加えません。
- **設定内のパスワード（CHIRP と同じ）**：Kenwood TM-D710 と TM-D710G（クローンモード）：電源投入時のパスワードとそのスイッチ。パスワードが空のときはスイッチが自動的にオフになります。Baofeng K6 / K63 と Radtel RT-880G：電源投入時のパスワード（スイッチは以前からありました）。
- ギャラリー：64 ブランド 892 機種（チャンネル対応 843、設定対応 757）。

### 注意
- RT27 のカードと新しい項目は、まだ実機では未確認です。まず読み込みだけを行ってください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
