# IU0VYT Flash 4.102.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.102.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0)

IU0VYT Flash V.4.102.0，适用于 Microsoft Windows 10/11

### 新内容
- **固件窗口**：操作结束后窗口保持打开，并显示「↩ 返回固件管理」和「关闭」按钮：在多步骤流程中（例如转到 Ferrite）不必在每一步之后重新打开。选择用 Ferrite 或 Hiram 替换固件时，在起始选项卡中也会显示「📡 安装 SSB 模块…」按钮。
- **Kenwood TH-F6A, TH-F7E, TH-G71, TH-D7, TH-D7G, TM-D700：电台设置**：TH-F6A 和 TH-F7E 31 项，TH-G71 13 项，TH-D7 69 项，TH-D7G 92 项，TM-D700 115 项，通过电脑命令读取和写入。写入时程序只发送已更改的项目；如果电台不响应设置命令，信道仍会照常读取。
- **Baojie BJ-UV55：电台设置**：64 项。
- **Baofeng BF-T9 和 Retevis H777D（PMR 和 FRS）：电台设置**：BF-T9 14 项，H777D 20 项，根据厂商程序整理得出。H777D 的设置只有在读取电台之后才会写入。
- 图库：64 个品牌 895 个型号（844 个支持信道，769 个支持设置）。

### 说明
- 新的设置尚未在真实电台上测试：请先只读取，然后只更改一个无害的项目（例如按键音）。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
