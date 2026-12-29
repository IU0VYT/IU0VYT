# IU0VYT Flash 4.99.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
<td align="center"><a href="it.md"><img src="../../docs/img/flags/it.svg" width="36" height="24" alt=""><br><sub>Italiano</sub></a></td>
<td align="center"><a href="fr.md"><img src="../../docs/img/flags/fr.svg" width="36" height="24" alt=""><br><sub>Français</sub></a></td>
<td align="center"><a href="de.md"><img src="../../docs/img/flags/de.svg" width="36" height="24" alt=""><br><sub>Deutsch</sub></a></td>
<td align="center"><a href="es.md"><img src="../../docs/img/flags/es.svg" width="36" height="24" alt=""><br><sub>Español</sub></a></td>
<td align="center"><img src="../../docs/img/flags/pt.svg" width="36" height="24" alt=""><br><sub><b>Português</b></sub></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.99.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.99.0)

IU0VYT Flash V.4.99.0 para Microsoft Windows 10/11

### Novidades
- **Retevis RT27 (PMR446)**: ficha nova, obtida a partir do programa do fabricante: 16 canais com potência, largura de banda, tons e varrimento. Os três últimos bytes de cada canal dependem da calibração de fábrica do rádio e são calculados como faz o programa do fabricante: por isso um ficheiro só se escreve no rádio de onde foi lido. As outras definições e a calibração não são alteradas.
- **Palavras-passe entre as definições, como no CHIRP**: Kenwood TM-D710 e TM-D710G em modo clone: palavra-passe de arranque e o seu interruptor, que se desliga sozinho quando a palavra-passe está vazia. Baofeng K6 / K63 e Radtel RT-880G: palavra-passe de arranque (o interruptor já existia).
- Galeria: 892 modelos de 64 marcas (843 com canais, 757 com definições).

### Notas
- A ficha do RT27 e as opções novas ainda não foram testadas em rádios reais: primeiro apenas a leitura.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes aprovados: suite completa, com as comparações byte a byte com o CHIRP.
