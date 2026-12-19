# IU0VYT Flash 4.69.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.69.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.69.0)

IU0VYT Flash V.4.69.0 para Microsoft Windows 10/11

### Novidades
- **Segurança: alertas do CodeQL corrigidos (5/6)**: o restauro da cópia completa da memória do RT-950 Pro lê apenas o ficheiro escolhido pelo utilizador, nunca um caminho enviado com o pedido; na versão de testes (Linux) os endereços dos servidores simulados só são aceites se apontarem para este computador; a bancada de testes das traduções já não recebe a pasta e o idioma da linha de comandos
- Galeria: 820 modelos de 64 marcas (770 com canais, 684 com definições).

### Notas
- Nada muda na utilização: a cópia completa restaura-se como antes.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes aprovados: parte geral do conjunto de testes; os controladores dos rádios não mudaram em relação à 4.68.0 (comparações com o CHIRP não repetidas).

---

Esta versão inclui também as novidades da versão 4.68.0, que não teve uma versão estável própria. Aqui estão.

## IU0VYT Flash 4.68.0

### Novidades
- **Quatro rádios novos com os controladores do CHIRP**: rádio móvel para a banda dos 4 m AnyTone AT-5189 (250 canais), Wouxun KG-989G (GMRS, 400 canais), Retevis RB48 Plus (GMRS, 30 canais de frequência fixa) e WLN KD-C1T (PMR446, 16 canais), com canais e definições
- **Alinhamento com o CHIRP de dezembro de 2026**: Yaesu VX-6 (frequências no passo de 12,5 kHz), FTM-300DR e FTM-150 (canais de 8,33 kHz da banda aeronáutica, desvios acima de 12,75 MHz, nomes com caracteres japoneses; o FTM-150 vale também para a versão R, com nomes de 8 caracteres e receção até 550 MHz), Kenwood TH-D74, TH-D75 e TM-D750 (no TM-D750 a FM estreita e o modo DR têm agora os valores certos)
- **Ferrite e Hiram: módulo SSB depois de uma mudança de firmware**: o procedimento guiado para o Ferrite e para o Hiram lembra, como último passo, de instalar o módulo SSB: cada regresso ao firmware original retira-o do rádio (visto no RT-950 Pro)
- **Hiram testado num rádio real**: foi retirado da ficha o aviso «não testado»: canais, zonas, módulo SSB e mudanças de firmware foram testados pelo autor num RT-950 Pro

### Notas
- Os quatro rádios novos estão verificados em rádios simulados e comparados byte a byte com o CHIRP; nenhum foi testado num rádio real: primeiro só leitura.
- Kenwood TM-D750: um canal em FM estreita ou em modo DR escrito com uma versão anterior deve ser verificado e escrito de novo.
