# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0，适用于 Microsoft Windows 10/11

### 新内容
- **装有 nicFW950 固件（第 4、5、6 版）的 Radtel RT-950 Pro**：该卡片现在使用此固件的数据（信道位置、功率等级、自动带宽、通信方式），并有自己的设置表。此前这些版本的信道读取不正确。装有 nicFW880 的 RT-880 没有变化。
- **装有 Ferrite 固件的 Radtel RT-950 Pro**：新的实验性卡片，用于读取和写入信道（最多 4000 个）。需手动选择。
- **Radtel RT-950 Pro，完整存储备份（4 MiB）**：固件窗口中的新按钮，需配合 nicFW 作者的“Backup & Restore”固件使用。保存为 .950spi 文件。仅读取：尚无恢复功能。
- **nicFW 作者为 RT-950 Pro 提供的固件**：可识别并说明 nicFW950 6.00.19d、“Backup & Restore”、“recovery”以及测试固件。
- **Retevis，源自厂家程序的 4 个新型号**：H777D 的 FRS 和 PMR 版本（16 个带名称的信道）、RT22MAX（14 个信道、7 项设置，编程密码列在设置中）、RT7（16 个信道和 15 项设置）。
- **电台的卡片已打开时手动点击“识别”**：不再重新读取整个存储：只做一次简短检查，并提示电台已识别（在 Bajeton BJ-9000 上发现并测试）。新按钮“忘记已识别的电台”。
- **自动识别**：当电台已应答、程序正在查找型号时，会显示提示“已检测到电台：正在查找型号，请稍候。”
- 图库：54 个品牌 710 个型号（660 个支持信道，606 个支持设置）。

### 说明
- RT-950 Pro 的新功能（nicFW950、Ferrite、完整备份）未在真机上测试：请先只读取。“Backup & Restore”固件只能用于 RT-950 Pro。
- 4 个 Retevis 型号均未在真机上测试：请先只读取。H777D 和 RT22MAX 需手动选择（“识别”无法区分它们）。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；915 项结构对比和 380 次与 CHIRP 完全一致的读取 / 写入。
