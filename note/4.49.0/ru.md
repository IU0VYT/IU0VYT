# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 для Microsoft Windows 10/11

### Что нового
- **Radtel RT-950 Pro с прошивкой nicFW950 (версии 4, 5 и 6)**: вкладка теперь использует данные этой прошивки (расположение каналов, уровни мощности, автоматическая ширина полосы, соединение) и имеет свою таблицу настроек. Раньше каналы этих версий читались неправильно. RT-880 с nicFW880 не меняется.
- **Radtel RT-950 Pro с прошивкой Ferrite**: новая экспериментальная вкладка для чтения и записи каналов (до 4000). Выбирается вручную.
- **Radtel RT-950 Pro, полная копия памяти (4 МиБ)**: новая кнопка в окне прошивки, для работы с прошивкой «Backup & Restore» автора nicFW. Сохраняет файл .950spi. Только чтение: восстановления пока нет.
- **Прошивки автора nicFW для RT-950 Pro**: распознаются и описаны nicFW950 6.00.19d, «Backup & Restore», «recovery» и тестовые прошивки.
- **Retevis, 4 новые модели, взятые из программ производителя**: H777D в версиях FRS и PMR (16 каналов с именами), RT22MAX (14 каналов, 7 настроек и пароль программирования среди настроек), RT7 (16 каналов и 15 настроек).
- **«Опознать», нажатая вручную при уже открытой вкладке радиостанции**: программа больше не перечитывает всю память: она делает короткую проверку и сообщает, что радиостанция уже опознана (замечено и проверено на Bajeton BJ-9000). Новая кнопка «Забыть уже распознанные радиостанции».
- **Автоматическое опознавание**: когда радиостанция ответила и программа ищет модель, появляется сообщение «Радиостанция обнаружена: идёт поиск модели. Подождите.».
- Галерея: 710 моделей 54 марок (660 с каналами, 606 с настройками).

### Примечания
- Новшества для RT-950 Pro (nicFW950, Ferrite, полная копия) на настоящей радиостанции не проверены: сначала только чтение. Прошивку «Backup & Restore» можно использовать только на RT-950 Pro.
- Ни одна из 4 моделей Retevis не проверена на настоящей радиостанции: сначала только чтение. H777D и RT22MAX выбираются вручную («Опознать» их не различает).
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 915 сравнений структуры и 380 чтений / записей, идентичных CHIRP.
