# IU0VYT Flash 4.88.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.88.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.88.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.88.0)

IU0VYT Flash V.4.88.0，适用于 Microsoft Windows 10/11

### 新内容
- **Retevis RT83**：DMR 与模拟手持电台（64 个区域，每区 16 个信道），协议取自厂家程序：1024 个模拟和 DMR 信道，名称 10 个字符，区域名称，以及 8 项常规设置（静噪、VOX、发射限时、省电及其延时、背光、键盘锁、语言）。把信道放入尚不存在的区域时，会创建缺少的区域。联系人、群组、密钥、扫描列表和密码保持电台原样。
- **复制中继台和信道**：向 Retevis RT68D、RT668D、P4 和 P64，Kenwood NX-700 / NX-800 以及 Yaesu FT-7100M 复制时，存档中的中继台和取自其他电台的信道总是被丢弃（“未复制该信道”）。已修正。
- 图库：64 个品牌 857 个型号（807 个支持信道，718 个支持设置）。

### 说明
- RT83 已用模拟电台和厂家程序的出厂文件进行测试，尚未在真实电台上测试：第一次请只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 已通过的测试：完整测试套件，包括与 CHIRP 的逐字节比较。
