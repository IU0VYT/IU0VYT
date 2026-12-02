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
<td align="center"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub><b>Русский</b></sub></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.50.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.50.0)

IU0VYT Flash V.4.50.0 для Microsoft Windows 10/11

### Что нового
- **«Определить» при порте, который не открывается**: поиск сразу останавливается и сообщает причину. Раньше он мгновенно проходил все попытки и заканчивался сообщением «Радиостанция не распознана после 175 попыток (0 с)» (кабель в USB-концентраторе, сообщил пользователь). «Остановить» теперь прерывает и поиск, ожидающий порт: раньше программа отвечала, что запись прерывать нельзя.
- **Тексты, остававшиеся на итальянском в других языках**: исправлено сообщение «Радиостанция не распознана…», которое оставалось наполовину на итальянском (сообщил пользователь).
- **Baofeng UV-5R5**: теперь входит в список моделей вкладки «UV-5RX (5RX)», с которой пользователь её прочитал и записал.
- **Автомобильные радиостанции, 33 новые модели с драйверами CHIRP (каналы и настройки)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 и GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 и KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (также версии с VOX), Midland DBR2500 и Yedro YC-M04VUS.
- **Kenwood, 6 новых автомобильных радиостанций**: TM-271, TM-281, TM-471, TM-V71, TM-D710 и TM-D710G, программируются по одному каналу через порт PC (только каналы).
- Галерея: 744 моделей 58 марок (694 с каналами, 633 с настройками).

### Примечания
- Ни одна из новых моделей не проверена на настоящей радиостанции: сначала только чтение. Радиостанции, которые представляются другой моделью того же семейства, выбираются вручную.
- Kenwood TM-V71 / TM-D710: чтение 1000 каналов занимает несколько минут.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 986 сравнений структуры и 413 чтений / записей, идентичных CHIRP.
