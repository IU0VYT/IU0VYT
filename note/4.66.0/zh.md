# IU0VYT Flash 4.66.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.66.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.66.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.66.0)

IU0VYT Flash V.4.66.0，适用于 Microsoft Windows 10/11

### 新内容
- **Ferrite 和 Hiram：区域**：信道表新增“区域”列，“区域名称”窗口可添加、重命名和删除区域，“分配到区域…”按钮可一次处理多个信道；区域随信道一起读取和写入。修正：程序写入的信道在电台屏幕上不显示，直到给它指定区域（已在装有 Hiram 的 RT-950 Pro 上测试）
- **Ferrite 和 Hiram：SSB 模块**：固件窗口中的“安装 SSB 模块…”按钮：程序从你自己的 Radtel 原厂 .BTF 文件中取出模块，交给开着机的电台，由电台检查并保存；没有该模块时电台只能接收 AM 和 FM
- **RT-950 Pro 的固件窗口**：使用 Hiram 时，按钮、提示和确认词都写 Hiram 而不是 Ferrite；新增按钮，可把完整的存储器备份再保存到另一个文件夹
- 图库：64 个品牌 816 个型号（766 个支持信道，680 个支持设置）。

### 说明
- 区域和 SSB 模块尚未在真实电台上测试：请先读取电台并保存备份。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1225 项结构对比和 507 次与 CHIRP 完全一致的读取 / 写入。
