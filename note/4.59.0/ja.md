# IU0VYT Flash 4.59.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.59.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0)

IU0VYT Flash V.4.59.0（Microsoft Windows 10/11 用）

### 新機能
- **Radtel RT-950 Pro、ガイド付きのファームウェア置き換え**：ファームウェアのウィンドウで、「置き換える」が純正ファームウェアと nicFW950 の間を手順ごとに案内するようになりました。書き込み前にすること（チャンネルと設定の保存、メモリ全体のコピーを推奨、純正 .BTF ファイルの用意）と書き込み後にすることを示し、すべての行にチェックを入れるまで開始しません。Ferrite への切り替えは引き続きテスト版のみです。Ferrite のタブからはファームウェアの更新だけができ、元に戻す場合は作者の Ferrite Console を案内します
- **代替リストを 5 件から 10 件に**：レピーターアーカイブで、IK2ANE 以外に保存できるアドレスが 5 件から 10 件になりました（「代替リスト」ウィンドウとアドレスのドロップダウンメニュー）。保存済みのものはそのままの位置に残ります
- **Yaesu FT-70DR / FT-70DE を 2026 年 12 月の CHIRP に合わせました**：C4FM デジタルチャンネル、クロストーン（送信のみ DCS、トーン / DCS、DCS / トーン）、チャンネル名は変更時のみ書き換え、バンクは無線機と同じ方法で処理、設定を 13 項目追加（合計 51）
- ギャラリー：64 ブランド 812 機種（チャンネル対応 762、設定対応 676）。

### 注意
- RT-950 Pro のガイド付きファームウェア置き換えはファームウェア作者の案内に沿っていますが、実機では試していません。
- Yaesu FT-70D：CHIRP との比較と模擬無線機で検証済みですが、実機では未検証です。まず読み出しだけを行ってください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、1217 件の構造比較と CHIRP と同一の 504 件の読み込み / 書き込み。
