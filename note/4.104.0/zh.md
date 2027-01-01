# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0，适用于 Microsoft Windows 10/11

### 新内容
- **Retevis RT80：新电台，只读**：可读取信道的频率、亚音和名称，用于保存或复制到其他电台；写入保持关闭。协议取自厂商程序。
- **DMR 信道：所有系列都有色码、时隙和联系人**：这三列现在也用于 Baofeng RD-5R、DM-1801、DR-1801UV 和 DM-32UV，OpenGD77 和 OpenUV380，AnyTone 系列和 BTECH DMR-6X2，Retevis RT83、RT73、RB22、RT68D、RT668D、P4 和 P64，Radioddity DB25-D，Radtel RT-5D，Bajeton DM-5000。电台里没有的联系人会自动添加。
- **新增「接收组」列**：DMR 信道收听的组，以逗号分隔的号码填写，适用于 TYT 及其同款电台（MD-UV380、MD-380 等）、Baofeng RD-5R 和 DM-1801、Retevis HD1 和 HD2；缺少的列表和联系人会自动添加。「排序」菜单也可按组排序。
- **Retevis RT73 和 Radioddity DB25-D**：DMR 信道的联系人以及读取和写入的校验和，已用真实电台的存储数据验证。
- **Retevis HD1 和 HD2**：设置中新增其他 DMR ID；HD1 在电台重启后等待 10 秒再写入。
- **表格导出和 DR-1801UV**：Excel 和 CSV 文件现在也包含 DMR 列；DR-1801UV 上新建的 DMR 信道默认时隙 1。
- 图库：64 个品牌 902 个型号（851 个支持信道，771 个支持设置）。

### 说明
- 新增的列和 RT80 尚未在真机上测试：请先只读取；首次写入后请在电台上检查信道、联系人和列表。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
