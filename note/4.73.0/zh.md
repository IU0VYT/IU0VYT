# IU0VYT Flash 4.73.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.73.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.73.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.73.0)

IU0VYT Flash V.4.73.0，适用于 Microsoft Windows 10/11

### 新内容
- **装有 TEMPRA 的 Bajeton BJ-8300，「识别」**：装有 TEMPRA 固件的电台现在可在任何编程线速度（460800、115200、57600 波特）下自动识别，并打开其选项卡；用原厂固件的选项卡不会再误读装有 TEMPRA 的电台：程序会指出正确的选项卡
- **Bajeton BJ-8300，固件**：电台只能手动进入升级模式（同时按住侧面的两个 PTT 键开机）：窗口现在只引导这一流程，用于升级、安装 TEMPRA 和恢复原厂固件
- **TEMPRA**：设置中新增 APRS 的呼号、收件人和上一条消息、上一条莫尔斯消息、C 的信道和 C 的 VFO
- **装有 deltafw 固件的 Quansheng UV-K1 / UV-K5 V3**：新选项卡：信道、基本设置、自动识别以及载入 deltafw 的 .bin 文件；恢复原厂或换用其他固件的方式与其他选项卡相同
- **中继台档案**：「网格定位」列仍然显示，但不再在行内编辑：网格定位在中继台的侧边面板中修改
- 图库：64 个品牌 828 个型号（778 个支持信道，693 个支持设置）。

### 说明
- 新功能已在模拟电台上验证（TEMPRA 还用其作者的 CHIRP 模块验证，deltafw 依据固件源代码），尚未在真实电台上验证：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
