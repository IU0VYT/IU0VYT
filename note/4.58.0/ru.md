# IU0VYT Flash 4.58.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.58.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.58.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.58.0)

IU0VYT Flash V.4.58.0 для Microsoft Windows 10/11

### Что нового
- **Альтернативные списки в архиве ретрансляторов**: в окне «Импорт ретрансляторов в архив» можно сохранить до 5 адресов, отличных от адреса IK2ANE, каждый с необязательной меткой (30 символов) и нумерованной позицией; адрес сохраняется, только если он работает, а занятая позиция перезаписывается только после подтверждения. Сохранённые адреса появляются в раскрывающемся списке и в окне новой кнопки «Альтернативные списки»
- **Radtel RT-950 Pro: своя прошивка у каждой карточки**: у каждой из трёх карточек (оригинальная прошивка, nicFW950, Ferrite) есть своё «Обновить прошивку»: прошивку карточки можно обновить или заменить одной из двух других, а программа проверяет, что выбран нужный файл
- **Пять носимых и одна автомобильная радиостанция с драйверами CHIRP**: Boristone BR-3, Weierwei VEV-V8 Plus и VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) и автомобильная BridgeCom BCM-220; настройки для BR-3, KG-UV96G и BCM-220
- **Согласование с CHIRP от декабря 2026 года**: Kenwood TM-D750 (диапазон канала записывается так, как ожидает радиостанция), Wouxun KG-WV50 (положение каналов) и семейство KG-UV8D (удалённые каналы как в заводских радиостанциях)
- Галерея: 812 моделей 64 марок (762 с каналами, 676 с настройками).

### Примечания
- Ни одна из новых радиостанций не проверялась на реальном оборудовании: сначала только чтение.
- Yaesu FT-70D: ещё не согласована с декабрьскими изменениями драйвера CHIRP; работает как в версии 4.57.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 1215 сравнений структуры и 504 чтений / записей, идентичных CHIRP.
