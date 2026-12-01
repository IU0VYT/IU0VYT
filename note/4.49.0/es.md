# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 para Microsoft Windows 10/11

### Novedades
- **Radtel RT-950 Pro con el firmware nicFW950 (versiones 4, 5 y 6)**: la ficha usa ahora los datos de este firmware (posición de los canales, niveles de potencia, ancho automático, conexión) y tiene su propia tabla de ajustes. Antes los canales de estas versiones no se leían bien. La RT-880 con nicFW880 no cambia.
- **Radtel RT-950 Pro con el firmware Ferrite**: ficha nueva, experimental, para leer y escribir los canales (hasta 4000). Se elige a mano.
- **Radtel RT-950 Pro, copia completa de la memoria (4 MiB)**: botón nuevo en la ventana del firmware, para usar con el firmware «Backup & Restore» del autor de nicFW. Guarda un archivo .950spi. Solo lectura: la restauración aún no existe.
- **Firmware del autor de nicFW para la RT-950 Pro**: se reconocen y se describen nicFW950 6.00.19d, «Backup & Restore», «recovery» y los firmware de prueba.
- **Retevis, 4 modelos nuevos obtenidos de los programas del fabricante**: H777D en las versiones FRS y PMR (16 canales con nombres), RT22MAX (14 canales, 7 ajustes y la contraseña de programación entre los ajustes), RT7 (16 canales y 15 ajustes).
- **«Identificar» pulsado a mano con la ficha de la radio ya abierta**: ya no vuelve a leer toda la memoria: hace una comprobación breve y avisa de que la radio ya está identificada (visto y probado en la Bajeton BJ-9000). Botón nuevo «Olvidar las radios ya reconocidas».
- **Identificación automática**: cuando una radio ha respondido y el programa está buscando el modelo aparece el aviso «Radio detectada: buscando el modelo. Espera, por favor.».
- Galería: 710 modelos de 54 marcas (660 con canales, 606 con ajustes).

### Notas
- Las novedades para la RT-950 Pro (nicFW950, Ferrite, copia completa) no se han probado en una radio real: primero solo lectura. El firmware «Backup & Restore» debe usarse solo en la RT-950 Pro.
- Ninguno de los 4 modelos Retevis se ha probado en una radio real: primero solo lectura. La H777D y la RT22MAX se eligen a mano («Identificar» no las distingue).
- Programa independiente, no afiliado a los fabricantes de las radios.
- Batería completa de pruebas superada: parte general; 915 comparaciones de estructura y 380 lecturas / escrituras idénticas a CHIRP.
