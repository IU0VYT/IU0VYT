# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página de la versión en GitHub (en inglés), con la descarga: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 para Microsoft Windows 10/11

### Novedades
- **Ferrite y Hiram: módulo SSB desde los archivos reales de Radtel**: corregido «Instalar el módulo SSB…», que con todos los archivos .BTF originales (V0.27, V0.29, V0.30) respondía «en este archivo no está el módulo SSB»: los archivos de Radtel terminan con un bloque corto y el programa los descartaba antes de buscar. Ahora el módulo se encuentra; un archivo que no es de la RT-950 Pro tiene su propio mensaje. La misma corrección en la vuelta al firmware original desde Ferrite y desde Hiram
- Galería: 816 modelos de 64 marcas (766 con canales, 680 con ajustes).

### Notas
- Probado con éxito en una RT-950 Pro real: con Hiram, la instalación del módulo SSB, las zonas y la vuelta al firmware original V0.30; con Ferrite, la instalación del módulo SSB.
- Programa independiente, no afiliado a los fabricantes de las radios.
- Batería completa de pruebas superada: parte general; 1225 comparaciones de estructura y 507 lecturas / escrituras idénticas a CHIRP.

---

Esta versión incluye también las novedades de las versiones 4.47.0 a 4.66.0, que no tuvieron una versión estable propia. Aquí están, de la más reciente.

## IU0VYT Flash 4.66.0

### Novedades
- **Ferrite y Hiram: las zonas**: columna «Zona» en la tabla de canales, ventana «Nombres de las zonas» que añade, renombra y quita zonas, botón «Asignar a la zona…» para varios canales a la vez; las zonas se leen y se escriben con los canales. Corrige el canal escrito por el programa que no aparecía en la pantalla de la radio hasta que se le daba una zona (probado en la RT-950 Pro con Hiram)
- **Ferrite y Hiram: módulo SSB**: botón «Instalar el módulo SSB…» en la ventana del firmware: el programa lo toma de tu archivo .BTF original de Radtel y lo entrega a la radio encendida, que lo comprueba y lo conserva; sin el módulo la radio solo recibe en AM y FM
- **Ventana del firmware de la RT-950 Pro**: con Hiram, los botones, los avisos y la palabra de confirmación nombran Hiram y no Ferrite; botón nuevo para guardar la copia completa de la memoria también en otra carpeta

### Notas
- Las zonas y el módulo SSB aún no se han probado en una radio real: primero lee la radio y conserva la copia.

## IU0VYT Flash 4.65.0

### Novedades
- **Radtel RT-950 Pro con el firmware Hiram**: nueva ficha «RT-950 Pro (firmware Hiram)», reconocida automáticamente, con canales, ajustes y gestión del firmware (actualizar, recargar, sustituir). Los cuatro firmware de la radio (original de Radtel, nicFW950, Ferrite, Hiram) se intercambian entre sí en cualquier sentido con el mismo procedimiento guiado; desde la ficha de otro firmware la radio ni se lee ni se escribe
- **Ferrite y Hiram: más ajustes**: 45 entradas nuevas, divididas en grupos: indicativo, tarjeta del propietario, pantalla, escaneo, posición y GPS, APRS, DTMF, receptor de HF

### Notas
- Hiram no se ha probado en una radio real: primero solo lectura; para cambiar de firmware, haz antes la copia completa de la memoria y sigue el procedimiento guiado.

## IU0VYT Flash 4.64.0

### Novedades
- **Tres radios nuevas con los drivers de CHIRP**: móvil bibanda Yaesu FT-8000R (50 + 50 canales), móvil bibanda Retevis MA1 (999 canales) y repetidor GMRS Retevis RT97S (16 canales), con canales y ajustes
- **Comprobación de actualizaciones**: la casilla «Buscar actualizaciones en cada inicio» de la ficha «Info» ahora se recuerda después de cerrar el programa; antes la elección se perdía en cada reinicio
- **Privacidad**: se ha quitado de un comentario del código la dirección de correo de un autor de CHIRP (queda el nombre)

### Notas
- Radios nuevas verificadas en radios simuladas y comparadas byte a byte con CHIRP; ninguna se ha probado en una radio real: primero solo la lectura.

## IU0VYT Flash 4.63.0

### Novedades
- **RT-950 Pro, nueva opción «Recargar»**: en la ventana del firmware, junto a «Actualizar» y «Sustituir», «Recargar» vuelve a poner el firmware de la pestaña (original, nicFW950 o Ferrite), incluso en la misma versión: es la forma de salir del firmware de servicio «Backup & Restore» cargado por error o de arreglar una carga fallida
- **Ventanas del firmware más sencillas**: explicaciones y leyendas más cortas, notas técnicas y frases repetidas eliminadas, recuadros del firmware de servicio y de los enlaces plegables
- **Hiram y firmwares derivados de Ferrite**: además de los canales se gestionan los ajustes comunes con Ferrite; el archivo .ffw sin firma (hiram-tx.ffw) se carga desde la pestaña Ferrite, con un aviso y las mismas comprobaciones de huellas y zonas de memoria
- **Quansheng UV-K5 con el cargador de la serie 5**: actualización del firmware con la transferencia cifrada, según el protocolo publicado por el programa libre K5TOOL (GNU GPL v3)
- **Privacidad**: nota en la pestaña «Info» y archivo PRIVACY.md: el programa no recoge datos; la búsqueda de actualizaciones al inicio se puede desactivar; se han quitado de los comentarios del código los nombres de quienes avisaron de fallos

### Notas
- Novedades verificadas con radios simuladas. El archivo real de Hiram ha sido comprobado por el programa, pero Hiram y el cargador de la serie 5 no se han probado en una radio real: primero solo lectura.
- El paquete no incluye ningún firmware: los archivos se descargan de las páginas de sus autores y siguen bajo sus licencias.

## IU0VYT Flash 4.62.0

### Novedades
- **RT-950 Pro, todos los firmware también en la versión estable**: la copia completa de la memoria y su restauración, los pasos entre el firmware original, nicFW950 y Ferrite y la escritura de las partes del archivo .ffw ya no son funciones de prueba: el autor las probó en una RT-950 Pro real el 15/12/2026 y todas salieron bien al primer intento
- **Ventana del firmware de la RT-950 Pro**: explicación junto al botón de las partes de Ferrite (se activa tras elegir el archivo .ffw), aviso sobre el firmware de servicio «Backup & Restore» (no cargarlo si no hace falta, y cómo remediarlo), avisos del archivo .ffw actualizados
- **Firmware derivados de Ferrite (por ejemplo Hiram)**: la radio se reconoce como «compilación no oficial» y solo se gestionan los canales; los ajustes no se leen ni se escriben, porque pueden estar en posiciones distintas. Un archivo .ffw no firmado por el autor de Ferrite no se carga
- **Copias de seguridad**: nuevo botón «Exportar una copia de seguridad…» en la ventana del cable: guarda donde quieras un duplicado de una copia, releído y comparado; el original se queda en su carpeta
- **Traducciones y licencias**: todos los textos de la ventana del firmware de la RT-950 Pro están ahora traducidos a los 12 idiomas; AUTORES_Y_LICENCIAS indica con precisión qué procede de los proyectos nicFW950, Ferrite, Hiram y K5TOOL (solo hechos técnicos, ningún código) y que Ferrite tiene licencia PolyForm Noncommercial. Quansheng: una radio con un cargador de la serie 5 se reconoce y el programa se detiene con un mensaje claro

### Notas
- Las funciones de la RT-950 Pro las probó el autor en una radio real (firmware original V0.30, nicFW950, Ferrite 0.9.12) con la 4.61.0. Las novedades de esta versión (firmware derivados de Ferrite, exportación de las copias, cargador de la serie 5) están verificadas con radios simuladas: Hiram no se ha probado en una radio real.
- El paquete no incluye ningún firmware: los archivos se descargan de las páginas de sus autores y siguen bajo sus licencias.

## IU0VYT Flash 4.61.0

### Novedades
- **RT-950 Pro, restauración de la copia completa de la memoria**: funciona al primer intento. La comprobación final de los bloques se hace ahora justo después de escribir: antes venía tras una espera en la que el firmware de servicio volvía a su velocidad inicial, y la radio parecía no responder (función de las versiones de prueba)
- **RT-950 Pro con Ferrite**: «Identificar» y la identificación automática reconocen la radio; antes había que elegir la pestaña a mano y aparecía el aviso «un dispositivo responde pero no se deja leer»
- **«Identificar» con la pestaña ya abierta**: para la RT-950 Pro con nicFW950 o Ferrite y para las radios con nicFW basta una comprobación breve, sin volver a leer toda la memoria
- **Ventana del firmware de la RT-950 Pro**: recuadro sobre el firmware de servicio «Backup & Restore» (cuándo hace falta, cómo se usa, botón para descargarlo), enlaces a las páginas donde descargar la última versión del firmware original, de nicFW950, de Ferrite y del firmware de servicio, botón «Copiar el registro»; una restauración vale para un solo cambio de firmware

### Notas
- La restauración de la copia completa y los pasos con Ferrite siguen siendo funciones de prueba. El autor los probó en una RT-950 Pro real con la 4.60.0; las correcciones de esta versión están verificadas en radios simuladas que se comportan como la real.
- Los textos nuevos de la ventana del firmware están en italiano y en inglés.

## IU0VYT Flash 4.60.0

### Novedades
- **Radtel RT-950 Pro con Ferrite 0.9.12**: corregido el error «versión de la radio desconocida» que aparecía en cada conexión desde la ficha Ferrite (canales, ajustes, partes del archivo .ffw)
- **RT-950 Pro, restauración de la copia completa de la memoria**: ya no termina con un error en el primer intento. El firmware de servicio no confirma el guardado final: ahora el programa vuelve a leer y comprueba todos los bloques escritos y termina solo (función de las versiones de prueba)
- **RT-950 Pro, cambios de firmware en las versiones de prueba**: firmware original, nicFW950 y Ferrite en todos los sentidos, con procedimiento guiado paso a paso, pequeños botones «i» que abren una breve explicación y la copia completa de la memoria comprobada por el programa antes de cada cambio en el que interviene Ferrite. En las versiones estables se mantiene el cambio entre original y nicFW950

### Notas
- Los cambios en los que interviene Ferrite y la restauración de la copia completa son funciones de prueba: solo aparecen en las versiones de prueba y están verificadas con radios simuladas; las pruebas en la radio real están en curso.
- Los textos nuevos de las funciones de prueba están en italiano e inglés.

## IU0VYT Flash 4.59.0

### Novedades
- **Radtel RT-950 Pro, sustitución guiada del firmware**: en la ventana del firmware, «Sustituir» acompaña ahora paso a paso entre el firmware original y nicFW950: qué hacer antes de la carga (guardar canales y ajustes, copia completa de la memoria recomendada, archivo .BTF original a mano) y qué hacer después; la carga solo empieza con todas las líneas marcadas. El paso a Ferrite queda solo en las versiones de prueba; desde la pestaña Ferrite el firmware solo se puede actualizar, y para volver atrás el programa remite a Ferrite Console del autor
- **Listas alternativas de 5 a 10**: en el archivo de repetidores las direcciones distintas de la de IK2ANE que se pueden guardar pasan de 5 a 10, en la ventana «Listas alternativas» y en el menú desplegable de la dirección; las ya guardadas se quedan en su sitio
- **Yaesu FT-70DR / FT-70DE alineada con el CHIRP de diciembre de 2026**: canales digitales C4FM, tonos cruzados (DCS solo en transmisión, subtono / DCS, DCS / subtono), nombre del canal reescrito solo si cambia, bancos gestionados como lo hace la radio y 13 ajustes más (51 en total)

### Notas
- La sustitución guiada del firmware de la RT-950 Pro sigue las indicaciones de los autores de los firmwares, pero no se ha probado en una radio real.
- Yaesu FT-70D: verificada mediante la comparación con CHIRP y con una radio simulada, no en una radio real: primero solo la lectura.

## IU0VYT Flash 4.58.0

### Novedades
- **Listas alternativas en el archivo de repetidores**: en «Importar repetidores al archivo» se pueden guardar hasta 5 direcciones distintas de la de IK2ANE, cada una con una etiqueta opcional (30 caracteres) y una posición numerada; una dirección solo se guarda si funciona y una posición ocupada solo se sobrescribe tras la confirmación. Las direcciones guardadas aparecen en el menú desplegable y en la ventana del nuevo botón «Listas alternativas»
- **Radtel RT-950 Pro, un firmware por ficha**: las tres fichas (firmware original, nicFW950, Ferrite) tienen cada una «Actualizar el firmware»: se actualiza el firmware de la ficha o se sustituye por uno de los otros dos, y el programa comprueba que el archivo elegido sea el correcto
- **Cinco portátiles y un móvil con los controladores de CHIRP**: Boristone BR-3, Weierwei VEV-V8 Plus y VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) y el móvil BridgeCom BCM-220; ajustes para BR-3, KG-UV96G y BCM-220
- **Alineación con el CHIRP de diciembre de 2026**: Kenwood TM-D750 (banda del canal escrita como la espera la radio), Wouxun KG-WV50 (posición de los canales) y familia KG-UV8D (canales borrados como en las radios de fábrica)

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.
- Yaesu FT-70D: todavía no alineada con los cambios de diciembre del controlador de CHIRP; se comporta como en la versión 4.57.

## IU0VYT Flash 4.57.0

### Novedades
- **Cinco móviles con los controladores de CHIRP**: AnyTone AT-5888UV III (750 canales), Retevis RA87 (GMRS, dos lados de 100 canales), BTECH UV-50X3 (dos lados de 500 canales), Yaesu FTM-300DR y FTM-150E (999 canales, la copia se inicia desde la radio)
- **Ajustes para las cinco**: con las opciones de CHIRP; quedan fuera las opciones delicadas (límites de banda, bloqueo de la radio, contraseña de encendido)

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.

## IU0VYT Flash 4.56.0

### Novedades
- **Ocho móviles con los controladores de CHIRP**: Luiton LT-725UV, Baojie BJ-218 (también Zastone y Hesenate) y BJ-318 (128 canales por banda), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus y KG-UV920P-A (999 canales), Retevis RT98 (199 canales, también en las versiones PMR446 y Freenet)
- **Ajustes para siete de estas radios**: todas menos la Baojie BJ-318, con las opciones de CHIRP; quedan fuera las opciones delicadas (límites de banda, bloqueo de la radio, datos de fábrica)

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.

## IU0VYT Flash 4.55.0

### Novedades
- **Ocho móviles con los controladores de CHIRP**: TYT TH-7800 y TH-9800 (800 canales), Kenwood TM-D750 (1000 canales, también D-STAR), Yaesu FTM-350 (501 canales por lado), Alinco DR-735T / DR-735E (1000 canales), Retevis RA86 (GMRS, 99 canales), Baojie BJ-9900 (128 canales por lado) y Zastone ZT-D9000 (512 canales)
- **Ajustes para otras diez radios**: TYT TH-7800 y TH-9800, Retevis RA86 y RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 y FTM-350 (indicativo APRS), con las opciones de CHIRP

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.

## IU0VYT Flash 4.54.0

### Novedades
- **Móviles Yaesu con los controladores de CHIRP**: FT-2800M (200 canales), FT-2900 / FT-1900 (200 canales; una sola ficha para las versiones R, E y con transmisión ampliada: el programa recuerda la versión declarada por la radio al leer y la usa al escribir), FT-8100R (99 canales VHF y 99 UHF), FT-90R (180 canales), FTM-3200D y FTM-7250D (199 canales, parte analógica); la copia parte de la radio
- **Icom IC-2730A / IC-2730E y Wouxun KG-WV50 con los controladores de CHIRP**: canales de la móvil bibanda Icom y del portátil Wouxun (nombres de hasta 12 caracteres, también en chino)
- **Corrección**: con el firmware F4HWN Fusion 5.x (Quansheng UV-K1 y UV-K5 V3) mover un canal ya no provoca un error del programa (defecto presente desde la 4.15)

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.

## IU0VYT Flash 4.53.0

### Novedades
- **Móviles Icom con los controladores de CHIRP**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 e ID-5100: canales, con los ajustes de la IC-2300H y las listas de indicativos D-STAR de las IC-2200H, IC-2820H e ID-800H; de la ID-5100 se leen los tres tamaños de memoria (según el firmware)
- **Móviles Yaesu con los controladores de CHIRP**: FT-1802M (200 canales) y FT-1500M (130 canales); la copia parte de la radio
- **Identificación automática**: si el puerto del cable no se abre (falta el controlador del cable, puerto ocupado por otro programa) la búsqueda ya no se reinicia continuamente: el estado indica que el puerto no se abre, el registro de diagnóstico ya no se llena y la búsqueda se reanuda sola cuando el puerto vuelve a estar disponible

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.

## IU0VYT Flash 4.52.0

### Novedades
- **Móviles con los controladores de CHIRP**: AnyTone AT-5888UV (también Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E y Jetstream JT270M / JT270MH (también con dos bancos de 99 canales), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 y TK-860 / TK-862 / TK-868, Yaesu FT-8800 (doble banda, 1024 canales), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86**: móvil GMRS que no está en CHIRP: canales y nombres obtenidos del software del fabricante
- **Contraseña de programación desde la ventana del cable**: para Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo y Baofeng DR-1801UV: la escribe el usuario y el programa la envía a la radio como hace el software del fabricante; en la TD-M11 también se puede ver, cambiar y quitar entre los ajustes
- **Corrección**: mover un canal en las TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 y Explorer QRZ-1 ya no provoca un error del programa (un fallo presente desde la versión 4.2)

### Notas
- Ninguna de las radios nuevas se ha probado en hardware real: primero solo la lectura.

## IU0VYT Flash 4.51.0

### Novedades
- **Móviles Kenwood**: TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (canales y 24 ajustes) y TK-7102, TK-8102, TK-7108, TK-8108 (canales y 8 ajustes), con los controladores de CHIRP
- **Radtel RT-950 Pro con Ferrite**: 34 ajustes leídos y escritos (los comprueba la radio); el archivo de actualización .ffw se abre desde la ventana del firmware, con la firma del autor y las huellas comprobadas
- **Contraseña de programación**: en la Baofeng DM-32UV ya no detiene la lectura ni la escritura; en la familia Radioddity GM-30 el programa intenta continuar y solo se detiene si es la radio la que no avanza
- **Solo en las versiones de prueba**: para la RT-950 Pro, restauración de la copia completa de la memoria y escritura de las partes de Ferrite: funciones experimentales, aún no probadas en una radio real

### Notas
- Ninguna de las radios y funciones nuevas se ha probado de verdad: primero solo la lectura.
- El archivo .ffw aún no se ha abierto con un archivo real del autor de Ferrite; las funciones experimentales de la RT-950 Pro tienen sus textos solo en inglés.

## IU0VYT Flash 4.50.0

### Novedades
- **«Identificar» con un puerto que no se abre**: la búsqueda se detiene enseguida e indica el motivo. Antes pasaba todos los intentos en un instante y terminaba con «Ninguna radio reconocida tras 175 intentos (0 s)» (cable en un hub USB, comunicado por un usuario). «Detener» ahora también para una búsqueda que está esperando el puerto: antes respondía que la escritura no se puede interrumpir.
- **Textos que quedaban en italiano en los demás idiomas**: corregido el mensaje «Ninguna radio reconocida…», que quedaba medio en italiano (comunicado por un usuario).
- **Baofeng UV-5R5**: ahora está entre los modelos de la pestaña «UV-5RX (5RX)», con la que un usuario la leyó y la escribió.
- **Radios móviles, 33 modelos nuevos con los controladores de CHIRP (canales y ajustes)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 y GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 y KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (también las versiones con VOX), Midland DBR2500 y Yedro YC-M04VUS.
- **Kenwood, 6 radios móviles nuevas**: TM-271, TM-281, TM-471, TM-V71, TM-D710 y TM-D710G, programadas canal por canal por el puerto de PC (solo canales).

### Notas
- Ninguno de los modelos nuevos se ha probado en una radio real: primero solo la lectura. Las radios que se identifican como otro modelo de la misma familia se eligen a mano.
- Kenwood TM-V71 / TM-D710: la lectura de los 1000 canales tarda unos minutos.

## IU0VYT Flash 4.49.0

### Novedades
- **Radtel RT-950 Pro con el firmware nicFW950 (versiones 4, 5 y 6)**: la ficha usa ahora los datos de este firmware (posición de los canales, niveles de potencia, ancho automático, conexión) y tiene su propia tabla de ajustes. Antes los canales de estas versiones no se leían bien. La RT-880 con nicFW880 no cambia.
- **Radtel RT-950 Pro con el firmware Ferrite**: ficha nueva, experimental, para leer y escribir los canales (hasta 4000). Se elige a mano.
- **Radtel RT-950 Pro, copia completa de la memoria (4 MiB)**: botón nuevo en la ventana del firmware, para usar con el firmware «Backup & Restore» del autor de nicFW. Guarda un archivo .950spi. Solo lectura: la restauración aún no existe.
- **Firmware del autor de nicFW para la RT-950 Pro**: se reconocen y se describen nicFW950 6.00.19d, «Backup & Restore», «recovery» y los firmware de prueba.
- **Retevis, 4 modelos nuevos obtenidos de los programas del fabricante**: H777D en las versiones FRS y PMR (16 canales con nombres), RT22MAX (14 canales, 7 ajustes y la contraseña de programación entre los ajustes), RT7 (16 canales y 15 ajustes).
- **«Identificar» pulsado a mano con la ficha de la radio ya abierta**: ya no vuelve a leer toda la memoria: hace una comprobación breve y avisa de que la radio ya está identificada (visto y probado en la Bajeton BJ-9000). Botón nuevo «Olvidar las radios ya reconocidas».
- **Identificación automática**: cuando una radio ha respondido y el programa está buscando el modelo aparece el aviso «Radio detectada: buscando el modelo. Espera, por favor.».

### Notas
- Las novedades para la RT-950 Pro (nicFW950, Ferrite, copia completa) no se han probado en una radio real: primero solo lectura. El firmware «Backup & Restore» debe usarse solo en la RT-950 Pro.
- Ninguno de los 4 modelos Retevis se ha probado en una radio real: primero solo lectura. La H777D y la RT22MAX se eligen a mano («Identificar» no las distingue).

## IU0VYT Flash 4.48.0

### Novedades
- **Escritura tras la copia de seguridad**: con «primero leer la radio y guardar una copia de seguridad» la escritura podía terminar enseguida con «la radio no responde». Algunas radios se reinician después de cada conexión, incluso tras una simple lectura (visto en las Baofeng UV-5R III y UV-5R5, comunicado por dos usuarios). Ahora el programa espera y vuelve a intentarlo hasta que la radio está lista (hasta 45 segundos). La corrección vale para todas las radios.
- **Idiomas de la interfaz**: eliminado el italiano que quedaba en los otros 12 idiomas en los mensajes de error, en los títulos de las ventanas de lectura y escritura y en la línea de progreso («Leyendo… 90%»).
- **Retevis, 8 modelos nuevos obtenidos de los programas del fabricante**: RT17, RT617, RT67, RT667, RB635 y RT618 (canales y ajustes); B3S y B63S (canales y 9 ajustes).
- **Contraseña de programación**: ya no impide la lectura ni la escritura en las Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, la Bajeton DM-5000 y la familia Baofeng BF-T17 / BF-T18 / GT-18; la contraseña se queda como está.
- **Baofeng UV-5R5**: ahora está en la lista de modelos, en la ficha UV-5R.

### Notas
- La corrección de la escritura tras la copia de seguridad se ha probado con radios simuladas, todavía no en una radio real.
- Ninguno de los 8 modelos Retevis se ha probado en una radio real: primero solo lectura. Las B3S y B63S responden como una Baofeng UV-5R: la ficha hay que elegirla a mano.

## IU0VYT Flash 4.47.0

### Novedades
- **Retevis, 24 modelos nuevos obtenidos de los programas del fabricante**: B3B, B63B, RT22P, RT622P, RB666, RB666P (misma memoria de canales que la nueva versión de la H777); RB45, RB645, RB47; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (familia de la T18); RB65, RB66, RB66P (una frecuencia y un tono por canal). La conexión, la lectura y la escritura están reescritas desde cero y comprobadas con los archivos de datos de fábrica de los programas. Las RB66 y RB66P, y las RB669, RT68H y RT668H, responden con el mismo código: la ficha correcta hay que elegirla a mano.
- **Ajustes de los 24 modelos Retevis**: 241 elementos en total (squelch, tiempo máximo de transmisión, VOX, exploración, guía de voz, ahorro de batería, pitido, teclas laterales…). Solo se ofrecen los elementos que el programa del modelo muestra; los valores de los 24 archivos de fábrica son todos opciones admitidas.
- **Contraseña de programación**: en los 24 modelos Retevis y en la nueva versión de la Retevis H777 no impide la lectura ni la escritura, como en CHIRP (el programa del fabricante, en cambio, se detiene si la contraseña no es la escrita por el usuario). Es un elemento de los ajustes, en claro: se puede ver, cambiar y quitar. La longitud y los caracteres son los del programa del fabricante: 6 caracteres (3 en RB45, RB645, RB47 y RB66; 4 en RB66P), cifras y letras (solo cifras en RB65 y RB66). En B3H, B63H, RB45, RB645, RB66 y RB666, cuyo programa no muestra la casilla de la contraseña, un aviso lo recuerda.
- **Ajustes para radios que solo tenían los canales**: familia AnyTone (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 y DMR-6X2 PRO: 27 elementos, a partir de las descripciones de la memoria de qdmr y dmrconfig); TYT MD-UV380, MD-UV390, MD-2017 y MD-9600, Retevis RT3S y RT82 (los elementos de la Baofeng DM-1701); Radtel RT-880 y RT-950 Pro con el firmware nicFW880 / nicFW950 (17 elementos, a partir de la documentación del autor); TID TD-UV68 (los elementos de la TD-H8); Radtel RT-890 con el firmware M7OCM (53 elementos).
- **Versiones de prueba**: una copia con un número más alto que la última versión estable publicada muestra una barra de aviso («Versión de prueba (beta testing)…») y, solo ella, propone la versión de prueba siguiente, descargada siempre de GitHub. Quien usa la versión estable no ve las versiones de prueba.

### Notas
- Ninguna de las 24 radios Retevis se ha probado en un equipo real, ni los canales ni los ajustes: primero solo lectura, después un único ajuste inofensivo. Si la radio responde de forma inesperada, la lectura se detiene con un mensaje y no se escribe nada en la radio.
- Con una contraseña de programación ya presente el programa intenta leer y escribir igualmente, como CHIRP: no se ha probado en una radio real.
- Las RB66 y RB66P, y las RB669, RT68H y RT668H, responden con el mismo código: la ficha correcta hay que elegirla a mano.
