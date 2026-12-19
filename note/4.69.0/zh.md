# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0，适用于 Microsoft Windows 10/11

### 新内容
- **安全：修复 CodeQL 警告 (5/6)**：RT-950 Pro 完整存储备份的恢复只读取用户选择的文件，绝不使用随请求发送的路径；在测试版本（Linux）中，模拟服务器的地址只有指向本机时才被接受；翻译测试工具不再从命令行获取文件夹和语言
- 图库：64 个品牌 820 个型号（770 个支持信道，684 个支持设置）。

### 说明
- 使用上没有变化：完整存储备份的恢复方式与以前相同。
- 本程序为独立程序，与各电台厂家无关联。
- 测试通过：测试套件的通用部分；电台驱动与 4.68.0 相比没有变化（未重复与 CHIRP 的比较）。

---

本版本还包含 4.68.0 版本的新内容，该版本没有单独发布稳定版。内容如下。

## IU0VYT Flash 4.68.0

### 新内容
- **四款新电台（使用 CHIRP 驱动）**：4 米波段车载台 AnyTone AT-5189（250 个信道）、Wouxun KG-989G（GMRS，400 个信道）、Retevis RB48 Plus（GMRS，30 个固定频率信道）和 WLN KD-C1T（PMR446，16 个信道），含信道和设置
- **与 2026 年 12 月的 CHIRP 保持一致**：Yaesu VX-6（12.5 kHz 步进的频率）、FTM-300DR 和 FTM-150（航空波段的 8.33 kHz 信道、超过 12.75 MHz 的频差、含日文字符的名称；FTM-150 现在也适用于 R 版，名称 8 个字符，接收可到 550 MHz）、Kenwood TH-D74、TH-D75 和 TM-D750（TM-D750 的窄带 FM 和 DR 模式现在写入正确的数值）
- **Ferrite 和 Hiram：更换固件后的 SSB 模块**：转到 Ferrite 和 Hiram 的引导步骤在最后一步提醒安装 SSB 模块：每次回到原厂固件都会把它从电台中清除（在 RT-950 Pro 上观察到）
- **Hiram 已在真实电台上试验**：其卡片上的“未测试”提示已去掉：信道、区域、SSB 模块和固件更换均由作者在 RT-950 Pro 上试验过

### 说明
- 四款新电台已在模拟电台上验证，并与 CHIRP 逐字节比对；均未在真实电台上测试：请先只读取。
- Kenwood TM-D750：用旧版本写入的窄带 FM 或 DR 模式信道，应检查并重新写入。
