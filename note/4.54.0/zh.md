# IU0VYT Flash 4.54.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.54.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.54.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.54.0)

IU0VYT Flash V.4.54.0，适用于 Microsoft Windows 10/11

### 新内容
- **使用 CHIRP 驱动的 Yaesu 车载台**：FT-2800M（200 个信道）、FT-2900 / FT-1900（200 个信道；R 版、E 版和扩展发射版共用一个卡片：程序会记住读取时电台报告的版本，并在写入时使用）、FT-8100R（VHF 99 个信道和 UHF 99 个信道）、FT-90R（180 个信道）、FTM-3200D 和 FTM-7250D（199 个信道，模拟部分）；克隆由电台发起
- **使用 CHIRP 驱动的 Icom IC-2730A / IC-2730E 和 Wouxun KG-WV50**：Icom 双频段车载台和 Wouxun 手持机的信道（名称最多 12 个字符，也支持中文）
- **修复**：使用 F4HWN Fusion 5.x 固件（Quansheng UV-K1 和 UV-K5 V3）时移动信道不再导致程序错误（自 4.15 版起存在的缺陷）
- 图库：62 个品牌 784 个型号（734 个支持信道，650 个支持设置）。

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1141 项结构对比和 477 次与 CHIRP 完全一致的读取 / 写入。
