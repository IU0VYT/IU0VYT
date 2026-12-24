# IU0VYT Flash 4.82.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Страница выпуска на GitHub (на английском), со ссылкой для загрузки: [V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0 для Microsoft Windows 10/11

### Что нового
- **Семейство TYT MD-380**: новые карточки для TYT MD-380 (также Retevis RT3 и RT8), TYT MD-390, Zastone D900, Zastone DP880 и Radtel RT-27D: однодиапазонные DMR-радиостанции, подключаемые по USB в режиме DFU. Изменяются каналы (частоты, имена, режим аналоговый / DMR, мощность, полоса, тоны); контакты, группы и настройки остаются такими, как в радиостанции. Память и обмен сверены байт в байт со свободной программой dmrconfig
- **Retevis RT45P**: новая карточка для безлицензионной портативной радиостанции (PMR446 или FRS), протокол получен из программы производителя: каналы с тонами, мощностью и полосой; настройки остаются такими, как в радиостанции. Пароль программирования, если он задан, вводится в окне кабеля
- **Radtel RT-950 Pro с прошивкой BARA**: проверена на настоящей RT-950 Pro в декабре 2026 года: в карточке больше нет предупреждения «не проверено на настоящей радиостанции»
- **Home**: в языках, отличных от итальянского, в списке марок больше нет пробелов перед запятыми («Baofeng , Bajeton»: дефект с версии 4.80)
- **Сайт**: данные для поисковых систем и изображение предпросмотра показывают текущую версию
- Галерея: 846 моделей 64 марок (796 с каналами, 705 с настройками).

### Примечания
- Новые радиостанции проверены на имитаторах (семейство MD-380 также сравнением с dmrconfig, RT45P также на заводских файлах производителя), на настоящих радиостанциях пока нет: в первый раз выполняйте только чтение.
- Независимая программа, не связанная с производителями радиостанций.
- Пройденные тесты: полный набор, включая побайтовые сравнения с CHIRP.
