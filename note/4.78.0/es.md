# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 para Microsoft Windows 10/11

### Novedades
- **Radtel RT-950 Pro con BARA, textos del idioma después del firmware**: corregido el error «el firmware BARA de la radio no usa el archivo de idioma» que aparecía cuando los textos empezaban solos justo después de cargar el firmware (por ejemplo al pasar de Ferrite a BARA): cualquier línea de error de la radio recién reiniciada se tomaba por un firmware demasiado antiguo; ahora el programa espera, reintenta y escribe en el registro lo que respondió la radio
- **Radtel RT-950 Pro, origen de la copia completa**: el programa recuerda con qué firmware en la radio se hizo cada copia completa (la pestaña desde la que se hizo; para una copia indicada a mano lo pregunta) y avisa, antes de usarla o restaurarla, si no es la que se hizo con el firmware original de Radtel
- **Kenwood TM-G707 y TM-V7**: pestañas nuevas para las dos emisoras móviles (canales leídos y escritos uno a uno con la radio encendida; la TM-V7 tiene una pestaña por banda), con el desplazamiento del repetidor escrito en la radio
- Galería: 831 modelos de 64 marcas (781 con canales, 701 con ajustes).

### Notas
- La corrección de los textos de BARA y las dos Kenwood están probadas con radios simuladas, todavía no con radios reales.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: parte general y pruebas del firmware; comparaciones con CHIRP no repetidas (controladores sin cambios).
