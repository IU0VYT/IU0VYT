# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

GitHub 上的发布页面（英文），含下载：[V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0，适用于 Microsoft Windows 10/11

### 新内容
- **Ferrite 和 Hiram：从 Radtel 真实文件中取得 SSB 模块**：修正了“安装 SSB 模块…”：使用所有原厂 .BTF 文件（V0.27、V0.29、V0.30）时都提示“此文件中没有 SSB 模块”。Radtel 的文件以一个短块结尾，程序在查找之前就把它们排除了。现在可以找到模块；不属于 RT-950 Pro 的文件有单独的提示。从 Ferrite 和 Hiram 返回原厂固件时也做了同样的修正
- 图库：64 个品牌 816 个型号（766 个支持信道，680 个支持设置）。

### 说明
- 已在真实的 RT-950 Pro 上测试成功：使用 Hiram 时，安装 SSB 模块、区域以及返回原厂固件 V0.30；使用 Ferrite 时，安装 SSB 模块。
- 本程序为独立程序，与各电台厂家无关联。
- 完整测试全部通过：通用部分；1225 项结构对比和 507 次与 CHIRP 完全一致的读取 / 写入。

---

本版本还包含 4.47.0 至 4.66.0 各版本的新内容，这些版本没有单独发布稳定版。以下从最新的开始列出。

## IU0VYT Flash 4.66.0

### 新内容
- **Ferrite 和 Hiram：区域**：信道表新增“区域”列，“区域名称”窗口可添加、重命名和删除区域，“分配到区域…”按钮可一次处理多个信道；区域随信道一起读取和写入。修正：程序写入的信道在电台屏幕上不显示，直到给它指定区域（已在装有 Hiram 的 RT-950 Pro 上测试）
- **Ferrite 和 Hiram：SSB 模块**：固件窗口中的“安装 SSB 模块…”按钮：程序从你自己的 Radtel 原厂 .BTF 文件中取出模块，交给开着机的电台，由电台检查并保存；没有该模块时电台只能接收 AM 和 FM
- **RT-950 Pro 的固件窗口**：使用 Hiram 时，按钮、提示和确认词都写 Hiram 而不是 Ferrite；新增按钮，可把完整的存储器备份再保存到另一个文件夹

### 说明
- 区域和 SSB 模块尚未在真实电台上测试：请先读取电台并保存备份。

## IU0VYT Flash 4.65.0

### 新内容
- **使用 Hiram 固件的 Radtel RT-950 Pro**：新卡片“RT-950 Pro（Hiram 固件）”，可自动识别，含信道、设置和固件管理（升级、重新载入、替换）。电台的四种固件（Radtel 原厂、nicFW950、Ferrite、Hiram）可按同一向导步骤在任意方向互相更换；从另一种固件的卡片既不会读取也不会写入电台
- **Ferrite 和 Hiram：更多设置**：新增 45 项，按组划分：呼号、机主卡片、屏幕、扫描、位置与 GPS、APRS、DTMF、短波接收机

### 说明
- Hiram 未在真实电台上试验过：请先只读取；更换固件前，请先做完整的存储器备份并按向导步骤操作。

## IU0VYT Flash 4.64.0

### 新内容
- **三款使用 CHIRP 驱动的新电台**：双频段车载台 Yaesu FT-8000R（50 + 50 个信道）、双频段车载台 Retevis MA1（999 个信道）和 GMRS 中继台 Retevis RT97S（16 个信道），支持信道和设置
- **更新检查**：“Info”标签页中的“每次启动时检查更新”复选框现在在关闭程序后仍会被记住；以前每次重新启动都会丢失该选择
- **隐私**：已从一处代码注释中删除一位 CHIRP 作者的电子邮件地址（保留姓名）

### 说明
- 新电台已在模拟电台上验证，并与 CHIRP 逐字节比较；均未在真机上试过：请先只读取。

## IU0VYT Flash 4.63.0

### 新内容
- **RT-950 Pro，新增“重新写入”选项**：在固件窗口中，除“升级”和“替换”外，“重新写入”可把本标签页的固件（原厂、nicFW950 或 Ferrite）重新写入电台，即使版本相同：用于退出误写入的服务固件“Backup & Restore”，或补救失败的写入
- **更简洁的固件窗口**：缩短了说明和标注，删去技术备注和重复语句，服务固件和下载链接的方框可折叠
- **Hiram 及基于 Ferrite 的衍生固件**：除信道外，还可管理与 Ferrite 共有的设置；无签名的 .ffw 文件（hiram-tx.ffw）可从 Ferrite 标签页写入，带有警告，并进行同样的哈希和存储区域检查
- **带 5 系列引导程序的 Quansheng UV-K5**：按自由软件 K5TOOL（GNU GPL v3）公开的协议，以加密传输升级固件
- **隐私**：“Info”标签页中的说明和 PRIVACY.md 文件：程序不收集数据；启动时的更新检查可以关闭；已从代码注释中删除报告缺陷者的姓名

### 说明
- 新功能已在模拟电台上验证。程序检查过真实的 Hiram 文件，但 Hiram 和 5 系列引导程序尚未在真实电台上试验：请先只读取。
- 软件包中不含任何固件：文件从各自作者的页面下载，并继续适用其各自的许可证。

## IU0VYT Flash 4.62.0

### 新内容
- **RT-950 Pro：所有固件现在在稳定版中也可用**：完整存储备份与恢复、在原厂固件、nicFW950 和 Ferrite 之间切换，以及写入 .ffw 文件的各部分，不再是测试功能：作者已于 2026 年 12 月 15 日在真实的 RT-950 Pro 上试验，全部一次成功
- **RT-950 Pro 的固件窗口**：Ferrite 各部分按钮旁增加了说明（选择 .ffw 文件后才可用），增加了关于服务固件“Backup & Restore”的提醒（不需要时不要写入，以及补救办法），更新了 .ffw 文件的提示
- **由 Ferrite 派生的固件（例如 Hiram）**：电台被识别为“非官方构建”，只管理信道；设置既不读取也不写入，因为它们的位置可能不同。没有 Ferrite 作者签名的 .ffw 文件不会被写入
- **备份**：写频线窗口中新增“导出一份备份…”按钮：把备份的副本保存到你指定的位置，并读回比较；原文件仍留在原文件夹
- **翻译与许可证**：RT-950 Pro 固件窗口的所有文字现已翻译成 12 种语言；AUTHORS_AND_LICENSES 准确说明了哪些内容来自 nicFW950、Ferrite、Hiram 和 K5TOOL 项目（仅技术事实，没有代码），以及 Ferrite 采用 PolyForm Noncommercial 许可证。Quansheng：带 5 系列引导程序的电台会被识别，程序给出明确提示后停止

### 说明
- RT-950 Pro 的各项功能由作者使用 4.61.0 在真实电台上试验过（原厂固件 V0.30、nicFW950、Ferrite 0.9.12）。本版本的新内容（由 Ferrite 派生的固件、备份导出、5 系列引导程序）是在模拟电台上验证的：Hiram 尚未在真实电台上试验。
- 软件包中不含任何固件：文件从各自作者的页面下载，并继续适用其各自的许可证。

## IU0VYT Flash 4.61.0

### 新内容
- **RT-950 Pro，恢复完整内存副本**：第一次尝试即可成功。现在写入后立即进行数据块的最终检查：以前是在一段等待之后才检查，其间服务固件已回到初始速率，电台看起来没有应答（测试版功能）
- **装有 Ferrite 的 RT-950 Pro**：“识别”和自动识别都能认出电台；以前必须手动选择标签页，并且会出现“有设备应答但无法读取”的提示
- **标签页已打开时的“识别”**：对于装有 nicFW950 或 Ferrite 的 RT-950 Pro 以及装有 nicFW 的电台，只需简短检查，无需重新读取全部内存
- **RT-950 Pro 的固件窗口**：新增关于服务固件“Backup & Restore”的说明框（何时需要、如何使用、下载按钮），新增下载最新版原厂固件、nicFW950、Ferrite 和服务固件的页面链接，新增“复制日志”按钮；一次恢复只对一次固件更换有效

### 说明
- 恢复完整副本以及涉及 Ferrite 的步骤仍是测试功能。作者已用 4.60.0 在真实的 RT-950 Pro 上试过；本版的修正已在行为与真机一致的模拟电台上验证。
- 固件窗口的新文字为意大利语和英语。

## IU0VYT Flash 4.60.0

### 新内容
- **Radtel RT-950 Pro 搭配 Ferrite 0.9.12**：修正了从 Ferrite 卡片每次连接时出现的“电台版本未知”错误（信道、设置、.ffw 文件的各部分）
- **RT-950 Pro，恢复完整存储器副本**：第一次尝试不再以错误结束。服务固件不会确认最后的保存：现在程序会重新读取并检查所有已写入的块，然后自行完成（测试版功能）
- **RT-950 Pro，测试版中的固件切换**：原厂固件、nicFW950 和 Ferrite 之间可任意方向切换，带有逐步引导流程、可打开简短说明的小“i”按钮，并且在每次涉及 Ferrite 的切换之前由程序检查完整存储器副本。稳定版仍保留原厂固件与 nicFW950 之间的切换

### 说明
- 涉及 Ferrite 的切换和完整副本的恢复属于测试功能：仅在测试版中出现，并已在模拟电台上验证；真实电台上的测试正在进行。
- 测试功能的新文本为意大利语和英语。

## IU0VYT Flash 4.59.0

### 新内容
- **Radtel RT-950 Pro，引导式固件替换**：在固件窗口中，「替换」现在会在原厂固件与 nicFW950 之间一步一步引导：加载前要做什么（保存信道和设置、建议保存完整的存储器副本、备好原厂 .BTF 文件），加载后要做什么；只有勾选了所有行才会开始加载。换成 Ferrite 仍只在测试版本中提供；在 Ferrite 选项卡中只能更新固件，要返回时程序会指引使用作者的 Ferrite Console
- **备用列表由 5 个增至 10 个**：在中继台档案中，可保存的 IK2ANE 以外的地址由 5 个增至 10 个，「备用列表」窗口和地址下拉菜单均如此；已保存的地址保持原位
- **Yaesu FT-70DR / FT-70DE 与 2026 年 12 月的 CHIRP 对齐**：C4FM 数字信道、交叉亚音（仅发射 DCS、亚音 / DCS、DCS / 亚音）、信道名称仅在变化时重写、存储组按电台的方式处理，并新增 13 项设置（共 51 项）

### 说明
- RT-950 Pro 的引导式固件替换依照各固件作者的说明编写，但尚未在真实电台上试过。
- Yaesu FT-70D：已通过与 CHIRP 的比对和模拟电台验证，未在真实电台上验证：请先只读取。

## IU0VYT Flash 4.58.0

### 新内容
- **中继台档案的备用列表**：在「向档案导入中继台」中可保存最多 5 个 IK2ANE 以外的地址，每个地址可带一个可选标签（30 个字符）和一个编号位置；只有可用的地址才会保存，已占用的位置须确认后才会覆盖。已保存的地址会出现在下拉菜单和新按钮「备用列表」的窗口中
- **Radtel RT-950 Pro：每张卡片管理自己的固件**：三张卡片（原厂固件、nicFW950、Ferrite）各有「升级固件」：可更新该卡片的固件，或替换为另外两种之一，程序会检查所选文件是否正确
- **五款手持机和一款车载机（CHIRP 驱动）**：Boristone BR-3、Weierwei VEV-V8 Plus 和 VEV-V6、Kenwood TH-K20、Wouxun KG-UV96G（GMRS）以及车载机 BridgeCom BCM-220；BR-3、KG-UV96G 和 BCM-220 支持设置
- **与 2026 年 12 月的 CHIRP 保持一致**：Kenwood TM-D750（信道频段按电台要求写入）、Wouxun KG-WV50（信道位置）和 KG-UV8D 系列（删除的信道与出厂电台一致）

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。
- Yaesu FT-70D：尚未跟进 CHIRP 驱动 12 月的改动；行为与 4.57 版相同。

## IU0VYT Flash 4.57.0

### 新内容
- **使用 CHIRP 驱动的五款车载台**：AnyTone AT-5888UV III（750 个信道）、Retevis RA87（GMRS，左右两侧各 100 个信道）、BTECH UV-50X3（左右两侧各 500 个信道）、Yaesu FTM-300DR 和 FTM-150E（999 个信道，复制由电台发起）
- **五款电台的设置**：采用 CHIRP 的设置项；敏感项目（频段限制、电台遥毙、开机密码）不包含在内

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。

## IU0VYT Flash 4.56.0

### 新内容
- **使用 CHIRP 驱动的八款车载台**：Luiton LT-725UV, Baojie BJ-218 (也包括 Zastone 和 Hesenate) 和 BJ-318 (每个频段 128 个信道), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus 和 KG-UV920P-A (999 个信道), Retevis RT98 (199 个信道，也包括 PMR446 和 Freenet 版本)
- **其中七款电台的设置**：除 Baojie BJ-318 外的全部型号，采用 CHIRP 的设置项；敏感项目（频段限制、电台遥毙、出厂数据）不包含在内

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。

## IU0VYT Flash 4.55.0

### 新内容
- **使用 CHIRP 驱动的八款车载台**：TYT TH-7800 和 TH-9800（800 个信道）、Kenwood TM-D750（1000 个信道，含 D-STAR）、Yaesu FTM-350（每侧 501 个信道）、Alinco DR-735T / DR-735E（1000 个信道）、Retevis RA86（GMRS，99 个信道）、Baojie BJ-9900（每侧 128 个信道）和 Zastone ZT-D9000（512 个信道）
- **又有十款电台支持设置**：TYT TH-7800 和 TH-9800、Retevis RA86 和 RA25、AnyTone AT-779UV、Radioddity DB20-G、Yaesu FT-8800、FT-90R、FT-2900 / FT-1900 和 FTM-350（APRS 呼号），设置项与 CHIRP 相同

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。

## IU0VYT Flash 4.54.0

### 新内容
- **使用 CHIRP 驱动的 Yaesu 车载台**：FT-2800M（200 个信道）、FT-2900 / FT-1900（200 个信道；R 版、E 版和扩展发射版共用一个卡片：程序会记住读取时电台报告的版本，并在写入时使用）、FT-8100R（VHF 99 个信道和 UHF 99 个信道）、FT-90R（180 个信道）、FTM-3200D 和 FTM-7250D（199 个信道，模拟部分）；克隆由电台发起
- **使用 CHIRP 驱动的 Icom IC-2730A / IC-2730E 和 Wouxun KG-WV50**：Icom 双频段车载台和 Wouxun 手持机的信道（名称最多 12 个字符，也支持中文）
- **修复**：使用 F4HWN Fusion 5.x 固件（Quansheng UV-K1 和 UV-K5 V3）时移动信道不再导致程序错误（自 4.15 版起存在的缺陷）

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。

## IU0VYT Flash 4.53.0

### 新内容
- **使用 CHIRP 驱动的 Icom 车载台**：IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 和 ID-5100：信道，另有 IC-2300H 的设置以及 IC-2200H、IC-2820H 和 ID-800H 的 D-STAR 呼号列表；ID-5100 的三种存储器大小（取决于固件）都可以读取
- **使用 CHIRP 驱动的 Yaesu 车载台**：FT-1802M（200 个信道）和 FT-1500M（130 个信道）；克隆由电台发起
- **自动识别**：如果写频线的端口无法打开（缺少写频线驱动、端口被其他程序占用），搜索不再不停地重新开始：状态栏会提示端口无法打开，诊断记录不再被填满，端口恢复可用后搜索会自动继续

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。

## IU0VYT Flash 4.52.0

### 新内容
- **使用 CHIRP 驱动的车载台**：AnyTone AT-5888UV（还有 Intek HR-2040、Polmar DB-50M、Powerwerx DB-750X）、Leixen VV-898 / VV-898S / VV-898E 和 Jetstream JT270M / JT270MH（也支持两个 99 信道的存储区）、TYT TH-9000 / Luiton LT-580 / Retevis RT9000D、Kenwood TK-760 / TK-762 / TK-768 和 TK-860 / TK-862 / TK-868、Yaesu FT-8800（双频，1024 个信道）、Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G、Jetstream JT220M
- **Retevis RB86**：CHIRP 中没有的 GMRS 车载台：信道和名称取自厂商软件
- **从电缆窗口输入编程密码**：适用于 Retevis RB86、TIDRADIO TD-M11、Retevis C6 / C66、Radioddity Echo 和 Baofeng DR-1801UV：由用户输入，程序像厂商软件一样把它发送给电台；在 TD-M11 上还可以在设置中查看、修改和删除
- **修复**：在 TYT TH-UV88 / TH-UV98、Retevis RT85 / RA89 / P2 / P62 和 Explorer QRZ-1 上移动信道不再导致程序错误（自 4.2 版起存在的缺陷）

### 说明
- 新增的电台都未在真实硬件上测试过：请先只读取。

## IU0VYT Flash 4.51.0

### 新内容
- **Kenwood 车载台**：TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G（信道和 24 项设置）以及 TK-7102, TK-8102, TK-7108, TK-8108（信道和 8 项设置），使用 CHIRP 的驱动
- **装有 Ferrite 的 Radtel RT-950 Pro**：可读写 34 项设置（由电台自行校验）；可在固件窗口打开 .ffw 更新文件，并校验作者签名和校验和
- **编程密码**：在 Baofeng DM-32UV 上不再阻止读取和写入；在 Radioddity GM-30 系列上程序会尝试继续，只有电台自己不再继续时才停止
- **仅限测试版本**：针对 RT-950 Pro：恢复完整存储器备份以及写入 Ferrite 的各部分——实验性功能，尚未在真机上试验

### 说明
- 新增的电台和功能均未在真机上试验：请先只做读取。
- .ffw 文件尚未用 Ferrite 作者的真实文件打开过；RT-950 Pro 实验性功能的文字目前只有英文。

## IU0VYT Flash 4.50.0

### 新内容
- **端口打不开时的“识别”**：搜索会立即停止并说明原因。以前它会瞬间跑完所有尝试，并以“175 次尝试后未识别到电台（0 秒）”结束（写频线接在 USB 集线器上，由用户报告）。“停止”现在也能中止正在等待端口的搜索：以前会回答写入不能中断。
- **其他语言中残留的意大利语文字**：修正了“未识别到电台…”这条消息，它以前有一半仍是意大利语（由用户报告）。
- **Baofeng UV-5R5**：现已列入“UV-5RX (5RX)”选项卡的型号，一位用户用它完成了读取和写入。
- **车载台，新增 33 个使用 CHIRP 驱动的型号（信道和设置）**：BTECH UV-2501、UV-2501+220、UV-5001、UV-25X2、UV-25X4、UV-50X2、GMRS-20V2、GMRS-50X1 和 GMRS-50V2；QYT KT-8900、KT-8900R、KT-UV980、KT-7900D、KT-8900D、KT-5800、KT-980 Plus、KT-WP12 和 KT-5000；WACCOM MINI-8900；Luiton LT-588UV；Anysecu WP-9900；Radioddity DB25-G；AnyTone AT-778UV、Retevis RT95、CRT Micron UV（含 VOX 版本）、Midland DBR2500 和 Yedro YC-M04VUS。
- **Kenwood，新增 6 个车载台**：TM-271、TM-281、TM-471、TM-V71、TM-D710 和 TM-D710G，通过 PC 接口逐个信道编程（仅信道）。

### 说明
- 新增型号均未在真实电台上测试：请先只读取。把自己识别为同系列另一个型号的电台需要手动选择。
- Kenwood TM-V71 / TM-D710：读取 1000 个信道需要几分钟。

## IU0VYT Flash 4.49.0

### 新内容
- **装有 nicFW950 固件（第 4、5、6 版）的 Radtel RT-950 Pro**：该卡片现在使用此固件的数据（信道位置、功率等级、自动带宽、通信方式），并有自己的设置表。此前这些版本的信道读取不正确。装有 nicFW880 的 RT-880 没有变化。
- **装有 Ferrite 固件的 Radtel RT-950 Pro**：新的实验性卡片，用于读取和写入信道（最多 4000 个）。需手动选择。
- **Radtel RT-950 Pro，完整存储备份（4 MiB）**：固件窗口中的新按钮，需配合 nicFW 作者的“Backup & Restore”固件使用。保存为 .950spi 文件。仅读取：尚无恢复功能。
- **nicFW 作者为 RT-950 Pro 提供的固件**：可识别并说明 nicFW950 6.00.19d、“Backup & Restore”、“recovery”以及测试固件。
- **Retevis，源自厂家程序的 4 个新型号**：H777D 的 FRS 和 PMR 版本（16 个带名称的信道）、RT22MAX（14 个信道、7 项设置，编程密码列在设置中）、RT7（16 个信道和 15 项设置）。
- **电台的卡片已打开时手动点击“识别”**：不再重新读取整个存储：只做一次简短检查，并提示电台已识别（在 Bajeton BJ-9000 上发现并测试）。新按钮“忘记已识别的电台”。
- **自动识别**：当电台已应答、程序正在查找型号时，会显示提示“已检测到电台：正在查找型号，请稍候。”

### 说明
- RT-950 Pro 的新功能（nicFW950、Ferrite、完整备份）未在真机上测试：请先只读取。“Backup & Restore”固件只能用于 RT-950 Pro。
- 4 个 Retevis 型号均未在真机上测试：请先只读取。H777D 和 RT22MAX 需手动选择（“识别”无法区分它们）。

## IU0VYT Flash 4.48.0

### 新内容
- **备份后写入**：勾选“先读取电台并保存备份”时，写入可能立即以“电台无响应”结束。有些电台在每次连接后都会重启，即使只是读取（在 Baofeng UV-5R III 和 UV-5R5 上发现，由两位用户报告）。现在程序会等待并重试，直到电台重新就绪（最长 45 秒）。此修正适用于所有电台。
- **界面语言**：去掉了其他 12 种语言中残留的意大利语：错误信息、读取和写入窗口的标题以及进度行（“正在读取… 90%”）。
- **Retevis，根据厂家程序新增 8 个型号**：RT17、RT617、RT67、RT667、RB635 和 RT618（信道和设置）；B3S 和 B63S（信道和 9 项设置）。
- **编程密码**：在 Radtel RT-13、RT-830、RT-850、RT-69 GPS、RT-4D、RT-6D、RT-1000 Pro、Bajeton DM-5000 以及 Baofeng BF-T17 / BF-T18 / GT-18 系列上不再阻止读取和写入；密码保持不变。
- **Baofeng UV-5R5**：现已列入型号列表，位于 UV-5R 卡片下。

### 说明
- 备份后写入的修正已用模拟电台测试，尚未在真机上测试。
- 8 个 Retevis 型号均未在真机上测试：请先只读取。B3S 和 B63S 的应答与 Baofeng UV-5R 相同：需要手动选择卡片。

## IU0VYT Flash 4.47.0

### 新内容
- **Retevis，新增 24 款取自厂家程序的型号**：B3B、B63B、RT22P、RT622P、RB666、RB666P（信道存储与新版 H777 相同）；RB45、RB645、RB47；B3H、B63H、RB647、RT68H、RT668H、NR10、NR610、RB66S、RB666S、RT68B、RT668B、RB669（T18 系列）；RB65、RB66、RB66P（每个信道一个频率和一个亚音）。连接、读取和写入均从零重写，并用各程序的出厂数据文件核对。RB66 与 RB66P，以及 RB669、RT68H 与 RT668H 的应答代号相同：需要手动选择正确的卡片。
- **24 款 Retevis 型号的设置**：共 241 项（静噪、发射限时、VOX、扫描、语音提示、省电、按键音、侧键……）。只提供该型号的厂家程序显示的项目；24 个出厂文件中的数值全部是允许的选项。
- **编程密码**：在这 24 款 Retevis 型号和新版 Retevis H777 上，它不会阻止读取或写入，与 CHIRP 相同（厂家程序则会在密码与用户输入的不一致时停止）。它是设置中的一项，以明文显示：可以查看、修改和清除。长度和字符与厂家程序一致：6 个字符（RB45、RB645、RB47 和 RB66 为 3 个；RB66P 为 4 个），数字和字母（RB65 和 RB66 仅限数字）。B3H、B63H、RB45、RB645、RB66 和 RB666 的厂家程序不显示密码输入框，对此有一条警告提示。
- **为原先只有信道的电台增加设置**：AnyTone 系列（AT-D868UV、AT-D878UV、AT-D878UV II Plus、BTECH DMR-6X2 和 DMR-6X2 PRO：27 项，依据 qdmr 和 dmrconfig 的存储说明）；TYT MD-UV380、MD-UV390、MD-2017 和 MD-9600、Retevis RT3S 和 RT82（与 Baofeng DM-1701 相同的项目）；使用 nicFW880 / nicFW950 固件的 Radtel RT-880 和 RT-950 Pro（17 项，依据固件作者的文档）；TID TD-UV68（与 TD-H8 相同的项目）；使用 M7OCM 固件的 Radtel RT-890（53 项）。
- **测试版**：版本号高于已发布的最新稳定版的程序会显示一条警告栏（“测试版（beta 测试）…”），并且只有它才会提示下一个测试版，测试版始终从 GitHub 下载。使用稳定版的用户看不到测试版。

### 说明
- 这 24 款 Retevis 电台的信道和设置均未在真机上测试：请先只读取，然后只改一项无害的设置。如果电台的应答出乎意料，读取会停止并给出提示，不会向电台写入任何内容。
- 电台已设有编程密码时，程序仍会尝试读取和写入，与 CHIRP 相同：这一点未在真机上测试。
- RB66 与 RB66P，以及 RB669、RT68H 与 RT668H 的应答代号相同：需要手动选择正确的卡片。
