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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 для Microsoft Windows 10/11

### Что нового
- **Безопасность: исправлены предупреждения CodeQL (5/6)**: восстановление полной копии памяти RT-950 Pro читает только файл, выбранный пользователем, а не путь, присланный в запросе; в тестовой сборке (Linux) адреса имитируемых серверов принимаются, только если они указывают на этот компьютер; тестовый стенд переводов больше не берёт папку и язык из командной строки
- Галерея: 820 моделей 64 марок (770 с каналами, 684 с настройками).

### Примечания
- В работе ничего не меняется: полная копия памяти восстанавливается как раньше.
- Независимая программа, не связанная с производителями радиостанций.
- Тесты пройдены: общая часть набора тестов; драйверы радиостанций не изменились по сравнению с 4.68.0 (сравнения с CHIRP не повторялись).

---

Эта версия включает также новшества версии 4.68.0, у которой не было собственного стабильного выпуска. Вот они.

## IU0VYT Flash 4.68.0

### Что нового
- **Четыре новые радиостанции с драйверами CHIRP**: автомобильная радиостанция на диапазон 4 м AnyTone AT-5189 (250 каналов), Wouxun KG-989G (GMRS, 400 каналов), Retevis RB48 Plus (GMRS, 30 каналов с фиксированной частотой) и WLN KD-C1T (PMR446, 16 каналов), с каналами и настройками
- **Согласование с CHIRP декабря 2026 года**: Yaesu VX-6 (частоты с шагом 12,5 кГц), FTM-300DR и FTM-150 (каналы 8,33 кГц авиационного диапазона, сдвиги более 12,75 МГц, имена с японскими символами; FTM-150 теперь подходит и для версии R, с именами из 8 символов и приёмом до 550 МГц), Kenwood TH-D74, TH-D75 и TM-D750 (на TM-D750 узкая FM и режим DR теперь записываются правильными значениями)
- **Ferrite и Hiram: модуль SSB после смены прошивки**: пошаговая процедура перехода на Ferrite и на Hiram последним шагом напоминает установить модуль SSB: каждый возврат к оригинальной прошивке удаляет его из радиостанции (замечено на RT-950 Pro)
- **Hiram проверена на настоящей радиостанции**: с её карточки снято предупреждение «не проверена»: каналы, зоны, модуль SSB и смену прошивок автор проверил на RT-950 Pro

### Примечания
- Четыре новые радиостанции проверены на имитаторах и побайтно сверены с CHIRP; ни одна не проверена на реальной радиостанции: сначала только чтение.
- Kenwood TM-D750: канал в узкой FM или в режиме DR, записанный предыдущей версией, следует проверить и записать заново.
