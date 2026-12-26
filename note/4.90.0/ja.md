# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0（Microsoft Windows 10/11 用）

### 新機能
- **Retevis、新しい無線機11機種**：RB37、RB637、RB689、RT48H、RT648H、RT46、C5B、C65B、RT86S（PMR446）と RT86A の欧州版、車載機 R1：チャンネルと設定。プロトコルとメモリーはメーカーのソフトから解析しました。
- **Radtel と Baofeng、新しい無線機7機種**：Radtel KDC70 (KD-C1 Plus)、RT12、RT-67 (H300)、A09、N1 / RT519A、RT88、Baofeng BF-V1。チャンネルと設定（プログラミング用パスワードがある機種ではそれも）。
- **Retevis RB68 と RB668**：設定（スケルチ、TOT、スキャン、音声ガイド、VOX、サイドキーの4つの機能）とプログラミング用パスワードにも対応しました。
- **Retevis RT21 系の修正**：RB626、RB89、RT86、RT86S、RT86A、RB28B、RB628B でチャンネルを削除または移動すると、無線機の一部の設定（スケルチ、TOT、音声ガイド）が変わっていました：修正しました。RT86A：チャンネルのスキャンと出力を誤った位置で読み書きしていました（CHIRP にも同じ誤りがあります）。出力は3段階になりました。RT86S：VOX のレベルと遅延を正しい位置に直しました。
- ギャラリー：64 ブランド 873 機種（チャンネル対応 824、設定対応 737）。

### 注意
- 新しい無線機は模擬無線機で試験し、メーカーのソフトと照合しましたが、実機ではまだ試していません。最初は読み込みだけを行ってください。
- このプログラムの以前のバージョンで RT86A を設定した場合は、変更する前にケーブルでもう一度読み込んでください：スキャンと出力の表示が変わります。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
