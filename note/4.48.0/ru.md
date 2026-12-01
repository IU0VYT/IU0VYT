# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 для Microsoft Windows 10/11

### Что нового
- **Запись после резервной копии**: с опцией «сначала прочитать радиостанцию и сохранить резервную копию» запись могла сразу завершиться сообщением «радиостанция не отвечает». Некоторые радиостанции перезапускаются после каждого соединения, даже после одного чтения (замечено на Baofeng UV-5R III и UV-5R5, сообщили два пользователя). Теперь программа ждёт и повторяет попытку, пока радиостанция не будет готова (до 45 секунд). Исправление действует для всех радиостанций.
- **Языки интерфейса**: убран итальянский текст, остававшийся в других 12 языках в сообщениях об ошибках, в заголовках окон чтения и записи и в строке хода выполнения («Чтение… 90%»).
- **Retevis, 8 новых моделей, полученных из программ производителя**: RT17, RT617, RT67, RT667, RB635 и RT618 (каналы и настройки); B3S и B63S (каналы и 9 настроек).
- **Пароль программирования**: больше не мешает чтению и записи на Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, Bajeton DM-5000 и в семействе Baofeng BF-T17 / BF-T18 / GT-18; пароль остаётся как есть.
- **Baofeng UV-5R5**: теперь есть в списке моделей, на вкладке UV-5R.
- Галерея: 705 моделей 54 марок (655 с каналами, 604 с настройками).

### Примечания
- Исправление записи после резервной копии проверено на имитаторах радиостанций, на настоящей радиостанции пока нет.
- Ни одна из 8 моделей Retevis не проверена на настоящей радиостанции: сначала только чтение. B3S и B63S отвечают как Baofeng UV-5R: вкладку нужно выбрать вручную.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 915 сравнений структуры и 380 чтений / записей, идентичных CHIRP.
