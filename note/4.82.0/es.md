# IU0VYT Flash 4.82.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.82.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.82.0)

IU0VYT Flash V.4.82.0 para Microsoft Windows 10/11

### Novedades
- **Familia TYT MD-380**: fichas nuevas para TYT MD-380 (también Retevis RT3 y RT8), TYT MD-390, Zastone D900, Zastone DP880 y Radtel RT-27D: radios DMR de una banda conectadas por USB en modo DFU. Se modifican los canales (frecuencias, nombres, modo analógico / DMR, potencia, ancho de banda, tonos); contactos, grupos y ajustes siguen siendo los de la radio. Memoria y conexión comparadas byte a byte con el programa libre dmrconfig
- **Retevis RT45P**: ficha nueva para el portátil sin licencia (PMR446 o FRS), con el protocolo obtenido del programa del fabricante: canales con tonos, potencia y ancho de banda; los ajustes siguen siendo los de la radio. Una contraseña de programación, si la hay, se escribe en la ventana del cable
- **Radtel RT-950 Pro con el firmware BARA**: probado en una RT-950 Pro real en diciembre de 2026: la ficha ya no lleva el aviso «no probado en una radio real»
- **Home**: en los idiomas distintos del italiano la lista de marcas ya no tiene espacios delante de las comas («Baofeng , Bajeton»: defecto presente desde la 4.80)
- **Sitio web**: los datos para los buscadores y la imagen de vista previa muestran la versión actual
- Galería: 846 modelos de 64 marcas (796 con canales, 705 con ajustes).

### Notas
- Las radios nuevas están probadas con radios simuladas (la familia MD-380 también comparándola con dmrconfig, la RT45P también con los archivos de fábrica del fabricante), todavía no en radios reales: la primera vez, haga solo la lectura.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: suite completa, con las comparaciones byte a byte con CHIRP.
