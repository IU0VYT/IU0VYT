# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0，适用于 Microsoft Windows 10/11

### 新内容
- **Ferrite 和 Hiram：从 Radtel 真实文件中取得 SSB 模块**：修正了“安装 SSB 模块…”：使用所有原厂 .BTF 文件（V0.27、V0.29、V0.30）时都提示“此文件中没有 SSB 模块”。Radtel 的文件以一个短块结尾，程序在查找之前就把它们排除了。现在可以找到模块；不属于 RT-950 Pro 的文件有单独的提示。从 Ferrite 和 Hiram 返回原厂固件时也做了同样的修正
- 图库：64 个品牌 816 个型号（766 个支持信道，680 个支持设置）。

### 说明
- 已在 Radtel 的三个真实文件（V0.27、V0.29、V0.30）中找到 SSB 模块；向电台发送模块尚未在真实电台上测试。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1225 项结构对比和 507 次与 CHIRP 完全一致的读取 / 写入。
