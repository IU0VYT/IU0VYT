# IU0VYT Flash 4.102.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.102.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.102.0)

IU0VYT Flash V.4.102.0 для Microsoft Windows 10/11

### Что нового
- **Окно прошивки**: после завершения операции оно остаётся открытым, с кнопками «↩ Назад к управлению прошивкой» и «Закрыть»: в многошаговых процедурах (например, при переходе на Ferrite) больше не нужно открывать его заново после каждого шага. Кнопка «📡 Установить модуль SSB…» теперь видна и с исходной вкладки, когда выбрана замена прошивки на Ferrite или Hiram.
- **Kenwood TH-F6A, TH-F7E, TH-G71, TH-D7, TH-D7G, TM-D700: настройки радиостанции**: 31 параметр для TH-F6A и TH-F7E, 13 для TH-G71, 69 для TH-D7, 92 для TH-D7G и 115 для TM-D700; чтение и запись командами с ПК. При записи программа отправляет только изменённые параметры; если радиостанция не отвечает на команды настроек, каналы всё равно читаются.
- **Baojie BJ-UV55: настройки радиостанции**: 64 параметра.
- **Baofeng BF-T9 и Retevis H777D (PMR и FRS): настройки радиостанции**: 14 параметров для BF-T9 и 20 для H777D, получены из программ производителя. На H777D они записываются только после чтения радиостанции.
- Галерея: 895 моделей 64 марок (844 с каналами, 769 с настройками).

### Примечания
- Новые настройки ещё не проверены на настоящих радиостанциях: сначала только чтение, затем один безобидный параметр (например, звук клавиш).
- Независимая программа, не связанная с производителями радиостанций.
- Пройденные тесты: полный набор, включая побайтовые сравнения с CHIRP.
