# IU0VYT Flash 4.50.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.50.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0)

IU0VYT Flash V.4.50.0，适用于 Microsoft Windows 10/11

### 新内容
- **端口打不开时的“识别”**：搜索会立即停止并说明原因。以前它会瞬间跑完所有尝试，并以“175 次尝试后未识别到电台（0 秒）”结束（写频线接在 USB 集线器上，由用户报告）。“停止”现在也能中止正在等待端口的搜索：以前会回答写入不能中断。
- **其他语言中残留的意大利语文字**：修正了“未识别到电台…”这条消息，它以前有一半仍是意大利语（由用户报告）。
- **Baofeng UV-5R5**：现已列入“UV-5RX (5RX)”选项卡的型号，一位用户用它完成了读取和写入。
- **车载台，新增 33 个使用 CHIRP 驱动的型号（信道和设置）**：BTECH UV-2501、UV-2501+220、UV-5001、UV-25X2、UV-25X4、UV-50X2、GMRS-20V2、GMRS-50X1 和 GMRS-50V2；QYT KT-8900、KT-8900R、KT-UV980、KT-7900D、KT-8900D、KT-5800、KT-980 Plus、KT-WP12 和 KT-5000；WACCOM MINI-8900；Luiton LT-588UV；Anysecu WP-9900；Radioddity DB25-G；AnyTone AT-778UV、Retevis RT95、CRT Micron UV（含 VOX 版本）、Midland DBR2500 和 Yedro YC-M04VUS。
- **Kenwood，新增 6 个车载台**：TM-271、TM-281、TM-471、TM-V71、TM-D710 和 TM-D710G，通过 PC 接口逐个信道编程（仅信道）。
- 图库：58 个品牌 744 个型号（694 个支持信道，633 个支持设置）。

### 说明
- 新增型号均未在真实电台上测试：请先只读取。把自己识别为同系列另一个型号的电台需要手动选择。
- Kenwood TM-V71 / TM-D710：读取 1000 个信道需要几分钟。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；986 项结构对比和 413 次与 CHIRP 完全一致的读取 / 写入。
