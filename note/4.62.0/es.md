# IU0VYT Flash 4.62.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.62.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.62.0)

IU0VYT Flash V.4.62.0 para Microsoft Windows 10/11

### Novedades
- **RT-950 Pro, todos los firmware también en la versión estable**: la copia completa de la memoria y su restauración, los pasos entre el firmware original, nicFW950 y Ferrite y la escritura de las partes del archivo .ffw ya no son funciones de prueba: el autor las probó en una RT-950 Pro real el 15/12/2026 y todas salieron bien al primer intento
- **Ventana del firmware de la RT-950 Pro**: explicación junto al botón de las partes de Ferrite (se activa tras elegir el archivo .ffw), aviso sobre el firmware de servicio «Backup & Restore» (no cargarlo si no hace falta, y cómo remediarlo), avisos del archivo .ffw actualizados
- **Firmware derivados de Ferrite (por ejemplo Hiram)**: la radio se reconoce como «compilación no oficial» y solo se gestionan los canales; los ajustes no se leen ni se escriben, porque pueden estar en posiciones distintas. Un archivo .ffw no firmado por el autor de Ferrite no se carga
- **Copias de seguridad**: nuevo botón «Exportar una copia de seguridad…» en la ventana del cable: guarda donde quieras un duplicado de una copia, releído y comparado; el original se queda en su carpeta
- **Traducciones y licencias**: todos los textos de la ventana del firmware de la RT-950 Pro están ahora traducidos a los 12 idiomas; AUTORES_Y_LICENCIAS indica con precisión qué procede de los proyectos nicFW950, Ferrite, Hiram y K5TOOL (solo hechos técnicos, ningún código) y que Ferrite tiene licencia PolyForm Noncommercial. Quansheng: una radio con un cargador de la serie 5 se reconoce y el programa se detiene con un mensaje claro
- Galería: 812 modelos de 64 marcas (762 con canales, 676 con ajustes).

### Notas
- Las funciones de la RT-950 Pro las probó el autor en una radio real (firmware original V0.30, nicFW950, Ferrite 0.9.12) con la 4.61.0. Las novedades de esta versión (firmware derivados de Ferrite, exportación de las copias, cargador de la serie 5) están verificadas con radios simuladas: Hiram no se ha probado en una radio real.
- El paquete no incluye ningún firmware: los archivos se descargan de las páginas de sus autores y siguen bajo sus licencias.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Batería completa de pruebas superada: parte general; 1217 comparaciones de estructura y 504 lecturas / escrituras idénticas a CHIRP.
