# IU0VYT Flash 4.53.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.53.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.53.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.53.0)

IU0VYT Flash V.4.53.0，适用于 Microsoft Windows 10/11

### 新内容
- **使用 CHIRP 驱动的 Icom 车载台**：IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 和 ID-5100：信道，另有 IC-2300H 的设置以及 IC-2200H、IC-2820H 和 ID-800H 的 D-STAR 呼号列表；ID-5100 的三种存储器大小（取决于固件）都可以读取
- **使用 CHIRP 驱动的 Yaesu 车载台**：FT-1802M（200 个信道）和 FT-1500M（130 个信道）；克隆由电台发起
- **自动识别**：如果写频线的端口无法打开（缺少写频线驱动、端口被其他程序占用），搜索不再不停地重新开始：状态栏会提示端口无法打开，诊断记录不再被填满，端口恢复可用后搜索会自动继续
- 图库：62 个品牌 776 个型号（726 个支持信道，650 个支持设置）。

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1109 项结构对比和 465 次与 CHIRP 完全一致的读取 / 写入。
