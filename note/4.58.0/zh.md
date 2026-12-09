# IU0VYT Flash 4.58.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.58.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.58.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.58.0)

IU0VYT Flash V.4.58.0，适用于 Microsoft Windows 10/11

### 新内容
- **中继台档案的备用列表**：在「向档案导入中继台」中可保存最多 5 个 IK2ANE 以外的地址，每个地址可带一个可选标签（30 个字符）和一个编号位置；只有可用的地址才会保存，已占用的位置须确认后才会覆盖。已保存的地址会出现在下拉菜单和新按钮「备用列表」的窗口中
- **Radtel RT-950 Pro：每张卡片管理自己的固件**：三张卡片（原厂固件、nicFW950、Ferrite）各有「升级固件」：可更新该卡片的固件，或替换为另外两种之一，程序会检查所选文件是否正确
- **五款手持机和一款车载机（CHIRP 驱动）**：Boristone BR-3、Weierwei VEV-V8 Plus 和 VEV-V6、Kenwood TH-K20、Wouxun KG-UV96G（GMRS）以及车载机 BridgeCom BCM-220；BR-3、KG-UV96G 和 BCM-220 支持设置
- **与 2026 年 12 月的 CHIRP 保持一致**：Kenwood TM-D750（信道频段按电台要求写入）、Wouxun KG-WV50（信道位置）和 KG-UV8D 系列（删除的信道与出厂电台一致）
- 图库：64 个品牌 812 个型号（762 个支持信道，676 个支持设置）。

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。
- Yaesu FT-70D：尚未跟进 CHIRP 驱动 12 月的改动；行为与 4.57 版相同。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1215 项结构对比和 504 次与 CHIRP 完全一致的读取 / 写入。
