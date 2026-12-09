# IU0VYT Flash 4.59.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.59.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.59.0)

IU0VYT Flash V.4.59.0，适用于 Microsoft Windows 10/11

### 新内容
- **Radtel RT-950 Pro，引导式固件替换**：在固件窗口中，「替换」现在会在原厂固件与 nicFW950 之间一步一步引导：加载前要做什么（保存信道和设置、建议保存完整的存储器副本、备好原厂 .BTF 文件），加载后要做什么；只有勾选了所有行才会开始加载。换成 Ferrite 仍只在测试版本中提供；在 Ferrite 选项卡中只能更新固件，要返回时程序会指引使用作者的 Ferrite Console
- **备用列表由 5 个增至 10 个**：在中继台档案中，可保存的 IK2ANE 以外的地址由 5 个增至 10 个，「备用列表」窗口和地址下拉菜单均如此；已保存的地址保持原位
- **Yaesu FT-70DR / FT-70DE 与 2026 年 12 月的 CHIRP 对齐**：C4FM 数字信道、交叉亚音（仅发射 DCS、亚音 / DCS、DCS / 亚音）、信道名称仅在变化时重写、存储组按电台的方式处理，并新增 13 项设置（共 51 项）
- 图库：64 个品牌 812 个型号（762 个支持信道，676 个支持设置）。

### 说明
- RT-950 Pro 的引导式固件替换依照各固件作者的说明编写，但尚未在真实电台上试过。
- Yaesu FT-70D：已通过与 CHIRP 的比对和模拟电台验证，未在真实电台上验证：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1217 项结构对比和 504 次与 CHIRP 完全一致的读取 / 写入。
