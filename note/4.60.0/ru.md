# IU0VYT Flash 4.60.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.60.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.60.0)

IU0VYT Flash V.4.60.0 для Microsoft Windows 10/11

### Что нового
- **Radtel RT-950 Pro с Ferrite 0.9.12**: исправлена ошибка «неизвестная версия радиостанции», которая появлялась при каждом подключении с карточки Ferrite (каналы, настройки, части файла .ffw)
- **RT-950 Pro, восстановление полной копии памяти**: больше не завершается ошибкой с первой попытки. Сервисная прошивка не подтверждает итоговое сохранение: теперь программа перечитывает и проверяет все записанные блоки и завершает операцию сама (функция тестовых версий)
- **RT-950 Pro, смена прошивки в тестовых версиях**: заводская прошивка, nicFW950 и Ferrite во всех направлениях, с пошаговой процедурой, маленькими кнопками «i» с кратким пояснением и полной копией памяти, проверенной программой перед каждым переходом с участием Ferrite. В стабильных версиях остаётся переход между заводской прошивкой и nicFW950
- Галерея: 812 моделей 64 марок (762 с каналами, 676 с настройками).

### Примечания
- Переходы с участием Ferrite и восстановление полной копии — тестовые функции: они видны только в тестовых версиях и проверены на имитируемых радиостанциях; испытания на настоящей радиостанции продолжаются.
- Новые тексты тестовых функций — на итальянском и английском языках.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 1217 сравнений структуры и 504 чтений / записей, идентичных CHIRP.
