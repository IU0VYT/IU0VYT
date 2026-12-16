# IU0VYT Flash 4.61.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.61.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0)

IU0VYT Flash V.4.61.0，适用于 Microsoft Windows 10/11

### 新内容
- **RT-950 Pro，恢复完整内存副本**：第一次尝试即可成功。现在写入后立即进行数据块的最终检查：以前是在一段等待之后才检查，其间服务固件已回到初始速率，电台看起来没有应答（测试版功能）
- **装有 Ferrite 的 RT-950 Pro**：“识别”和自动识别都能认出电台；以前必须手动选择标签页，并且会出现“有设备应答但无法读取”的提示
- **标签页已打开时的“识别”**：对于装有 nicFW950 或 Ferrite 的 RT-950 Pro 以及装有 nicFW 的电台，只需简短检查，无需重新读取全部内存
- **RT-950 Pro 的固件窗口**：新增关于服务固件“Backup & Restore”的说明框（何时需要、如何使用、下载按钮），新增下载最新版原厂固件、nicFW950、Ferrite 和服务固件的页面链接，新增“复制日志”按钮；一次恢复只对一次固件更换有效
- 图库：64 个品牌 812 个型号（762 个支持信道，676 个支持设置）。

### 说明
- 恢复完整副本以及涉及 Ferrite 的步骤仍是测试功能。作者已用 4.60.0 在真实的 RT-950 Pro 上试过；本版的修正已在行为与真机一致的模拟电台上验证。
- 固件窗口的新文字为意大利语和英语。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1217 项结构对比和 504 次与 CHIRP 完全一致的读取 / 写入。
