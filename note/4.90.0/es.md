# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 para Microsoft Windows 10/11

### Novedades
- **Retevis, 11 radios nuevas**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, las versiones europeas de la RT86S (PMR446) y la RT86A, y la móvil R1: canales y ajustes, con protocolo y memoria obtenidos de los programas del fabricante.
- **Radtel y Baofeng, 7 radios nuevas**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Canales y ajustes, incluida la contraseña de programación cuando existe.
- **Retevis RB68 y RB668**: ahora también están los ajustes (squelch, TOT, escaneo, guía de voz, VOX, cuatro funciones de las teclas laterales) y la contraseña de programación.
- **Correcciones para la familia Retevis RT21**: en RB626, RB89, RT86, RT86S, RT86A, RB28B y RB628B, borrar o mover un canal cambiaba algunos ajustes de la radio (squelch, TOT, guía de voz): ya no ocurre. RT86A: el escaneo y la potencia de los canales se leían y escribían en el lugar equivocado (CHIRP tiene el mismo error) y ahora hay tres potencias. RT86S: nivel y retardo del VOX en el lugar correcto.
- Galería: 873 modelos de 64 marcas (824 con canales, 737 con ajustes).

### Notas
- Las radios nuevas se han probado con radios simuladas y se han comparado con los programas de los fabricantes: todavía no en radios reales. La primera vez, solo leer.
- Si programaste una RT86A con una versión anterior de este programa, vuelve a leerla con el cable antes de modificarla: el escaneo y la potencia se verán de otra manera.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Pruebas superadas: suite completa, con las comparaciones byte a byte con CHIRP.
