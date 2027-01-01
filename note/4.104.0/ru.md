# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 для Microsoft Windows 10/11

### Что нового
- **Retevis RT80: новая радиостанция, только чтение**: читаются частоты, тоны и имена каналов — их можно сохранить или скопировать в другую радиостанцию; запись отключена. Протокол получен из программы производителя.
- **Каналы DMR: цветовой код, слот и контакт для всех семейств**: три столбца теперь есть и для Baofeng RD-5R, DM-1801, DR-1801UV и DM-32UV, OpenGD77 и OpenUV380, семейства AnyTone и BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 и P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. Контакт, которого нет в радиостанции, добавляется.
- **Новый столбец «Группы RX»**: группы, которые слушает канал DMR, в виде номеров через запятую, для радиостанций TYT и их близнецов (MD-UV380, MD-380 и других), Baofeng RD-5R и DM-1801, Retevis HD1 и HD2; недостающие списки и контакты добавляются. Меню «Сортировка» сортирует и по группам.
- **Retevis RT73 и Radioddity DB25-D**: контакт каналов DMR и контрольные суммы при чтении и записи, проверено на памяти настоящих радиостанций.
- **Retevis HD1 и HD2**: среди настроек теперь и остальные DMR ID; на HD1 запись ждёт 10 секунд после перезапуска радиостанции.
- **Экспорт в таблицу и DR-1801UV**: в файлах Excel и CSV теперь есть и столбцы DMR; на DR-1801UV новый канал DMR создаётся со слотом 1.
- Галерея: 902 моделей 64 марок (851 с каналами, 771 с настройками).

### Примечания
- Новые столбцы и RT80 ещё не проверены на настоящих радиостанциях: сначала только чтение; после первой записи проверьте на радиостанции каналы, контакты и списки.
- Независимая программа, не связанная с производителями радиостанций.
- Пройденные тесты: полный набор, включая побайтовые сравнения с CHIRP.
