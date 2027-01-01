# IU0VYT Flash 4.104.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.104.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.104.0)

IU0VYT Flash V.4.104.0 para Microsoft Windows 10/11

### Novidades
- **Retevis RT80: rádio novo, só de leitura**: leem-se frequências, tons e nomes dos canais, para guardar ou copiar para outro rádio; a escrita fica desligada. Protocolo obtido do programa do fabricante.
- **Canais DMR: código de cor, slot e contacto para todas as famílias**: as três colunas chegam também a Baofeng RD-5R, DM-1801, DR-1801UV e DM-32UV, OpenGD77 e OpenUV380, à família AnyTone e BTECH DMR-6X2, Retevis RT83, RT73, RB22, RT68D, RT668D, P4 e P64, Radioddity DB25-D, Radtel RT-5D, Bajeton DM-5000. Um contacto em falta no rádio é acrescentado.
- **Nova coluna «Grupos RX»**: os grupos que um canal DMR escuta, escritos como números separados por vírgulas, para os rádios TYT e gémeos (MD-UV380, MD-380 e os outros), Baofeng RD-5R e DM-1801, Retevis HD1 e HD2; as listas e os contactos em falta são acrescentados. O menu «Ordenar» ordena também por grupos.
- **Retevis RT73 e Radioddity DB25-D**: contacto dos canais DMR e somas de verificação na leitura e na escrita, verificados em memórias de rádios reais.
- **Retevis HD1 e HD2**: entre as definições também os outros ID DMR; no HD1 a escrita espera 10 segundos depois do reinício do rádio.
- **Exportação em tabela e DR-1801UV**: os ficheiros Excel e CSV têm também as colunas DMR; no DR-1801UV um canal DMR novo nasce com o slot 1.
- Galeria: 902 modelos de 64 marcas (851 com canais, 771 com definições).

### Notas
- As colunas novas e o RT80 ainda não foram testados em rádios reais: primeiro só leitura; depois da primeira escrita verifica no rádio canais, contactos e listas.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes aprovados: suite completa, com as comparações byte a byte com o CHIRP.
