# IU0VYT Flash 4.71.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.71.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0)

IU0VYT Flash V.4.71.0 para Microsoft Windows 10/11

### Novedades
- **Radtel RT-950 Pro con Ferrite y con Hiram, «Local zone»**: nueva columna «Localizador» en la tabla de canales: la posición del repetidor (localizador, o latitud y longitud) se lee y se escribe por cable, y es el dato del que la radio obtiene la zona de los repetidores cercanos; los repetidores enviados desde el Archivo de repetidores llevan consigo el localizador de la lista (por ejemplo la columna «QRA (L)oc» de la lista de IK2ANE)
- **Ajustes de Ferrite y Hiram**: nueva entrada «Posición fija» (localizador o coordenadas), que la radio usa cuando falta el GPS; la entrada de la «Local zone» (Apagada, 10, 20, 30, 50, 80 km) ahora lleva este nombre
- **OpenGD77**: la misma columna «Localizador» para la posición del repetidor que el firmware guarda en cada canal
- Galería: 820 modelos de 64 marcas (770 con canales, 684 con ajustes).

### Notas
- La posición de los canales está verificada en radios simuladas y todavía no se ha probado en una radio real: primero solo la lectura.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: suite completa, con las comparaciones byte a byte con CHIRP.
