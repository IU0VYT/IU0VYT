# IU0VYT Flash 4.49.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.49.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.49.0)

IU0VYT Flash V.4.49.0 para Microsoft Windows 10/11

### Novidades
- **Radtel RT-950 Pro com o firmware nicFW950 (versões 4, 5 e 6)**: o separador usa agora os dados deste firmware (posição dos canais, níveis de potência, largura automática, ligação) e tem a sua própria tabela de definições. Antes os canais destas versões não eram lidos corretamente. O RT-880 com nicFW880 não muda.
- **Radtel RT-950 Pro com o firmware Ferrite**: separador novo, experimental, para ler e escrever os canais (até 4000). Escolhe-se à mão.
- **Radtel RT-950 Pro, cópia completa da memória (4 MiB)**: botão novo na janela do firmware, para usar com o firmware «Backup & Restore» do autor do nicFW. Guarda um ficheiro .950spi. Só leitura: a reposição ainda não existe.
- **Firmware do autor do nicFW para o RT-950 Pro**: são reconhecidos e descritos o nicFW950 6.00.19d, o «Backup & Restore», o «recovery» e os firmware de teste.
- **Retevis, 4 modelos novos obtidos dos programas do fabricante**: H777D nas versões FRS e PMR (16 canais com nomes), RT22MAX (14 canais, 7 definições e a palavra-passe de programação entre as definições), RT7 (16 canais e 15 definições).
- **«Identificar» premido à mão com o separador do rádio já aberto**: já não volta a ler toda a memória: faz uma verificação breve e avisa que o rádio já está identificado (visto e testado no Bajeton BJ-9000). Botão novo «Esquecer os rádios já reconhecidos».
- **Identificação automática**: quando um rádio respondeu e o programa está a procurar o modelo aparece o aviso «Rádio detetado: a procurar o modelo. Aguarde, por favor.».
- Galeria: 710 modelos de 54 marcas (660 com canais, 606 com definições).

### Notas
- As novidades para o RT-950 Pro (nicFW950, Ferrite, cópia completa) não foram testadas num rádio real: primeiro só a leitura. O firmware «Backup & Restore» deve ser usado só no RT-950 Pro.
- Nenhum dos 4 modelos Retevis foi testado num rádio real: primeiro só a leitura. O H777D e o RT22MAX escolhem-se à mão («Identificar» não os distingue).
- Programa independente, não afiliado aos fabricantes dos rádios.
- Bateria completa de testes superada: parte geral; 915 comparações de estrutura e 380 leituras / escritas idênticas ao CHIRP.
