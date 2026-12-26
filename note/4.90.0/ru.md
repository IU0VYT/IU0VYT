# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 для Microsoft Windows 10/11

### Что нового
- **Retevis, 11 новых раций**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, европейские версии RT86S (PMR446) и RT86A и автомобильная R1: каналы и настройки, протокол и память получены из программ производителя.
- **Radtel и Baofeng, 7 новых раций**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Каналы и настройки, включая пароль программирования, где он есть.
- **Retevis RB68 и RB668**: теперь доступны и настройки (шумоподавитель, TOT, сканирование, голосовые подсказки, VOX, четыре функции боковых кнопок), и пароль программирования.
- **Исправления для семейства Retevis RT21**: в RB626, RB89, RT86, RT86S, RT86A, RB28B и RB628B удаление или перемещение канала меняло некоторые настройки рации (шумоподавитель, TOT, голосовые подсказки): больше этого не происходит. RT86A: сканирование и мощность каналов читались и записывались не в том месте (в CHIRP та же ошибка), теперь есть три уровня мощности. RT86S: уровень и задержка VOX на правильном месте.
- Галерея: 873 моделей 64 марок (824 с каналами, 737 с настройками).

### Примечания
- Новые рации проверены на имитаторах и сверены с программами производителей, но не на настоящих рациях. В первый раз выполните только чтение.
- Если вы программировали RT86A предыдущей версией этой программы, перед изменением считайте её кабелем ещё раз: сканирование и мощность будут показаны иначе.
- Независимая программа, не связанная с производителями радиостанций.
- Пройденные тесты: полный набор, включая побайтовые сравнения с CHIRP.
