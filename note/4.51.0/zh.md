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
<td align="center"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub><b>中文</b></sub></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

GitHub 上的发布页面（英文），含下载：[V.4.51.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.51.0)

IU0VYT Flash V.4.51.0，适用于 Microsoft Windows 10/11

### 新内容
- **Kenwood 车载台**：TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G（信道和 24 项设置）以及 TK-7102, TK-8102, TK-7108, TK-8108（信道和 8 项设置），使用 CHIRP 的驱动
- **装有 Ferrite 的 Radtel RT-950 Pro**：可读写 34 项设置（由电台自行校验）；可在固件窗口打开 .ffw 更新文件，并校验作者签名和校验和
- **编程密码**：在 Baofeng DM-32UV 上不再阻止读取和写入；在 Radioddity GM-30 系列上程序会尝试继续，只有电台自己不再继续时才停止
- **仅限测试版本**：针对 RT-950 Pro：恢复完整存储器备份以及写入 Ferrite 的各部分——实验性功能，尚未在真机上试验
- 图库：58 个品牌 747 个型号（697 个支持信道，637 个支持设置）。

### 说明
- 新增的电台和功能均未在真机上试验：请先只做读取。
- .ffw 文件尚未用 Ferrite 作者的真实文件打开过；RT-950 Pro 实验性功能的文字目前只有英文。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1015 项结构对比和 426 次与 CHIRP 完全一致的读取 / 写入。
