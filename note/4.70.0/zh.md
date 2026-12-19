# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0，适用于 Microsoft Windows 10/11

### 新内容
- **刷入 Dondji 固件的 Quansheng UV-K5 / UV-K6 V3**：使用 CHIRP 驱动的新选项卡：1024 个信道，名称也可使用汉字；只写入信道，绝不写入设置和校准数据
- **“克隆模式”下的 Kenwood TM-D710 和 TM-D710G**：两个使用 CHIRP 驱动的新“完整复制”选项卡，与逐个信道读取的选项卡并列：一次读取并写入全部存储内容；1000 个信道、亚音、DCS、独立发射频率；从电台读出的设置原样写回
- **主页选项卡**：品牌框中用网站首页的两个小电台取代了两个入侵者
- **安全**：从翻译测试台中移除了“eval”（CodeQL 第 64 号警告）
- 图库：64 个品牌 820 个型号（770 个支持信道，684 个支持设置）。

### 说明
- 三个新选项卡已在模拟电台上验证，并与 CHIRP 逐字节比较；均未在真实电台上测试：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
