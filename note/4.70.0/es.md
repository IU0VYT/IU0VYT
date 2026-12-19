# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub><b>Español</b></sub></td>
<td align="center"><a href="pt.md"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub>Português</sub></a></td>
<td align="center"><a href="ru.md"><img src="../../docs/img/flags/ru.svg" width="36" height="24" alt=""><br><sub>Русский</sub></a></td>
<td align="center"><a href="zh.md"><img src="../../docs/img/flags/zh.svg" width="36" height="24" alt=""><br><sub>中文</sub></a></td>
<td align="center"><a href="ja.md"><img src="../../docs/img/flags/ja.svg" width="36" height="24" alt=""><br><sub>日本語</sub></a></td>
<td align="center"><a href="ko.md"><img src="../../docs/img/flags/ko.svg" width="36" height="24" alt=""><br><sub>한국어</sub></a></td>
<td align="center"><a href="ar.md"><img src="../../docs/img/flags/ar.svg" width="36" height="24" alt=""><br><sub>العربية</sub></a></td>
<td align="center"><a href="ms.md"><img src="../../docs/img/flags/ms.svg" width="36" height="24" alt=""><br><sub>Bahasa Melayu</sub></a></td>
<td align="center"><a href="hi.md"><img src="../../docs/img/flags/hi.svg" width="36" height="24" alt=""><br><sub>हिन्दी</sub></a></td>
</tr>
</table>
</div>

Página de la versión en GitHub (en inglés), con la descarga: [V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0 para Microsoft Windows 10/11

### Novedades
- **Quansheng UV-K5 / UV-K6 V3 con el firmware Dondji**: ficha nueva con el controlador de CHIRP: 1024 canales, nombres también en caracteres chinos; solo se escriben los canales, nunca los ajustes ni la calibración
- **Kenwood TM-D710 y TM-D710G en «modo clon»**: dos fichas nuevas «copia completa» con el controlador de CHIRP, junto a las que leen un canal cada vez: toda la memoria se lee y se escribe de una vez; 1000 canales, subtonos, DCS, frecuencia de transmisión separada; los ajustes leídos de la radio se vuelven a escribir tal cual
- **Pestaña Inicio**: en el recuadro de las marcas, las dos radios pequeñas de la página de inicio del sitio sustituyen a los dos invasores
- **Seguridad**: eliminado «eval» del banco de pruebas de las traducciones (aviso n.º 64 de CodeQL)
- Galería: 820 modelos de 64 marcas (770 con canales, 684 con ajustes).

### Notas
- Las tres fichas nuevas están verificadas con radios simuladas y comparadas byte a byte con CHIRP; ninguna se ha probado en una radio real: primero solo la lectura.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: suite completa, con las comparaciones byte a byte con CHIRP.
