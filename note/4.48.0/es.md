# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 para Microsoft Windows 10/11

### Novedades
- **Escritura tras la copia de seguridad**: con «primero leer la radio y guardar una copia de seguridad» la escritura podía terminar enseguida con «la radio no responde». Algunas radios se reinician después de cada conexión, incluso tras una simple lectura (visto en las Baofeng UV-5R III y UV-5R5, comunicado por dos usuarios). Ahora el programa espera y vuelve a intentarlo hasta que la radio está lista (hasta 45 segundos). La corrección vale para todas las radios.
- **Idiomas de la interfaz**: eliminado el italiano que quedaba en los otros 12 idiomas en los mensajes de error, en los títulos de las ventanas de lectura y escritura y en la línea de progreso («Leyendo… 90%»).
- **Retevis, 8 modelos nuevos obtenidos de los programas del fabricante**: RT17, RT617, RT67, RT667, RB635 y RT618 (canales y ajustes); B3S y B63S (canales y 9 ajustes).
- **Contraseña de programación**: ya no impide la lectura ni la escritura en las Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, la Bajeton DM-5000 y la familia Baofeng BF-T17 / BF-T18 / GT-18; la contraseña se queda como está.
- **Baofeng UV-5R5**: ahora está en la lista de modelos, en la ficha UV-5R.
- Galería: 705 modelos de 54 marcas (655 con canales, 604 con ajustes).

### Notas
- La corrección de la escritura tras la copia de seguridad se ha probado con radios simuladas, todavía no en una radio real.
- Ninguno de los 8 modelos Retevis se ha probado en una radio real: primero solo lectura. Las B3S y B63S responden como una Baofeng UV-5R: la ficha hay que elegirla a mano.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Batería completa de pruebas superada: parte general; 915 comparaciones de estructura y 380 lecturas / escrituras idénticas a CHIRP.
