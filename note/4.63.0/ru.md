# IU0VYT Flash 4.63.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.63.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.63.0)

IU0VYT Flash V.4.63.0 для Microsoft Windows 10/11

### Что нового
- **RT-950 Pro, новый вариант «Загрузить заново»**: в окне прошивки, рядом с «Обновить» и «Заменить», «Загрузить заново» возвращает прошивку вкладки (оригинальную, nicFW950 или Ferrite), даже той же версии: так можно выйти из сервисной прошивки «Backup & Restore», загруженной по ошибке, или исправить неудачную загрузку
- **Более простые окна прошивки**: пояснения и подписи сокращены, технические примечания и повторяющиеся фразы убраны, блоки сервисной прошивки и ссылок сворачиваются
- **Hiram и прошивки на основе Ferrite**: кроме каналов, доступны настройки, общие с Ferrite; файл .ffw без подписи (hiram-tx.ffw) загружается с вкладки Ferrite, с предупреждением и теми же проверками хешей и областей памяти
- **Quansheng UV-K5 с загрузчиком серии 5**: обновление прошивки с шифрованной передачей по протоколу, опубликованному в свободной программе K5TOOL (GNU GPL v3)
- **Конфиденциальность**: примечание на вкладке «Info» и файл PRIVACY.md: программа не собирает данные; проверку обновлений при запуске можно отключить; из комментариев кода убраны имена сообщивших об ошибках
- Галерея: 812 моделей 64 марок (762 с каналами, 676 с настройками).

### Примечания
- Новшества проверены на имитаторах раций. Настоящий файл Hiram проверен программой, но Hiram и загрузчик серии 5 не испытаны на реальной рации: сначала только чтение.
- В пакет не входит ни одна прошивка: файлы скачиваются со страниц их авторов и остаются под их лицензиями.
- Независимая программа, не связанная с производителями радиостанций.
- Полный набор тестов пройден: общая часть; 1217 сравнений структуры и 504 чтений / записей, идентичных CHIRP.
