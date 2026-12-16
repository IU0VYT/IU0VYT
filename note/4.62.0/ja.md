# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0（Microsoft Windows 10/11 用）

### 新機能
- **RT-950 Pro：すべてのファームウェアが安定版でも利用可能に**：メモリ全体のコピーと復元、純正ファームウェア・nicFW950・Ferrite 間の切り替え、.ffw ファイルのパーツの書き込みは、テスト機能ではなくなりました。作者が 2026 年 12 月 15 日に実機の RT-950 Pro で試験し、すべて 1 回目で成功しました
- **RT-950 Pro のファームウェアウィンドウ**：Ferrite のパーツのボタンの横に説明を追加（.ffw ファイルを選ぶと有効になります）、サービス用ファームウェア「Backup & Restore」についての注意（必要なとき以外は書き込まないこと、および対処法）、.ffw ファイルの注意書きを更新
- **Ferrite から派生したファームウェア（例：Hiram）**：無線機は「非公式ビルド」として認識され、チャンネルのみを扱います。設定は位置が異なる可能性があるため、読み込みも書き込みも行いません。Ferrite の作者の署名がない .ffw ファイルは書き込みません
- **バックアップコピー**：ケーブルのウィンドウに「バックアップコピーを書き出す…」ボタンを追加：コピーの複製を好きな場所に保存し、読み戻して比較します。元のファイルは元のフォルダーに残ります
- **翻訳とライセンス**：RT-950 Pro のファームウェアウィンドウのすべての文言を 12 言語に翻訳しました。AUTHORS_AND_LICENSES には、nicFW950、Ferrite、Hiram、K5TOOL の各プロジェクトから何を得たか（技術的事実のみ、コードなし）と、Ferrite が PolyForm Noncommercial ライセンスであることを正確に記載しました。Quansheng：シリーズ 5 のブートローダーを持つ無線機を認識し、プログラムは分かりやすいメッセージを出して停止します
- ギャラリー：64 ブランド 812 機種（チャンネル対応 762、設定対応 676）。

### 注意
- RT-950 Pro の機能は、作者が 4.61.0 を使って実機（純正ファームウェア V0.30、nicFW950、Ferrite 0.9.12）で試験しました。このバージョンの新機能（Ferrite 派生ファームウェア、コピーの書き出し、シリーズ 5 のブートローダー）は模擬無線機で確認したものです。Hiram は実機では試験していません。
- パッケージにファームウェアは含まれていません。ファイルは各作者のページからダウンロードするもので、それぞれのライセンスが適用されます。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、1217 件の構造比較と CHIRP と同一の 504 件の読み込み / 書き込み。
