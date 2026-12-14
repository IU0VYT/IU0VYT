# IU0VYT Flash 4.60.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

IU0VYT Flash V.4.60.0，适用于 Microsoft Windows 10/11

### 新内容
- **Radtel RT-950 Pro 搭配 Ferrite 0.9.12**：修正了从 Ferrite 卡片每次连接时出现的“电台版本未知”错误（信道、设置、.ffw 文件的各部分）
- **RT-950 Pro，恢复完整存储器副本**：第一次尝试不再以错误结束。服务固件不会确认最后的保存：现在程序会重新读取并检查所有已写入的块，然后自行完成（测试版功能）
- **RT-950 Pro，测试版中的固件切换**：原厂固件、nicFW950 和 Ferrite 之间可任意方向切换，带有逐步引导流程、可打开简短说明的小“i”按钮，并且在每次涉及 Ferrite 的切换之前由程序检查完整存储器副本。稳定版仍保留原厂固件与 nicFW950 之间的切换
- 图库：64 个品牌 812 个型号（762 个支持信道，676 个支持设置）。

### 说明
- 涉及 Ferrite 的切换和完整副本的恢复属于测试功能：仅在测试版中出现，并已在模拟电台上验证；真实电台上的测试正在进行。
- 测试功能的新文本为意大利语和英语。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1217 项结构对比和 504 次与 CHIRP 完全一致的读取 / 写入。
