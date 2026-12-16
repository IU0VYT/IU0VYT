# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0，适用于 Microsoft Windows 10/11

### 新内容
- **RT-950 Pro：所有固件现在在稳定版中也可用**：完整存储备份与恢复、在原厂固件、nicFW950 和 Ferrite 之间切换，以及写入 .ffw 文件的各部分，不再是测试功能：作者已于 2026 年 12 月 15 日在真实的 RT-950 Pro 上试验，全部一次成功
- **RT-950 Pro 的固件窗口**：Ferrite 各部分按钮旁增加了说明（选择 .ffw 文件后才可用），增加了关于服务固件“Backup & Restore”的提醒（不需要时不要写入，以及补救办法），更新了 .ffw 文件的提示
- **由 Ferrite 派生的固件（例如 Hiram）**：电台被识别为“非官方构建”，只管理信道；设置既不读取也不写入，因为它们的位置可能不同。没有 Ferrite 作者签名的 .ffw 文件不会被写入
- **备份**：写频线窗口中新增“导出一份备份…”按钮：把备份的副本保存到你指定的位置，并读回比较；原文件仍留在原文件夹
- **翻译与许可证**：RT-950 Pro 固件窗口的所有文字现已翻译成 12 种语言；AUTHORS_AND_LICENSES 准确说明了哪些内容来自 nicFW950、Ferrite、Hiram 和 K5TOOL 项目（仅技术事实，没有代码），以及 Ferrite 采用 PolyForm Noncommercial 许可证。Quansheng：带 5 系列引导程序的电台会被识别，程序给出明确提示后停止
- 图库：64 个品牌 812 个型号（762 个支持信道，676 个支持设置）。

### 说明
- RT-950 Pro 的各项功能由作者使用 4.61.0 在真实电台上试验过（原厂固件 V0.30、nicFW950、Ferrite 0.9.12）。本版本的新内容（由 Ferrite 派生的固件、备份导出、5 系列引导程序）是在模拟电台上验证的：Hiram 尚未在真实电台上试验。
- 软件包中不含任何固件：文件从各自作者的页面下载，并继续适用其各自的许可证。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1217 项结构对比和 504 次与 CHIRP 完全一致的读取 / 写入。
