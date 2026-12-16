# IU0VYT Flash 4.61.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.61.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.61.0)

IU0VYT Flash V.4.61.0 для Microsoft Windows 10/11

### Что нового
- **RT-950 Pro, восстановление полной копии памяти**: выполняется с первой попытки. Итоговая проверка блоков теперь делается сразу после записи: раньше она шла после ожидания, во время которого служебная прошивка возвращалась к начальной скорости, и казалось, что радиостанция не отвечает (функция тестовых версий)
- **RT-950 Pro с Ferrite**: «Опознать» и автоматическое опознавание распознают радиостанцию; раньше вкладку приходилось выбирать вручную и появлялось сообщение «устройство отвечает, но не даёт себя прочитать»
- **«Опознать» при уже открытой вкладке**: для RT-950 Pro с nicFW950 или Ferrite и для радиостанций с nicFW достаточно короткой проверки, без повторного чтения всей памяти
- **Окно прошивки RT-950 Pro**: блок о служебной прошивке «Backup & Restore» (когда она нужна, как ею пользоваться, кнопка для загрузки), ссылки на страницы, где можно скачать последнюю версию оригинальной прошивки, nicFW950, Ferrite и служебной прошивки, кнопка «Копировать журнал»; восстановление действует только для одной смены прошивки
- Галерея: 812 моделей 64 марок (762 с каналами, 676 с настройками).

### Примечания
- Восстановление полной копии и переходы с участием Ferrite остаются тестовыми функциями. Автор проверил их на настоящей RT-950 Pro с версией 4.60.0; исправления этой версии проверены на имитируемых радиостанциях, которые ведут себя как настоящая.
- Новые тексты окна прошивки — на итальянском и английском.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 1217 сравнений структуры и 504 чтений / записей, идентичных CHIRP.
