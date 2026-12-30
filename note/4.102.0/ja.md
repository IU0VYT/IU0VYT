# IU0VYT Flash 4.102.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.102.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0)

IU0VYT Flash V.4.102.0（Microsoft Windows 10/11 用）

### 新機能
- **ファームウェアのウィンドウ**：作業が終わっても開いたままになり、「↩ ファームウェアの管理に戻る」と「閉じる」のボタンが表示されます。複数の手順からなる作業（たとえば Ferrite への切り替え）でも、手順ごとに開き直す必要はありません。ファームウェアを Ferrite または Hiram に置き換える場合は、元のタブからも「📡 SSB モジュールをインストール…」ボタンが表示されます。
- **Kenwood TH-F6A, TH-F7E, TH-G71, TH-D7, TH-D7G, TM-D700：無線機の設定**：TH-F6A と TH-F7E は 31 項目、TH-G71 は 13 項目、TH-D7 は 69 項目、TH-D7G は 92 項目、TM-D700 は 115 項目。PC コマンドで読み書きします。書き込み時は変更した項目だけを送信します。無線機が設定コマンドに応答しない場合でも、チャンネルは読み込まれます。
- **Baojie BJ-UV55：無線機の設定**：64 項目。
- **Baofeng BF-T9 と Retevis H777D（PMR と FRS）：無線機の設定**：BF-T9 は 14 項目、H777D は 20 項目。メーカーのプログラムから調べたものです。H777D では無線機を読み込んだ後にのみ書き込まれます。
- ギャラリー：64 ブランド 895 機種（チャンネル対応 844、設定対応 769）。

### 注意
- 新しい設定は実機ではまだ確認していません。まず読み込みだけを行い、その後、害のない項目を 1 つだけ（たとえばキー操作音）変更してください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
