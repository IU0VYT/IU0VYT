# IU0VYT Flash 4.71.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.71.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.71.0)

IU0VYT Flash V.4.71.0 para Microsoft Windows 10/11

### Novidades
- **Radtel RT-950 Pro com Ferrite e com Hiram, «Local zone»**: nova coluna «Localizador» na tabela dos canais: a posição do repetidor (localizador, ou latitude e longitude) lê-se e escreve-se por cabo, e é o dado de que o rádio obtém a zona dos repetidores próximos; os repetidores enviados do Arquivo de repetidores levam consigo o localizador da lista (por exemplo a coluna «QRA (L)oc» da lista de IK2ANE)
- **Definições do Ferrite e do Hiram**: nova entrada «Posição fixa» (localizador ou coordenadas), que o rádio usa quando falta o GPS; a entrada da «Local zone» (Desligada, 10, 20, 30, 50, 80 km) passa a ter este nome
- **OpenGD77**: a mesma coluna «Localizador» para a posição do repetidor que o firmware guarda em cada canal
- Galeria: 820 modelos de 64 marcas (770 com canais, 684 com definições).

### Notas
- A posição dos canais está verificada em rádios simulados e ainda não foi experimentada num rádio real: primeiro só a leitura.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes aprovados: suite completa, com as comparações byte a byte com o CHIRP.
