# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0 для Microsoft Windows 10/11

### Что нового
- **Quansheng UV-K5 / UV-K6 V3 с прошивкой Dondji**: новая вкладка с драйвером CHIRP: 1024 канала, названия также китайскими иероглифами; записываются только каналы, настройки и калибровка — никогда
- **Kenwood TM-D710 и TM-D710G в «режиме клонирования»**: две новые вкладки «полная копия» с драйвером CHIRP, рядом с теми, что читают по одному каналу: вся память читается и записывается за один раз; 1000 каналов, субтоны, DCS, отдельная частота передачи; настройки, прочитанные из радиостанции, записываются обратно без изменений
- **Вкладка Home**: в рамке марок две маленькие радиостанции с главной страницы сайта заменили двух захватчиков
- **Безопасность**: «eval» убран из стенда проверки переводов (предупреждение CodeQL № 64)
- Галерея: 820 моделей 64 марок (770 с каналами, 684 с настройками).

### Примечания
- Три новые вкладки проверены на имитируемых радиостанциях и сверены с CHIRP байт в байт; ни одна не проверялась на настоящей радиостанции: сначала только чтение.
- Независимая программа, не связанная с производителями радиостанций.
- Пройденные тесты: полный набор, включая побайтовые сравнения с CHIRP.
