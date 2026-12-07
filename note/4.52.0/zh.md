# IU0VYT Flash 4.52.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.52.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.52.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.52.0)

IU0VYT Flash V.4.52.0，适用于 Microsoft Windows 10/11

### 新内容
- **使用 CHIRP 驱动的车载台**：AnyTone AT-5888UV（还有 Intek HR-2040、Polmar DB-50M、Powerwerx DB-750X）、Leixen VV-898 / VV-898S / VV-898E 和 Jetstream JT270M / JT270MH（也支持两个 99 信道的存储区）、TYT TH-9000 / Luiton LT-580 / Retevis RT9000D、Kenwood TK-760 / TK-762 / TK-768 和 TK-860 / TK-862 / TK-868、Yaesu FT-8800（双频，1024 个信道）、Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G、Jetstream JT220M
- **Retevis RB86**：CHIRP 中没有的 GMRS 车载台：信道和名称取自厂商软件
- **从电缆窗口输入编程密码**：适用于 Retevis RB86、TIDRADIO TD-M11、Retevis C6 / C66、Radioddity Echo 和 Baofeng DR-1801UV：由用户输入，程序像厂商软件一样把它发送给电台；在 TD-M11 上还可以在设置中查看、修改和删除
- **修复**：在 TYT TH-UV88 / TH-UV98、Retevis RT85 / RA89 / P2 / P62 和 Explorer QRZ-1 上移动信道不再导致程序错误（自 4.2 版起存在的缺陷）
- 图库：62 个品牌 765 个型号（715 个支持信道，646 个支持设置）。

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1071 项结构对比和 452 次与 CHIRP 完全一致的读取 / 写入。
