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
<td align="center"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub><b>中文</b></sub></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub 上的发布页面（英文），含下载：[V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0，适用于 Microsoft Windows 10/11

### 新内容
- **装有 BARA 的 Radtel RT-950 Pro，固件之后的语言文本**：修复了错误“电台中的 BARA 固件不使用语言文件”：固件载入后文本自动开始写入时（例如从 Ferrite 换到 BARA）会出现该错误，原因是刚重启的电台发出的任何一行错误都被当作固件过旧；现在程序会等待、重试，并把电台的应答写入日志
- **Radtel RT-950 Pro，完整副本的来源**：程序会记住每个完整副本是在电台装有哪个固件时制作的（制作时所在的标签页；手动指定的副本则会询问），并在使用或恢复之前提示它是否不是在 Radtel 原厂固件下制作的副本
- **Kenwood TM-G707 和 TM-V7**：为这两款车载电台新增标签页（电台开机状态下逐个读写信道；TM-V7 每个波段一个标签页），中继频差会写入电台
- 图库：64 个品牌 831 个型号（781 个支持信道，701 个支持设置）。

### 说明
- BARA 文本的修复和两款 Kenwood 已用模拟电台测试，尚未在真实电台上测试。
- 本程序为独立程序，与各电台厂家无关联。
- 测试通过：通用部分和固件测试；未重复与 CHIRP 的比对（驱动未改动）。

---

本版本还包含 4.71.0 至 4.77.0 各版本的新内容，这些版本没有单独发布稳定版。以下从最新的开始列出。

## IU0VYT Flash 4.77.0

### 新内容
- **刷入 BARA 的 Radtel RT-950 Pro，语言选择**：修复了“选择语言…”按钮的“404 Not Found”错误（向作者页面请求语言列表时用了错误的文件名）；该区域现在说明：选择语言后程序会自动下载并安装该语言的固件和文本，同时保留用已下载的两个文件手动操作的方式
- **Radtel RT-950 Pro，完整存储备份**：更换固件的步骤现在说明：需要的是在 Radtel 原厂固件下做的备份；在原厂固件选项卡中，换固件之前先做这份备份，在其他固件（nicFW950、Ferrite、Hiram、BARA）的选项卡中则指定这一份，不再要求新做
- **Bajeton BJ-8300，固件窗口**：现在说明固件可以更新、可以完全替换为非原厂固件 TEMPRA、也可以恢复为原厂固件，并附上两种固件的下载链接
- **Icom ID-31A、ID-51、ID-51 Plus 和 ID-51 Plus2**：设置中新增 D-STAR 呼号列表（MYCALL、URCALL、中继），与 CHIRP 一样为只读

### 说明
- BARA 的语言选择已用作者的真实页面（BARA 2.2.9，意大利语：列表、下载和校验值核对）和模拟电台测试，尚未在真实电台上测试。D-STAR 列表已与 CHIRP 对比。

## IU0VYT Flash 4.76.0

### 新内容
- **Radtel RT-950 Pro 配 BARA，语言选择**：固件窗口中新增“BARA 语言”区域：列出作者发布的语言，从作者页面下载所选语言的固件及其文字文件，用作者的 SHA-256 校验值检查，并在更新后让电台写入语言文字；也可以使用已下载的 .ext.bin 文件
- **RT-950 Pro 固件**：所有卡片（原厂、nicFW950、Ferrite、Hiram、BARA）的“固件下载位置”链接现在也包含 BARA 的页面
- **设置**：新增 Kenwood TH-D74、TH-D75、TM-D750 和 Radioddity DB40-G

### 说明
- BARA 语言选择已用模拟电台和作者的真实文件（BARA 2.2.7，英文和意大利文）验证，尚未在真实电台上验证。程序不包含也不再分发 BARA 的文件：它按你的选择从作者的页面下载。新增的设置已与 CHIRP 比对。

## IU0VYT Flash 4.75.0

### 新内容
- **装有 BARA 固件的 Radtel RT-950 Pro**：新选项卡「RT-950 Pro（BARA 固件）」：信道 1 至 960、设置（包括区域名称）、用「识别」自动识别以及固件；BARA 用其 .btf 文件更新，并按与其他选项卡相同的规则与原厂固件、nicFW950、Ferrite 和 Hiram 互换；电台运行 BARA 时程序可自行让它进入引导程序
- **中继档案**：侧边编辑面板可用新的「✕ 关闭面板」按钮（始终显示在面板底部）或 Esc 键关闭；单击列表中的中继即可重新打开

### 说明
- BARA 选项卡已用模拟电台和真实固件文件（BARA 2.2.7）验证，尚未在真实电台上验证：请先只读取。BARA 的非英文文本仍需用作者的 BARA App 程序载入。

## IU0VYT Flash 4.74.0

### 新内容
- **Bajeton BJ-8300，固件**：修复了 4.73.0 中升级无法开始的问题（“电台未进入升级模式”）：电台手动进入升级模式后（同时按住侧面的两个 PTT 键开机），程序现在会像厂商程序一样向它发送启动命令；适用于升级、安装 TEMPRA 和恢复原厂固件

### 说明
- 此修复已在模拟电台上并用两个真实固件文件（原厂 V0.12 和 TEMPRA V4.6T）验证，尚未在真实电台上验证。

## IU0VYT Flash 4.73.0

### 新内容
- **装有 TEMPRA 的 Bajeton BJ-8300，「识别」**：装有 TEMPRA 固件的电台现在可在任何编程线速度（460800、115200、57600 波特）下自动识别，并打开其选项卡；用原厂固件的选项卡不会再误读装有 TEMPRA 的电台：程序会指出正确的选项卡
- **Bajeton BJ-8300，固件**：电台只能手动进入升级模式（同时按住侧面的两个 PTT 键开机）：窗口现在只引导这一流程，用于升级、安装 TEMPRA 和恢复原厂固件
- **TEMPRA**：设置中新增 APRS 的呼号、收件人和上一条消息、上一条莫尔斯消息、C 的信道和 C 的 VFO
- **装有 deltafw 固件的 Quansheng UV-K1 / UV-K5 V3**：新选项卡：信道、基本设置、自动识别以及载入 deltafw 的 .bin 文件；恢复原厂或换用其他固件的方式与其他选项卡相同
- **中继台档案**：「网格定位」列仍然显示，但不再在行内编辑：网格定位在中继台的侧边面板中修改

### 说明
- 新功能已在模拟电台上验证（TEMPRA 还用其作者的 CHIRP 模块验证，deltafw 依据固件源代码），尚未在真实电台上验证：请先只读取。

## IU0VYT Flash 4.72.0

### 新内容
- **中继台存档**：存档表格和“把中继台导入存档”窗口中新增“网格定位”列；网格定位可以双击手动修改，导入前也可以
- **装有 TEMPRA 固件的 Bajeton BJ-8300**：为 tempraturbo 的非原厂固件（V3.8T 至 V4.6T）新增标签页：信道、16 个频道库（“频道库”列：一个信道可以属于多个频道库）、频道库名称和设置；用 .anc 文件升级 TEMPRA 或刷回原厂固件
- **每种非原厂固件一个标签页**：Quansheng UV-K5 / UV-K6 / UV-5R Plus 的 F4HWN、egzumer 和 IJV V3，UV-K1 / UV-K5 V3 的 F4HWN Fusion 和 IJV V4、V5、V6，TIDRADIO TD-H8 的 nicsure 修改版：每个标签页管理各自固件的信道、设置和固件
- **Kenwood TM-D710 和 TM-D710G 的“克隆模式”**：电台设置（66 项）

### 说明
- TEMPRA 标签页已在模拟电台上并对照其作者的 CHIRP 模块验证（数据线上的字节相同），尚未在真机上测试：请先只读取。

## IU0VYT Flash 4.71.0

### 新内容
- **装有 Ferrite 和 Hiram 的 Radtel RT-950 Pro，“Local zone”**：信道表中新增“网格定位”一列：中继台位置（网格定位，或纬度和经度）可通过数据线读取和写入，电台正是据此生成附近中继台的区域；从中继台档案转发的中继台会带上列表中的网格定位（例如 IK2ANE 列表的“QRA (L)oc”列）
- **Ferrite 和 Hiram 的设置**：新增“固定位置”一项（网格定位或坐标），电台在没有 GPS 定位时使用；“Local zone”一项（关闭、10、20、30、50、80 km）现在使用这个名称
- **OpenGD77**：同样的“网格定位”列，用于固件在每个信道中保存的中继台位置

### 说明
- 信道位置已在模拟电台上验证，尚未在真实电台上试用：请先只读取。
