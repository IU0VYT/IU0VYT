# IU0VYT Flash 4.90.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.90.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.90.0)

IU0VYT Flash V.4.90.0 para Microsoft Windows 10/11

### Novidades
- **Retevis, 11 rádios novos**: RB37, RB637, RB689, RT48H, RT648H, RT46, C5B, C65B, as versões europeias do RT86S (PMR446) e do RT86A, e o móvel R1: canais e definições, com protocolo e memória obtidos dos programas do fabricante.
- **Radtel e Baofeng, 7 rádios novos**: Radtel KDC70 (KD-C1 Plus), RT12, RT-67 (H300), A09, N1 / RT519A, RT88; Baofeng BF-V1. Canais e definições, incluindo a palavra-passe de programação quando existe.
- **Retevis RB68 e RB668**: agora há também as definições (squelch, TOT, varredura, guia de voz, VOX, quatro funções das teclas laterais) e a palavra-passe de programação.
- **Correções para a família Retevis RT21**: em RB626, RB89, RT86, RT86S, RT86A, RB28B e RB628B, apagar ou mover um canal alterava algumas definições do rádio (squelch, TOT, guia de voz): já não acontece. RT86A: a varredura e a potência dos canais eram lidas e escritas no sítio errado (o CHIRP tem o mesmo erro) e agora há três potências. RT86S: nível e atraso do VOX no sítio certo.
- Galeria: 873 modelos de 64 marcas (824 com canais, 737 com definições).

### Notas
- Os rádios novos foram testados com rádios simulados e comparados com os programas dos fabricantes: ainda não em rádios reais. Na primeira vez, fazer só a leitura.
- Quem programou um RT86A com uma versão anterior deste programa deve voltar a lê-lo com o cabo antes de o alterar: a varredura e a potência aparecerão de forma diferente.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes aprovados: suite completa, com as comparações byte a byte com o CHIRP.
