# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0（Microsoft Windows 10/11 用）

### 新機能
- **セキュリティ：CodeQL の警告を修正 (5/6)**：RT-950 Pro のメモリ全体のコピーの復元は、ユーザーが選んだファイルだけを読み込み、リクエストで送られたパスは使いません。テスト用ビルド（Linux）では、模擬サーバーのアドレスはこのコンピューターを指す場合だけ受け付けます。翻訳のテスト環境は、フォルダーと言語をコマンドラインから受け取らなくなりました
- ギャラリー：64 ブランド 820 機種（チャンネル対応 770、設定対応 684）。

### 注意
- 使い方は変わりません。メモリ全体のコピーの復元は以前と同じです。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- テスト合格：テストスイートの一般部分。無線機のドライバーは 4.68.0 から変わっていません（CHIRP との比較は再実行していません）。

---

このバージョンには、単独の安定版リリースがなかった 4.68.0 の新機能も含まれます。以下に記載します。

## IU0VYT Flash 4.68.0

### 新機能
- **CHIRP のドライバーによる新しい無線機 4 機種**：4 m バンド用モービル機 AnyTone AT-5189（250 チャンネル）、Wouxun KG-989G（GMRS、400 チャンネル）、Retevis RB48 Plus（GMRS、固定周波数の 30 チャンネル）、WLN KD-C1T（PMR446、16 チャンネル）。チャンネルと設定に対応
- **2026 年 12 月の CHIRP に合わせた更新**：Yaesu VX-6（12.5 kHz ステップの周波数）、FTM-300DR と FTM-150（航空バンドの 8.33 kHz チャンネル、12.75 MHz を超えるオフセット、日本語文字を含む名前。FTM-150 は R 版にも対応し、名前は 8 文字、受信は 550 MHz まで）、Kenwood TH-D74、TH-D75、TM-D750（TM-D750 ではナロー FM と DR モードが正しい値で書き込まれるようになりました）
- **Ferrite と Hiram：ファームウェア変更後の SSB モジュール**：Ferrite と Hiram への案内付き手順の最後のステップで、SSB モジュールのインストールを促します。純正ファームウェアに戻すたびに無線機から消えるためです（RT-950 Pro で確認）
- **Hiram を実機で試験**：カードから「未検証」の注意書きを外しました。チャンネル、ゾーン、SSB モジュール、ファームウェアの変更を作者が RT-950 Pro で試験しました

### 注意
- 新しい 4 機種はシミュレートした無線機で検証し、CHIRP とバイト単位で比較しています。いずれも実機では未検証です。まず読み取りだけを行ってください。
- Kenwood TM-D750：以前のバージョンで書き込んだナロー FM または DR モードのチャンネルは、確認して書き直してください。
