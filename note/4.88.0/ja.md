# IU0VYT Flash 4.88.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.88.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.88.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.88.0)

IU0VYT Flash V.4.88.0（Microsoft Windows 10/11 用）

### 新機能
- **Retevis RT83**：DMR とアナログのハンディ機（64 ゾーン、各 16 チャンネル）。プロトコルはメーカーのプログラムから調べました。10 文字の名前を持つアナログと DMR の 1024 チャンネル、ゾーン名、8 個の一般設定（スケルチ、VOX、送信時間制限、バッテリーセーブとその遅延、バックライト、キーロック、言語）。まだ存在しないゾーンにチャンネルを入れると、足りないゾーンが作成されます。コンタクト、グループ、キー、スキャンリスト、パスワードは無線機のまま変わりません。
- **レピーターとチャンネルのコピー**：Retevis RT68D、RT668D、P4、P64、Kenwood NX-700 / NX-800、Yaesu FT-7100M では、アーカイブのレピーターや別の無線機から取ったチャンネルが必ず除外されていました（「チャンネルはコピーしていません」）。修正しました。
- ギャラリー：64 ブランド 857 機種（チャンネル対応 807、設定対応 718）。

### 注意
- RT83 は、シミュレートした無線機とメーカーのプログラムの出荷時ファイルで確認済みですが、実機ではまだです。最初は読み出しだけを行ってください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
