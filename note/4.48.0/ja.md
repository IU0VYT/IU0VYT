# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0（Microsoft Windows 10/11 用）

### 新機能
- **バックアップ後の書き込み**：「まず無線機を読み込んでバックアップを保存する」を選ぶと、書き込みがすぐに「無線機が応答しません」で終わることがありました。接続のたびに、読み込みだけの後でも再起動する無線機があります（Baofeng UV-5R III と UV-5R5 で確認、2 人のユーザーから報告）。今は無線機の準備が整うまで待って再試行します（最長 45 秒）。この修正はすべての無線機に適用されます。
- **インターフェースの言語**：ほかの 12 言語に残っていたイタリア語を取り除きました：エラーメッセージ、読み込み・書き込みウィンドウのタイトル、進行状況の行（「読み込み中… 90%」）。
- **Retevis、メーカーのプログラムから調べた新しい 8 機種**：RT17、RT617、RT67、RT667、RB635、RT618（チャンネルと設定）、B3S と B63S（チャンネルと 9 項目の設定）。
- **プログラミング用パスワード**：Radtel RT-13、RT-830、RT-850、RT-69 GPS、RT-4D、RT-6D、RT-1000 Pro、Bajeton DM-5000、Baofeng BF-T17 / BF-T18 / GT-18 ファミリーで、読み込みも書き込みも止めなくなりました。パスワードはそのまま残ります。
- **Baofeng UV-5R5**：機種一覧に追加しました（UV-5R のタブ）。
- ギャラリー：54 ブランド 705 機種（チャンネル対応 655、設定対応 604）。

### 注意
- バックアップ後の書き込みの修正は、シミュレートした無線機で確認しましたが、実機ではまだ確認していません。
- Retevis の 8 機種はどれも実機では未確認です。まず読み込みだけにしてください。B3S と B63S は Baofeng UV-5R と同じ応答をします。タブは手動で選んでください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、915 件の構造比較と CHIRP と同一の 380 件の読み込み / 書き込み。
