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

---

Esta versión incluye también las novedades de las versiones 4.71.0 a 4.77.0, que no tuvieron una versión estable propia. Aquí están, de la más reciente.

## IU0VYT Flash 4.77.0

### Novedades
- **Radtel RT-950 Pro con BARA, elección del idioma**: corregido el error «404 Not Found» del botón «Elegir el idioma…» (la lista de idiomas se pedía a la página del autor con un nombre de archivo equivocado); el recuadro dice ahora que la elección descarga e instala por sí sola el firmware y los textos del idioma, y sigue disponible la vía manual con los dos archivos ya descargados
- **Radtel RT-950 Pro, copia completa de la memoria**: los procedimientos de cambio de firmware dicen ahora que la copia que hace falta es la hecha con el firmware original de Radtel: desde la ficha original se hace antes de cambiar de firmware, desde las fichas de los otros firmwares (nicFW950, Ferrite, Hiram, BARA) se indica esa, sin pedir una nueva
- **Bajeton BJ-8300, ventana del firmware**: dice ahora que el firmware se puede actualizar, sustituir por completo por el firmware no original TEMPRA y devolver al original, con los enlaces para descargar los dos firmwares
- **Icom ID-31A, ID-51, ID-51 Plus e ID-51 Plus2**: entre los ajustes, las listas de indicativos D-STAR (MYCALL, URCALL, repetidores), de solo lectura como en CHIRP

### Notas
- La elección del idioma de BARA se ha probado con la página real del autor (BARA 2.2.9, italiano: lista, descarga y comprobación de huellas) y con una radio simulada, todavía no en una radio real. Las listas D-STAR están comparadas con CHIRP.

## IU0VYT Flash 4.76.0

### Novedades
- **Radtel RT-950 Pro con BARA, elección del idioma**: en la ventana del firmware el nuevo recuadro «Idioma de BARA» muestra los idiomas publicados por el autor, descarga de su página el firmware del idioma elegido y su archivo de textos, los comprueba con las huellas SHA-256 del autor y, tras la actualización, hace que la radio escriba los textos del idioma; también se puede usar un archivo .ext.bin ya descargado
- **Firmware de la RT-950 Pro**: los enlaces «Dónde descargar los firmware» de todas las fichas (original, nicFW950, Ferrite, Hiram, BARA) incluyen ahora la página de BARA
- **Ajustes**: añadidos para Kenwood TH-D74, TH-D75 y TM-D750 y para Radioddity DB40-G

### Notas
- La elección del idioma de BARA está verificada con una radio simulada y con los archivos reales del autor (BARA 2.2.7, inglés e italiano), todavía no en una radio real. El programa no contiene ni redistribuye archivos de BARA: los descarga, si tú lo eliges, de la página del autor. Los ajustes nuevos están comparados con CHIRP.

## IU0VYT Flash 4.75.0

### Novedades
- **Radtel RT-950 Pro con el firmware BARA**: pestaña nueva «RT-950 Pro (firmware BARA)»: canales del 1 al 960, ajustes (incluidos los nombres de las zonas), reconocimiento automático con «Identificar» y firmware; BARA se actualiza con su archivo .btf y se intercambia con el firmware original, nicFW950, Ferrite y Hiram con las mismas reglas que las otras pestañas; desde la radio encendida con BARA el programa la lleva por sí solo al cargador
- **Archivo de repetidores**: el panel lateral de edición se cierra con el nuevo botón «✕ Cerrar el panel», siempre visible al final del panel, o con la tecla Esc; se vuelve a abrir con un clic en un repetidor de la lista

### Notas
- La pestaña BARA está verificada con una radio simulada y con los archivos reales del firmware (BARA 2.2.7), todavía no en una radio real: primero solo la lectura. Los textos de BARA en idiomas distintos del inglés se siguen cargando con el programa BARA App del autor.

## IU0VYT Flash 4.74.0

### Novedades
- **Bajeton BJ-8300, firmware**: corregida la actualización que en la 4.73.0 no arrancaba («la radio no se presentó en modo de actualización»): con la radio puesta a mano en modo de actualización (encendida manteniendo pulsadas las dos teclas PTT laterales) el programa ahora le envía la orden de inicio, como el programa del fabricante; vale para actualizar, instalar TEMPRA y volver al firmware original

### Notas
- La corrección está verificada en una radio simulada y con los dos archivos de firmware reales (original V0.12 y TEMPRA V4.6T), todavía no en la radio real.

## IU0VYT Flash 4.73.0

### Novedades
- **Bajeton BJ-8300 con TEMPRA, «Identificar»**: la radio con el firmware TEMPRA ahora se reconoce sola, a cada velocidad del cable (460800, 115200, 57600 baudios), y se abre su pestaña; con la pestaña del firmware original una radio con TEMPRA ya no se lee por error: el programa indica la pestaña correcta
- **Bajeton BJ-8300, firmware**: la radio solo entra en modo de actualización a mano (encendida manteniendo pulsadas las dos teclas PTT laterales): la ventana guía ahora solo este procedimiento, para actualizar, instalar TEMPRA y volver al firmware original
- **TEMPRA**: entre los ajustes también el indicativo, el destinatario y el último mensaje de APRS, el último mensaje Morse, el canal de C y el VFO de C
- **Quansheng UV-K1 / UV-K5 V3 con el firmware deltafw**: pestaña nueva: canales, ajustes básicos, reconocimiento automático y carga del archivo .bin de deltafw; se vuelve al original o a otro firmware como en las demás pestañas
- **Archivo de repetidores**: la columna «Localizador» sigue visible pero ya no se edita en la fila: el localizador se corrige en el panel lateral del repetidor

### Notas
- Las novedades están verificadas en radios simuladas (TEMPRA también con el módulo de su autor para CHIRP, deltafw con las fuentes del firmware), todavía no en radios reales: primero solo la lectura.

## IU0VYT Flash 4.72.0

### Novedades
- **Archivo de repetidores**: nueva columna «Localizador» en la tabla del archivo y en la ventana «Importar repetidores al archivo»; el localizador se corrige a mano con un doble clic, también antes de importar
- **Bajeton BJ-8300 con el firmware TEMPRA**: nueva pestaña para el firmware no original de tempraturbo (de la V3.8T a la V4.6T): canales, 16 bancos (columna «Bancos»: un canal puede estar en varios bancos), nombres de los bancos y ajustes; actualización de TEMPRA y vuelta al firmware original con los archivos .anc
- **Una pestaña para cada firmware no original**: Quansheng UV-K5 / UV-K6 / UV-5R Plus con F4HWN, con egzumer y con IJV V3, UV-K1 / UV-K5 V3 con F4HWN Fusion y con IJV V4, V5, V6, TIDRADIO TD-H8 con la modificación de nicsure: cada pestaña gestiona los canales, los ajustes y el firmware de su firmware
- **Kenwood TM-D710 y TM-D710G en «modo clon»**: ajustes de la radio (66 elementos)

### Notas
- La pestaña TEMPRA está verificada en una radio simulada y con el módulo de su autor para CHIRP (los mismos bytes por el cable), todavía no en una radio real: primero solo la lectura.

## IU0VYT Flash 4.71.0

### Novedades
- **Radtel RT-950 Pro con Ferrite y con Hiram, «Local zone»**: nueva columna «Localizador» en la tabla de canales: la posición del repetidor (localizador, o latitud y longitud) se lee y se escribe por cable, y es el dato del que la radio obtiene la zona de los repetidores cercanos; los repetidores enviados desde el Archivo de repetidores llevan consigo el localizador de la lista (por ejemplo la columna «QRA (L)oc» de la lista de IK2ANE)
- **Ajustes de Ferrite y Hiram**: nueva entrada «Posición fija» (localizador o coordenadas), que la radio usa cuando falta el GPS; la entrada de la «Local zone» (Apagada, 10, 20, 30, 50, 80 km) ahora lleva este nombre
- **OpenGD77**: la misma columna «Localizador» para la posición del repetidor que el firmware guarda en cada canal

### Notas
- La posición de los canales está verificada en radios simuladas y todavía no se ha probado en una radio real: primero solo la lectura.
