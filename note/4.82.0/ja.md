# IU0VYT Flash 4.82.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0（Microsoft Windows 10/11 用）

### 新機能
- **TYT MD-380 ファミリー**：TYT MD-380（Retevis RT3、RT8 も同じ）、TYT MD-390、Zastone D900、Zastone DP880、Radtel RT-27D 用の新しいタブ：USB の DFU モードで接続するシングルバンドの DMR 無線機です。チャンネル（周波数、名前、アナログ / DMR モード、出力、帯域幅、トーン）を変更できます。コンタクト、グループ、設定は無線機のまま変わりません。メモリーと通信手順はフリーソフトの dmrconfig とバイト単位で照合しています
- **Retevis RT45P**：免許不要のハンディ機（PMR446 または FRS）用の新しいタブ。プロトコルはメーカー製ソフトから解析：チャンネルのトーン、出力、帯域幅を扱えます。設定は無線機のまま変わりません。書き込みパスワードがある場合はケーブルのウィンドウに入力します
- **BARA ファームウェアの Radtel RT-950 Pro**：2026 年 12 月に実機の RT-950 Pro で試験済みです。タブから「実機では未確認」の注意書きを外しました
- **Home**：イタリア語以外の言語で、ブランド一覧のコンマの前に空白が入らなくなりました（「Baofeng , Bajeton」：4.80 からあった不具合）
- **ウェブサイト**：検索エンジン向けのデータとプレビュー画像が現在のバージョンを示すようになりました
- ギャラリー：64 ブランド 846 機種（チャンネル対応 796、設定対応 705）。

### 注意
- 新しい無線機はシミュレーターで確認しています（MD-380 ファミリーは dmrconfig との比較、RT45P はメーカーの出荷時ファイルでも確認）。実機ではまだ確認していません。最初は読み込みだけを行ってください。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- 合格したテスト：スイート全体（CHIRP とのバイト単位の比較を含む）。
