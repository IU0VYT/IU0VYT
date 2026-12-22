# IU0VYT Flash 4.77.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.77.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.77.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.77.0)

IU0VYT Flash V.4.77.0，适用于 Microsoft Windows 10/11

### 新内容
- **刷入 BARA 的 Radtel RT-950 Pro，语言选择**：修复了“选择语言…”按钮的“404 Not Found”错误（向作者页面请求语言列表时用了错误的文件名）；该区域现在说明：选择语言后程序会自动下载并安装该语言的固件和文本，同时保留用已下载的两个文件手动操作的方式
- **Radtel RT-950 Pro，完整存储备份**：更换固件的步骤现在说明：需要的是在 Radtel 原厂固件下做的备份；在原厂固件选项卡中，换固件之前先做这份备份，在其他固件（nicFW950、Ferrite、Hiram、BARA）的选项卡中则指定这一份，不再要求新做
- **Bajeton BJ-8300，固件窗口**：现在说明固件可以更新、可以完全替换为非原厂固件 TEMPRA、也可以恢复为原厂固件，并附上两种固件的下载链接
- **Icom ID-31A、ID-51、ID-51 Plus 和 ID-51 Plus2**：设置中新增 D-STAR 呼号列表（MYCALL、URCALL、中继），与 CHIRP 一样为只读
- 图库：64 个品牌 829 个型号（779 个支持信道，701 个支持设置）。

### 说明
- BARA 的语言选择已用作者的真实页面（BARA 2.2.9，意大利语：列表、下载和校验值核对）和模拟电台测试，尚未在真实电台上测试。D-STAR 列表已与 CHIRP 对比。
- 本程序为独立程序，与各电台厂家无关联。
- 测试通过：通用部分和固件测试；未重复与 CHIRP 的比对（驱动未改动）。
