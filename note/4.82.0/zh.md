# IU0VYT Flash 4.82.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0，适用于 Microsoft Windows 10/11

### 新内容
- **TYT MD-380 系列**：新增 TYT MD-380（也即 Retevis RT3 和 RT8）、TYT MD-390、Zastone D900、Zastone DP880 和 Radtel RT-27D 的选项卡：通过 USB 以 DFU 模式连接的单频段 DMR 电台。可修改信道（频率、名称、模拟 / DMR 模式、功率、带宽、亚音）；联系人、群组和设置保持电台原样。存储结构和连接过程已与自由软件 dmrconfig 逐字节核对
- **Retevis RT45P**：新增这款免执照手持电台（PMR446 或 FRS）的选项卡，协议取自厂家软件：信道含亚音、功率和带宽；设置保持电台原样。如有写频密码，请在写频线窗口中输入
- **刷了 BARA 固件的 Radtel RT-950 Pro**：已于 2026 年 12 月在真实的 RT-950 Pro 上试验过：该选项卡不再带有「未在真实电台上测试」的提示
- **Home**：在意大利语以外的语言中，品牌列表的逗号前不再有空格（「Baofeng , Bajeton」：自 4.80 起存在的缺陷）
- **网站**：供搜索引擎使用的数据和预览图现在显示当前版本
- 图库：64 个品牌 846 个型号（796 个支持信道，705 个支持设置）。

### 说明
- 新电台已用模拟电台测试（MD-380 系列还与 dmrconfig 做了比较，RT45P 还用了厂家的出厂文件），尚未在真实电台上测试：第一次请只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
