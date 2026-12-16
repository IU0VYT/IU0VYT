# IU0VYT Flash 4.63.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

IU0VYT Flash V.4.63.0，适用于 Microsoft Windows 10/11

### 新内容
- **RT-950 Pro，新增“重新写入”选项**：在固件窗口中，除“升级”和“替换”外，“重新写入”可把本标签页的固件（原厂、nicFW950 或 Ferrite）重新写入电台，即使版本相同：用于退出误写入的服务固件“Backup & Restore”，或补救失败的写入
- **更简洁的固件窗口**：缩短了说明和标注，删去技术备注和重复语句，服务固件和下载链接的方框可折叠
- **Hiram 及基于 Ferrite 的衍生固件**：除信道外，还可管理与 Ferrite 共有的设置；无签名的 .ffw 文件（hiram-tx.ffw）可从 Ferrite 标签页写入，带有警告，并进行同样的哈希和存储区域检查
- **带 5 系列引导程序的 Quansheng UV-K5**：按自由软件 K5TOOL（GNU GPL v3）公开的协议，以加密传输升级固件
- **隐私**：“Info”标签页中的说明和 PRIVACY.md 文件：程序不收集数据；启动时的更新检查可以关闭；已从代码注释中删除报告缺陷者的姓名
- 图库：64 个品牌 812 个型号（762 个支持信道，676 个支持设置）。

### 说明
- 新功能已在模拟电台上验证。程序检查过真实的 Hiram 文件，但 Hiram 和 5 系列引导程序尚未在真实电台上试验：请先只读取。
- 软件包中不含任何固件：文件从各自作者的页面下载，并继续适用其各自的许可证。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1217 项结构对比和 504 次与 CHIRP 完全一致的读取 / 写入。
