# IU0VYT Flash 4.50.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.50.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0)

IU0VYT Flash V.4.50.0（Microsoft Windows 10/11 用）

### 新機能
- **ポートが開かないときの「識別」**：検索はすぐに止まり、理由を表示します。以前はすべての試行を一瞬で終えて「175 回試行しても無線機を認識できません（0 秒）」で終わっていました（USB ハブにつないだケーブル、ユーザーからの報告）。「停止」はポートを待っている検索も止めるようになりました。以前は書き込みは中断できないと応答していました。
- **ほかの言語に残っていたイタリア語**：「無線機を認識できません…」というメッセージが半分イタリア語のままだったのを修正しました（ユーザーからの報告）。
- **Baofeng UV-5R5**：「UV-5RX (5RX)」タブの機種に加わりました。ユーザーがこのタブで読み込みと書き込みに成功しています。
- **モービル機、CHIRP のドライバーによる新しい 33 機種（チャンネルと設定）**：BTECH UV-2501、UV-2501+220、UV-5001、UV-25X2、UV-25X4、UV-50X2、GMRS-20V2、GMRS-50X1、GMRS-50V2；QYT KT-8900、KT-8900R、KT-UV980、KT-7900D、KT-8900D、KT-5800、KT-980 Plus、KT-WP12、KT-5000；WACCOM MINI-8900；Luiton LT-588UV；Anysecu WP-9900；Radioddity DB25-G；AnyTone AT-778UV、Retevis RT95、CRT Micron UV（VOX 版も）、Midland DBR2500、Yedro YC-M04VUS。
- **Kenwood、新しいモービル機 6 機種**：TM-271、TM-281、TM-471、TM-V71、TM-D710、TM-D710G。PC 端子から 1 チャンネルずつプログラムします（チャンネルのみ）。
- ギャラリー：58 ブランド 744 機種（チャンネル対応 694、設定対応 633）。

### 注意
- 新しい機種はいずれも実機では未確認です。まず読み込みだけを行ってください。同じファミリーの別の機種として応答する無線機は手動で選びます。
- Kenwood TM-V71 / TM-D710：1000 チャンネルの読み込みには数分かかります。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、986 件の構造比較と CHIRP と同一の 413 件の読み込み / 書き込み。
