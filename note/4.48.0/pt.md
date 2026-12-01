# IU0VYT Flash 4.48.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.48.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.48.0)

IU0VYT Flash V.4.48.0 para Microsoft Windows 10/11

### Novidades
- **Escrita após a cópia de segurança**: com «primeiro ler o rádio e guardar uma cópia de segurança» a escrita podia terminar de imediato com «o rádio não responde». Alguns rádios reiniciam depois de cada ligação, mesmo após uma simples leitura (visto nos Baofeng UV-5R III e UV-5R5, comunicado por dois utilizadores). Agora o programa espera e tenta de novo até o rádio estar pronto (até 45 segundos). A correção vale para todos os rádios.
- **Idiomas da interface**: removido o italiano que ficava nos outros 12 idiomas nas mensagens de erro, nos títulos das janelas de leitura e escrita e na linha de progresso («A ler… 90%»).
- **Retevis, 8 modelos novos obtidos dos programas do fabricante**: RT17, RT617, RT67, RT667, RB635 e RT618 (canais e definições); B3S e B63S (canais e 9 definições).
- **Palavra-passe de programação**: já não impede a leitura nem a escrita nos Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, no Bajeton DM-5000 e na família Baofeng BF-T17 / BF-T18 / GT-18; a palavra-passe fica como está.
- **Baofeng UV-5R5**: agora está na lista de modelos, no separador UV-5R.
- Galeria: 705 modelos de 54 marcas (655 com canais, 604 com definições).

### Notas
- A correção da escrita após a cópia de segurança foi testada com rádios simulados, ainda não num rádio real.
- Nenhum dos 8 modelos Retevis foi testado num rádio real: primeiro só a leitura. Os B3S e B63S respondem como um Baofeng UV-5R: o separador tem de ser escolhido à mão.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Bateria completa de testes superada: parte geral; 915 comparações de estrutura e 380 leituras / escritas idênticas ao CHIRP.
