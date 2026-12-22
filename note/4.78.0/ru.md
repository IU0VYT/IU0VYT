# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 для Microsoft Windows 10/11

### Что нового
- **Radtel RT-950 Pro с BARA, тексты языка после прошивки**: исправлена ошибка «прошивка BARA в радиостанции не использует файл языка», появлявшаяся, когда запись текстов начиналась сама сразу после загрузки прошивки (например, при переходе с Ferrite на BARA): любая строка ошибки от только что перезапустившейся радиостанции принималась за слишком старую прошивку; теперь программа ждёт, повторяет попытку и записывает в журнал, что ответила радиостанция
- **Radtel RT-950 Pro, происхождение полной копии**: программа запоминает, с какой прошивкой в радиостанции сделана каждая полная копия (вкладка, из которой она сделана; для копии, указанной вручную, спрашивает) и предупреждает перед использованием или восстановлением, если это не копия, сделанная с оригинальной прошивкой Radtel
- **Kenwood TM-G707 и TM-V7**: новые вкладки для двух автомобильных радиостанций (каналы читаются и записываются по одному при включённой радиостанции; у TM-V7 отдельная вкладка на каждый диапазон), сдвиг репитера записывается в радиостанцию
- Галерея: 831 моделей 64 марок (781 с каналами, 701 с настройками).

### Примечания
- Исправление для текстов BARA и две радиостанции Kenwood проверены на имитированных радиостанциях, на настоящих пока нет.
- Независимая программа, не связанная с производителями радиостанций.
- Тесты пройдены: общая часть и тесты прошивки; сравнения с CHIRP не повторялись (драйверы не менялись).
