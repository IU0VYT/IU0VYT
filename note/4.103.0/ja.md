# IU0VYT Flash 4.103.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.103.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.103.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.103.0)

IU0VYT Flash V.4.103.0（Microsoft Windows 10/11 用）

### 新機能
- **Retevis (Ailunce) HD1 と HD2：新しい無線機**：アナログと DMR の 3000 チャンネルを作成・変更・削除できます。「ゾーン」「カラーコード」「スロット」「コンタクト」の列があり、設定には DMR ID と無線機の名前、スケルチ、音声アナウンス、ゾーン名があります。プロトコルとメモリーはフリーの情報源（qdmr）によります。
- **Retevis RT73、Radioddity DB25-D、Retevis RB22（Kydera ファミリー）：新しい無線機**：RT73 と DB25-D では、無線機にすでにあるチャンネルを変更できます（名前、周波数、出力、帯域幅、受信のみ、トーン）。RB22 は今のところ読み込み専用です。
- **Retevis RA619（PMR446）：新しい無線機**：無線機にすでにある 16 チャンネルの周波数、トーン、スキャン。メーカーのプログラムから割り出しました。
- **DMR チャンネル：タブにカラーコード、スロット、コンタクト**：次の機種にも 3 つの列が加わりました：TYT MD-UV380, MD-UV390, MD-2017, MD-9600, MD-380, MD-390, Baofeng DM-1701, Retevis RT84, RT3S, RT82, RT90, RT3, RT8, Zastone D900, DP880, Radtel RT-27D。「コンタクト」列にはグループ番号、個別呼び出しは「P」と番号、一斉呼び出しは「*」を入力します。無線機にないコンタクトは追加されます。「並べ替え」メニューでもこれらの項目で並べ替えられます。
- ギャラリー：64 ブランド 901 機種（チャンネル対応 850、設定対応 771）。

### 注意
- 新しい無線機と列は実機では未確認です。まず読み込みだけにして、最初の書き込みのあとは無線機でチャンネル、ゾーン、コンタクトを確認してください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
