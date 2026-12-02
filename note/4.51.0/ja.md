# IU0VYT Flash 4.51.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.51.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.51.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.51.0)

IU0VYT Flash V.4.51.0（Microsoft Windows 10/11 用）

### 新機能
- **Kenwood のモービル機**：TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G（チャンネルと 24 の設定）および TK-7102, TK-8102, TK-7108, TK-8108（チャンネルと 8 の設定）、CHIRP のドライバーを使用
- **Ferrite を入れた Radtel RT-950 Pro**：34 の設定を読み書きできます（無線機側で検査）。更新ファイル .ffw をファームウェアのウィンドウから開けます（作者の署名とハッシュを確認）
- **プログラミング用パスワード**：Baofeng DM-32UV では読み込みも書き込みも止めなくなりました。Radioddity GM-30 ファミリーではプログラムが続行を試み、無線機自体が先へ進まない場合だけ停止します
- **テスト版のみ**：RT-950 Pro 向けに、メモリー全体コピーの復元と Ferrite のパーツの書き込み：実験的な機能で、実機ではまだ試していません
- ギャラリー：58 ブランド 747 機種（チャンネル対応 697、設定対応 637）。

### 注意
- 新しい無線機と機能はいずれも実機で試していません。まず読み込みだけを行ってください。
- .ffw ファイルは Ferrite 作者の実際のファイルではまだ開いていません。RT-950 Pro の実験的機能の文言は今のところ英語のみです。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 全テストに合格：一般部分、1015 件の構造比較と CHIRP と同一の 426 件の読み込み / 書き込み。
