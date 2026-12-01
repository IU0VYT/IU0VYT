# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0，适用于 Microsoft Windows 10/11

### 新内容
- **备份后写入**：勾选“先读取电台并保存备份”时，写入可能立即以“电台无响应”结束。有些电台在每次连接后都会重启，即使只是读取（在 Baofeng UV-5R III 和 UV-5R5 上发现，由两位用户报告）。现在程序会等待并重试，直到电台重新就绪（最长 45 秒）。此修正适用于所有电台。
- **界面语言**：去掉了其他 12 种语言中残留的意大利语：错误信息、读取和写入窗口的标题以及进度行（“正在读取… 90%”）。
- **Retevis，根据厂家程序新增 8 个型号**：RT17、RT617、RT67、RT667、RB635 和 RT618（信道和设置）；B3S 和 B63S（信道和 9 项设置）。
- **编程密码**：在 Radtel RT-13、RT-830、RT-850、RT-69 GPS、RT-4D、RT-6D、RT-1000 Pro、Bajeton DM-5000 以及 Baofeng BF-T17 / BF-T18 / GT-18 系列上不再阻止读取和写入；密码保持不变。
- **Baofeng UV-5R5**：现已列入型号列表，位于 UV-5R 卡片下。
- 图库：54 个品牌 705 个型号（655 个支持信道，604 个支持设置）。

### 说明
- 备份后写入的修正已用模拟电台测试，尚未在真机上测试。
- 8 个 Retevis 型号均未在真机上测试：请先只读取。B3S 和 B63S 的应答与 Baofeng UV-5R 相同：需要手动选择卡片。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；915 项结构对比和 380 次与 CHIRP 完全一致的读取 / 写入。
