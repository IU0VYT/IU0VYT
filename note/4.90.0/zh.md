# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0，适用于 Microsoft Windows 10/11

### 新内容
- **Retevis，新增 11 款电台**：RB37、RB637、RB689、RT48H、RT648H、RT46、C5B、C65B，RT86S（PMR446）和 RT86A 的欧洲版，以及车载台 R1：信道和设置，协议和内存来自厂家软件。
- **Radtel 和 Baofeng，新增 7 款电台**：Radtel KDC70 (KD-C1 Plus)、RT12、RT-67 (H300)、A09、N1 / RT519A、RT88；Baofeng BF-V1。信道和设置，包括编程密码（如有）。
- **Retevis RB68 和 RB668**：现在也支持设置（静噪、TOT、扫描、语音提示、VOX、侧键的四种功能）以及编程密码。
- **Retevis RT21 系列的修正**：在 RB626、RB89、RT86、RT86S、RT86A、RB28B 和 RB628B 上，删除或移动信道会改变电台的某些设置（静噪、TOT、语音提示）：现已修正。RT86A：信道的扫描和功率原先读写在错误的位置（CHIRP 有同样的错误），现在有三档功率。RT86S：VOX 等级和延时的位置已改正。
- 图库：64 个品牌 873 个型号（824 个支持信道，737 个支持设置）。

### 说明
- 新电台已用模拟电台测试，并与厂家软件核对：尚未在真实电台上测试。第一次请只读取。
- 如果您曾用本程序的旧版本为 RT86A 编程，请在修改前用数据线重新读取：扫描和功率的显示会有所不同。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
