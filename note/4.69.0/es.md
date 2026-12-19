# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 para Microsoft Windows 10/11

### Novedades
- **Seguridad: alertas de CodeQL corregidas (5/6)**: la restauración de la copia completa de la memoria de la RT-950 Pro lee solo el archivo elegido por el usuario, nunca una ruta enviada con la solicitud; en la versión de pruebas (Linux) las direcciones de los servidores simulados solo se aceptan si apuntan a este ordenador; el banco de pruebas de las traducciones ya no toma la carpeta y el idioma de la línea de comandos
- Galería: 820 modelos de 64 marcas (770 con canales, 684 con ajustes).

### Notas
- Nada cambia en el uso: la copia completa se restaura como antes.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: parte general de la batería de pruebas; los controladores de las radios no han cambiado respecto a la 4.68.0 (comparaciones con CHIRP no repetidas).

---

Esta versión incluye también las novedades de la versión 4.68.0, que no tuvo una versión estable propia. Aquí están.

## IU0VYT Flash 4.68.0

### Novedades
- **Cuatro radios nuevas con los controladores de CHIRP**: radio móvil para la banda de 4 m AnyTone AT-5189 (250 canales), Wouxun KG-989G (GMRS, 400 canales), Retevis RB48 Plus (GMRS, 30 canales de frecuencia fija) y WLN KD-C1T (PMR446, 16 canales), con canales y ajustes
- **Alineación con el CHIRP de diciembre de 2026**: Yaesu VX-6 (frecuencias en el paso de 12,5 kHz), FTM-300DR y FTM-150 (canales de 8,33 kHz de la banda aérea, desplazamientos de más de 12,75 MHz, nombres con caracteres japoneses; la FTM-150 vale también para la versión R, con nombres de 8 caracteres y recepción hasta 550 MHz), Kenwood TH-D74, TH-D75 y TM-D750 (en la TM-D750 la FM estrecha y el modo DR tienen ahora los valores correctos)
- **Ferrite y Hiram: módulo SSB después de un cambio de firmware**: el procedimiento guiado hacia Ferrite y hacia Hiram recuerda, como último paso, instalar el módulo SSB: cada vuelta al firmware original lo quita de la radio (visto en la RT-950 Pro)
- **Hiram probado en una radio real**: se ha quitado de su ficha el aviso «no probado»: canales, zonas, módulo SSB y cambios de firmware han sido probados por el autor en una RT-950 Pro

### Notas
- Las cuatro radios nuevas están verificadas con radios simuladas y comparadas byte a byte con CHIRP; ninguna se ha probado en una radio real: primero solo lectura.
- Kenwood TM-D750: un canal en FM estrecha o en modo DR escrito con una versión anterior debe revisarse y escribirse de nuevo.
