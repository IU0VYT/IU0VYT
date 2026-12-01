# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0（Microsoft Windows 10/11 用）

### 新機能
- **nicFW950 ファームウェア（バージョン 4、5、6）の Radtel RT-950 Pro**：このタブは、このファームウェアのデータ（チャンネルの位置、出力レベル、自動帯域幅、通信方法）を使うようになり、専用の設定表も付きました。これまで、これらのバージョンのチャンネルは正しく読み込めませんでした。nicFW880 の RT-880 は変わりません。
- **Ferrite ファームウェアの Radtel RT-950 Pro**：チャンネル（最大 4000）を読み書きする新しい試験的なタブです。手動で選びます。
- **Radtel RT-950 Pro、メモリ全体のコピー（4 MiB）**：ファームウェアのウィンドウに新しいボタンを追加しました。nicFW の作者の「Backup & Restore」ファームウェアと一緒に使います。.950spi ファイルを保存します。読み込みのみで、復元はまだありません。
- **RT-950 Pro 用の nicFW 作者のファームウェア**：nicFW950 6.00.19d、「Backup & Restore」、「recovery」、テスト用ファームウェアを認識し、説明を表示します。
- **Retevis、メーカーのプログラムから調べた新しい 4 機種**：H777D の FRS 版と PMR 版（名前付きの 16 チャンネル）、RT22MAX（14 チャンネル、7 項目の設定、プログラミング用パスワードも設定の中に表示）、RT7（16 チャンネルと 15 項目の設定）。
- **無線機のタブが開いている状態で「識別」を手動で押した場合**：メモリー全体を読み直さなくなりました。短い確認だけを行い、無線機が識別済みであることを知らせます（Bajeton BJ-9000 で確認、テスト済み）。新しいボタン「認識済みの無線機を忘れる」。
- **自動識別**：無線機が応答し、プログラムが機種を調べている間、「無線機を検出しました。機種を調べています。お待ちください。」という通知を表示します。
- ギャラリー：54 ブランド 710 機種（チャンネル対応 660、設定対応 606）。

### 注意
- RT-950 Pro の新機能（nicFW950、Ferrite、全体のコピー）は実機では未確認です。まず読み込みだけにしてください。「Backup & Restore」ファームウェアは RT-950 Pro 以外では使わないでください。
- Retevis の 4 機種はいずれも実機では未確認です。まず読み込みだけにしてください。H777D と RT22MAX は手動で選びます（「識別」では区別できません）。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、915 件の構造比較と CHIRP と同一の 380 件の読み込み / 書き込み。
