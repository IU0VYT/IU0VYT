# IU0VYT Flash 4.61.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.61.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0)

IU0VYT Flash V.4.61.0（Microsoft Windows 10/11 用）

### 新機能
- **RT-950 Pro、メモリ全体コピーの復元**：1 回目で成功するようになりました。ブロックの最終確認を書き込み直後に行います。以前は待機の後に行っており、その間にサービスファームウェアが初期速度に戻るため、無線機が応答しないように見えていました（テスト版の機能）
- **Ferrite を入れた RT-950 Pro**：「識別」と自動識別で無線機を認識します。以前はタブを手動で選ぶ必要があり、「機器は応答するが読み取れない」という通知が出ていました
- **タブを開いたままの「識別」**：nicFW950 または Ferrite の RT-950 Pro と nicFW の無線機では、メモリ全体を読み直さず短い確認だけで済みます
- **RT-950 Pro のファームウェア画面**：サービスファームウェア「Backup & Restore」の説明欄（必要な場面、使い方、ダウンロードボタン）、純正ファームウェア・nicFW950・Ferrite・サービスファームウェアの最新版を入手できるページへのリンク、「ログをコピー」ボタンを追加。1 回の復元は 1 回のファームウェア変更にのみ有効です
- ギャラリー：64 ブランド 812 機種（チャンネル対応 762、設定対応 676）。

### 注意
- 全体コピーの復元と Ferrite に関わる手順は引き続きテスト機能です。作者が 4.60.0 で実機の RT-950 Pro を使って試しました。本バージョンの修正は、実機と同じ動作をする模擬無線機で確認しています。
- ファームウェア画面の新しい文言はイタリア語と英語です。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、1217 件の構造比較と CHIRP と同一の 504 件の読み込み / 書き込み。
