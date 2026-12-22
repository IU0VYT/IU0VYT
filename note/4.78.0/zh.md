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
