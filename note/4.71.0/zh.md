# IU0VYT Flash 4.71.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.71.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0)

IU0VYT Flash V.4.71.0，适用于 Microsoft Windows 10/11

### 新内容
- **装有 Ferrite 和 Hiram 的 Radtel RT-950 Pro，“Local zone”**：信道表中新增“网格定位”一列：中继台位置（网格定位，或纬度和经度）可通过数据线读取和写入，电台正是据此生成附近中继台的区域；从中继台档案转发的中继台会带上列表中的网格定位（例如 IK2ANE 列表的“QRA (L)oc”列）
- **Ferrite 和 Hiram 的设置**：新增“固定位置”一项（网格定位或坐标），电台在没有 GPS 定位时使用；“Local zone”一项（关闭、10、20、30、50、80 km）现在使用这个名称
- **OpenGD77**：同样的“网格定位”列，用于固件在每个信道中保存的中继台位置
- 图库：64 个品牌 820 个型号（770 个支持信道，684 个支持设置）。

### 说明
- 信道位置已在模拟电台上验证，尚未在真实电台上试用：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
