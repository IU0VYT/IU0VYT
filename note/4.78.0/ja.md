# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub のリリースページ（英語）、ダウンロードはこちら：[V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0（Microsoft Windows 10/11 用）

### 新機能
- **BARA を入れた Radtel RT-950 Pro、ファームウェア後の言語テキスト**：ファームウェアの書き込み直後にテキストの書き込みが自動で始まるとき（例：Ferrite から BARA への切り替え）に出ていたエラー「無線機の BARA ファームウェアは言語ファイルを使いません」を修正：再起動直後の無線機からのエラー行が何であっても、古すぎるファームウェアと見なしていました。現在は待機して再試行し、無線機の応答をログに記録します
- **Radtel RT-950 Pro、全体コピーの作成元**：全体コピーごとに、無線機にどのファームウェアが入っているときに作成したかを記憶し（作成元のタブ。手動で指定したコピーは質問します）、使用または復元の前に、Radtel の純正ファームウェアで作成したコピーでない場合は警告します
- **Kenwood TM-G707 と TM-V7**：2 機種のモービル機用の新しいタブ（無線機の電源を入れたままチャンネルを 1 つずつ読み書き。TM-V7 はバンドごとに 1 タブ）。レピーターのシフトも無線機に書き込みます
- ギャラリー：64 ブランド 831 機種（チャンネル対応 781、設定対応 701）。

### 注意
- BARA のテキストの修正と Kenwood の 2 機種は、シミュレートした無線機で確認済みで、実機ではまだ確認していません。
- 本プログラムは独立したもので、無線機メーカーとは関係ありません。
- テスト合格：一般部分とファームウェアのテスト。CHIRP との比較は繰り返していません（ドライバーは変更なし）。

---

このバージョンには、単独の安定版リリースがなかった 4.71.0 から 4.77.0 までの各バージョンの新機能も含まれます。新しい順に記載します。

## IU0VYT Flash 4.77.0

### 新機能
- **BARA を入れた Radtel RT-950 Pro、言語の選択**：「言語を選ぶ…」ボタンの「404 Not Found」エラーを修正しました（言語の一覧を作者のページに誤ったファイル名で要求していました）。この欄には、言語を選ぶとその言語のファームウェアとテキストを自動でダウンロードしてインストールすることを明記し、ダウンロード済みの 2 つのファイルを使う手動の方法も残しています
- **Radtel RT-950 Pro、メモリ全体のコピー**：ファームウェア変更の手順に、必要なのは Radtel 純正ファームウェアの状態で作成したコピーであることを明記しました。純正のタブではファームウェアを替える前に作成し、ほかのファームウェア（nicFW950、Ferrite、Hiram、BARA）のタブではそのコピーを指定します（新しいコピーは求めません）
- **Bajeton BJ-8300、ファームウェアのウィンドウ**：ファームウェアの更新、非純正ファームウェア TEMPRA への完全な入れ替え、純正への復帰ができることを明記し、両方のファームウェアの入手先リンクを追加しました
- **Icom ID-31A、ID-51、ID-51 Plus、ID-51 Plus2**：設定に D-STAR コールサインのリスト（MYCALL、URCALL、レピーター）を追加（CHIRP と同じく読み取り専用）

### 注意
- BARA の言語の選択は、作者の実際のページ（BARA 2.2.9、イタリア語：一覧、ダウンロード、ハッシュ値の確認）と模擬無線機で確認しましたが、実機ではまだ確認していません。D-STAR のリストは CHIRP と比較しています。

## IU0VYT Flash 4.76.0

### 新機能
- **Radtel RT-950 Pro と BARA、言語の選択**：ファームウェアのウィンドウに新しい「BARA の言語」枠を追加。作者が公開している言語を一覧表示し、選んだ言語のファームウェアとテキストファイルを作者のページからダウンロードして作者の SHA-256 チェックサムで確認し、更新後に無線機へ言語のテキストを書き込ませます。ダウンロード済みの .ext.bin ファイルも使えます
- **RT-950 Pro のファームウェア**：すべてのカード（純正、nicFW950、Ferrite、Hiram、BARA）の「ファームウェアの入手先」リンクに BARA のページを追加
- **設定**：Kenwood TH-D74、TH-D75、TM-D750 と Radioddity DB40-G に追加

### 注意
- BARA の言語選択は、シミュレートした無線機と作者の実際のファイル（BARA 2.2.7、英語とイタリア語）で確認済みですが、実機ではまだです。プログラムは BARA のファイルを含まず、再配布もしません。あなたの選択に応じて作者のページからダウンロードします。新しい設定は CHIRP と照合済みです。

## IU0VYT Flash 4.75.0

### 新機能
- **BARA ファームウェアの Radtel RT-950 Pro**：新しいタブ「RT-950 Pro（BARA ファームウェア）」：チャンネル 1〜960、設定（ゾーン名を含む）、「識別」による自動認識、ファームウェア。BARA は専用の .btf ファイルで更新でき、他のタブと同じ規則で純正ファームウェア、nicFW950、Ferrite、Hiram と入れ替えられます。BARA で動作中の無線機はプログラムが自動でブートローダーに入れます
- **レピーターアーカイブ**：横の編集パネルは、パネル下部に常に表示される新しい「✕ パネルを閉じる」ボタンまたは Esc キーで閉じます。一覧のレピーターをクリックすると再び開きます

### 注意
- BARA のタブは模擬無線機と実際のファームウェアファイル（BARA 2.2.7）で確認済みですが、実機では未確認です：まず読み込みだけにしてください。BARA の英語以外のテキストは引き続き作者の BARA App で書き込みます。

## IU0VYT Flash 4.74.0

### 新機能
- **Bajeton BJ-8300、ファームウェア**：4.73.0 で更新が始まらなかった問題（「無線機が更新モードで現れませんでした」）を修正しました。無線機を手動で更新モードにすると（側面の 2 つの PTT キーを同時に押したまま電源を入れる）、プログラムはメーカーのプログラムと同じように開始コマンドを送ります。更新、TEMPRA のインストール、純正ファームウェアへの復帰のすべてに当てはまります

### 注意
- この修正はシミュレートした無線機と 2 つの実際のファームウェアファイル（純正 V0.12 と TEMPRA V4.6T）で検証済みです。実機では未確認です。

## IU0VYT Flash 4.73.0

### 新機能
- **TEMPRA 搭載の Bajeton BJ-8300、「識別」**：TEMPRA ファームウェアの無線機が、どのケーブル速度（460800、115200、57600 ボー）でも自動的に認識され、専用タブが開くようになりました。純正ファームウェアのタブで TEMPRA の無線機を誤って読み取ることはなくなり、プログラムが正しいタブを示します
- **Bajeton BJ-8300、ファームウェア**：無線機は手動でしか更新モードに入りません（側面の 2 つの PTT キーを同時に押したまま電源を入れる）。ウィンドウは、更新、TEMPRA のインストール、純正ファームウェアへの復帰のいずれでも、この手順だけを案内します
- **TEMPRA**：設定に APRS のコールサイン、宛先、最後のメッセージ、最後のモールスメッセージ、C のチャンネル、C の VFO を追加
- **deltafw ファームウェアの Quansheng UV-K1 / UV-K5 V3**：新しいタブ：チャンネル、基本設定、自動認識、deltafw の .bin ファイルの書き込み。純正や他のファームウェアへの切り替えは他のタブと同じです
- **レピーターアーカイブ**：「ロケーター」列は表示されたままですが、行内では編集しなくなりました。ロケーターはレピーターのサイドパネルで修正します

### 注意
- 新機能はシミュレートした無線機で検証済みです（TEMPRA は作者の CHIRP モジュールでも、deltafw はファームウェアのソースで確認）。実機では未確認のため、まず読み取りのみ行ってください。

## IU0VYT Flash 4.72.0

### 新機能
- **レピーターのアーカイブ**：アーカイブの表と「レピーターをアーカイブに取り込む」ウィンドウに「ロケーター」列を追加。ロケーターは取り込みの前でも、ダブルクリックで手入力で直せます
- **TEMPRA ファームウェアの Bajeton BJ-8300**：tempraturbo 氏の非純正ファームウェア（V3.8T から V4.6T）用の新しいタブ: チャンネル、16 のバンク（「バンク」列: 1 つのチャンネルを複数のバンクに入れられます）、バンクの名前、設定。.anc ファイルで TEMPRA の更新と純正ファームウェアへの復帰
- **非純正ファームウェアごとに 1 つのタブ**：Quansheng UV-K5 / UV-K6 / UV-5R Plus の F4HWN、egzumer、IJV V3、UV-K1 / UV-K5 V3 の F4HWN Fusion、IJV V4・V5・V6、TIDRADIO TD-H8 の nicsure 改造版: それぞれのタブが自分のファームウェアのチャンネル、設定、ファームウェアを扱います
- **「クローンモード」の Kenwood TM-D710 と TM-D710G**：無線機の設定（66 項目）

### 注意
- TEMPRA のタブは、シミュレートした無線機と作者の CHIRP 用モジュール（ケーブル上のバイトが同一）で確認済みですが、実機ではまだです: まず読み出しだけを行ってください。

## IU0VYT Flash 4.71.0

### 新機能
- **Ferrite および Hiram を入れた Radtel RT-950 Pro、「Local zone」**：チャンネル表に新しい列「ロケーター」：レピーターの位置（ロケーター、または緯度と経度）をケーブルで読み書きでき、無線機はこの位置から近くのレピーターのゾーンを作ります。レピーターのアーカイブから転送したレピーターには、リストのロケーター（たとえば IK2ANE のリストの「QRA (L)oc」列）が付いてきます
- **Ferrite と Hiram の設定**：新しい項目「固定位置」（ロケーターまたは座標）。GPS が受信できないときに無線機が使います。「Local zone」の項目（オフ、10、20、30、50、80 km）はこの名前になりました
- **OpenGD77**：ファームウェアが各チャンネルに持つレピーターの位置のための、同じ「ロケーター」列

### 注意
- チャンネルの位置は模擬無線機で検証済みですが、実機ではまだ試していません。まず読み込みだけを行ってください。
