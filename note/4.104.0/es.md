# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 para Microsoft Windows 10/11

### Novedades
- **Retevis RT80: radio nueva, solo lectura**: se leen frecuencias, tonos y nombres de los canales, para guardarlos o copiarlos a otra radio; la escritura sigue desactivada. Protocolo obtenido del programa del fabricante.
- **Canales DMR: código de color, slot y contacto para todas las familias**: las tres columnas llegan también a Baofeng RD-5R, DM-1801, DR-1801UV y DM-32UV, OpenGD77 y OpenUV380, la familia AnyTone y BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 y P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. Un contacto que falta en la radio se añade.
- **Nueva columna «Grupos RX»**: los grupos que escucha un canal DMR, escritos como números separados por comas, para las radios TYT y sus gemelas (MD-UV380, MD-380 y las demás), Baofeng RD-5R y DM-1801, Retevis HD1 y HD2; las listas y los contactos que faltan se añaden. El menú «Ordenar» ordena también por grupos.
- **Retevis RT73 y Radioddity DB25-D**: contacto de los canales DMR y sumas de comprobación en lectura y en escritura, verificados con memorias de radios reales.
- **Retevis HD1 y HD2**: entre los ajustes también los demás ID DMR; en la HD1 la escritura espera 10 segundos tras el reinicio de la radio.
- **Exportación a tabla y DR-1801UV**: los archivos Excel y CSV incluyen también las columnas DMR; en la DR-1801UV un canal DMR nuevo nace con el slot 1.
- Galería: 902 modelos de 64 marcas (851 con canales, 771 con ajustes).

### Notas
- Las columnas nuevas y la RT80 aún no se han probado en radios reales: primero solo lectura; tras la primera escritura comprueba en la radio canales, contactos y listas.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: suite completa, con las comparaciones byte a byte con CHIRP.
