# IU0VYT Flash 4.70.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.70.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.70.0)

IU0VYT Flash V.4.70.0 para Microsoft Windows 10/11

### Novidades
- **Quansheng UV-K5 / UV-K6 V3 com o firmware Dondji**: novo separador com o driver do CHIRP: 1024 canais, nomes também em caracteres chineses; só os canais são escritos, nunca as definições nem a calibração
- **Kenwood TM-D710 e TM-D710G em «modo clone»**: dois novos separadores «cópia completa» com o driver do CHIRP, ao lado dos que leem um canal de cada vez: toda a memória é lida e escrita de uma só vez; 1000 canais, subtons, DCS, frequência de transmissão separada; as definições lidas do rádio são escritas de volta tal como estão
- **Separador Início**: na caixa das marcas, os dois pequenos rádios da página inicial do site substituem os dois invasores
- **Segurança**: removido «eval» da bancada de testes das traduções (alerta n.º 64 do CodeQL)
- Galeria: 820 modelos de 64 marcas (770 com canais, 684 com definições).

### Notas
- Os três novos separadores foram verificados em rádios simulados e comparados byte a byte com o CHIRP; nenhum foi testado num rádio real: primeiro só a leitura.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes aprovados: suite completa, com as comparações byte a byte com o CHIRP.
