# IU0VYT Flash 4.99.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.99.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0)

IU0VYT Flash V.4.99.0 para Microsoft Windows 10/11

### Novedades
- **Retevis RT27 (PMR446)**: ficha nueva, obtenida del programa del fabricante: 16 canales con potencia, ancho de banda, tonos y exploración. Los tres últimos bytes de cada canal dependen de la calibración de fábrica de la radio y se calculan como lo hace el programa del fabricante: por eso un archivo solo se escribe en la radio de la que se leyó. Los demás ajustes y la calibración no se tocan.
- **Contraseñas entre los ajustes, como en CHIRP**: Kenwood TM-D710 y TM-D710G en modo clon: contraseña de encendido y su interruptor, que se apaga solo cuando la contraseña está vacía. Baofeng K6 / K63 y Radtel RT-880G: contraseña de encendido (el interruptor ya existía).
- Galería: 892 modelos de 64 marcas (843 con canales, 757 con ajustes).

### Notas
- La ficha de la RT27 y las opciones nuevas aún no se han probado en radios reales: primero solo la lectura.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: suite completa, con las comparaciones byte a byte con CHIRP.
