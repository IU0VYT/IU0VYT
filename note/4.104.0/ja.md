# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0（Microsoft Windows 10/11 用）

### 新機能
- **Retevis RT80：新しい無線機、読み込み専用**：チャンネルの周波数、トーン、名前を読み込み、保存したり他の無線機へコピーしたりできます。書き込みは無効のままです。プロトコルはメーカーのプログラムから解析しました。
- **DMR チャンネル：すべてのファミリーでカラーコード、スロット、コンタクト**：3 つの列が Baofeng RD-5R、DM-1801、DR-1801UV、DM-32UV、OpenGD77 と OpenUV380、AnyTone ファミリーと BTECH DMR-6X2、Retevis RT83、RT73、RB22、RT68D、RT668D、P4、P64、Radioddity DB25-D、Radtel RT-5D、Bajeton DM-5000 にも対応しました。無線機にないコンタクトは追加されます。
- **新しい「受信グループ」列**：DMR チャンネルが受信するグループをカンマ区切りの番号で入力します。TYT とその同型機（MD-UV380、MD-380 など）、Baofeng RD-5R と DM-1801、Retevis HD1 と HD2 が対象です。ないリストとコンタクトは追加されます。「並べ替え」メニューはグループでも並べ替えます。
- **Retevis RT73 と Radioddity DB25-D**：DMR チャンネルのコンタクトと、読み込み・書き込みのチェックサムに対応し、実機のメモリーで確認しました。
- **Retevis HD1 と HD2**：設定にその他の DMR ID を追加しました。HD1 では無線機の再起動後 10 秒待ってから書き込みます。
- **表へのエクスポートと DR-1801UV**：Excel と CSV のファイルに DMR の列も入ります。DR-1801UV では新しい DMR チャンネルがスロット 1 で作られます。
- ギャラリー：64 ブランド 902 機種（チャンネル対応 851、設定対応 771）。

### 注意
- 新しい列と RT80 はまだ実機で確認していません：まず読み込みだけにしてください。最初の書き込みの後は、無線機でチャンネル、コンタクト、リストを確認してください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
