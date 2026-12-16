# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0 для Microsoft Windows 10/11

### Что нового
- **RT-950 Pro, все прошивки теперь и в стабильной версии**: полная копия памяти и её восстановление, переходы между оригинальной прошивкой, nicFW950 и Ferrite и запись частей файла .ffw больше не тестовые функции: автор проверил их на настоящей RT-950 Pro 15.12.2026, и все удались с первой попытки
- **Окно прошивки RT-950 Pro**: пояснение рядом с кнопкой частей Ferrite (она активна после выбора файла .ffw), предупреждение о сервисной прошивке «Backup & Restore» (не загружать без необходимости и как исправить положение), обновлённые предупреждения о файле .ffw
- **Прошивки, производные от Ferrite (например, Hiram)**: рация распознаётся как «неофициальная сборка», обслуживаются только каналы; настройки не читаются и не записываются, потому что могут находиться в других позициях. Файл .ffw, не подписанный автором Ferrite, не загружается
- **Резервные копии**: новая кнопка «Экспортировать резервную копию…» в окне кабеля: сохраняет дубликат копии в любом месте, с перечитыванием и сравнением; оригинал остаётся в своей папке
- **Переводы и лицензии**: все тексты окна прошивки RT-950 Pro теперь переведены на 12 языков; AUTHORS_AND_LICENSES точно указывает, что взято из проектов nicFW950, Ferrite, Hiram и K5TOOL (только технические факты, никакого кода) и что Ferrite распространяется по лицензии PolyForm Noncommercial. Quansheng: рация с загрузчиком серии 5 распознаётся, и программа останавливается с понятным сообщением
- Галерея: 812 моделей 64 марок (762 с каналами, 676 с настройками).

### Примечания
- Функции RT-950 Pro автор проверил на настоящей рации (оригинальная прошивка V0.30, nicFW950, Ferrite 0.9.12) с версией 4.61.0. Новое в этой версии (прошивки, производные от Ferrite, экспорт копий, загрузчик серии 5) проверено на имитируемых рациях: Hiram на настоящей рации не проверялся.
- В пакет не входит ни одна прошивка: файлы скачиваются со страниц их авторов и остаются под их лицензиями.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 1217 сравнений структуры и 504 чтений / записей, идентичных CHIRP.
