# IU0VYT Flash 4.78.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.78.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.78.0)

IU0VYT Flash V.4.78.0 para Microsoft Windows 10/11

### Novidades
- **Radtel RT-950 Pro com BARA, textos do idioma depois do firmware**: corrigido o erro «o firmware BARA no rádio não usa o ficheiro de idioma» que aparecia quando os textos começavam sozinhos logo após o carregamento do firmware (por exemplo ao passar de Ferrite para BARA): qualquer linha de erro do rádio acabado de reiniciar era tomada por um firmware demasiado antigo; agora o programa espera, tenta de novo e escreve no registo o que o rádio respondeu
- **Radtel RT-950 Pro, origem da cópia completa**: o programa lembra com que firmware no rádio foi feita cada cópia completa (o separador de onde foi feita; para uma cópia indicada à mão, pergunta) e avisa, antes de a usar ou restaurar, se não for a que foi feita com o firmware original da Radtel
- **Kenwood TM-G707 e TM-V7**: separadores novos para os dois rádios móveis (canais lidos e escritos um a um com o rádio ligado; o TM-V7 tem um separador por banda), com o desvio do repetidor escrito no rádio
- Galeria: 831 modelos de 64 marcas (781 com canais, 701 com definições).

### Notas
- A correção dos textos do BARA e os dois Kenwood foram testados com rádios simulados, ainda não com rádios reais.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Testes superados: parte geral e testes do firmware; comparações com o CHIRP não repetidas (controladores inalterados).

---

Esta versão inclui também as novidades das versões 4.71.0 a 4.77.0, que não tiveram uma versão estável própria. Aqui estão, da mais recente.

## IU0VYT Flash 4.77.0

### Novidades
- **Radtel RT-950 Pro com BARA, escolha da língua**: corrigido o erro «404 Not Found» do botão «Escolher o idioma…» (a lista das línguas era pedida à página do autor com um nome de ficheiro errado); a caixa diz agora que a escolha descarrega e instala sozinha o firmware e os textos da língua, e mantém-se a via manual com os dois ficheiros já descarregados
- **Radtel RT-950 Pro, cópia completa da memória**: os procedimentos de mudança de firmware dizem agora que a cópia necessária é a que foi feita com o firmware original da Radtel: na ficha original faz-se antes de mudar de firmware, nas fichas dos outros firmwares (nicFW950, Ferrite, Hiram, BARA) indica-se essa, sem pedir uma nova
- **Bajeton BJ-8300, janela do firmware**: diz agora que o firmware pode ser atualizado, substituído por completo pelo firmware não original TEMPRA e reposto no original, com as ligações para descarregar os dois firmwares
- **Icom ID-31A, ID-51, ID-51 Plus e ID-51 Plus2**: entre as definições, as listas de indicativos D-STAR (MYCALL, URCALL, repetidores), só de leitura como no CHIRP

### Notas
- A escolha da língua do BARA foi testada com a página real do autor (BARA 2.2.9, italiano: lista, descarga e verificação das impressões) e com um rádio simulado, ainda não num rádio real. As listas D-STAR estão comparadas com o CHIRP.

## IU0VYT Flash 4.76.0

### Novidades
- **Radtel RT-950 Pro com BARA, escolha do idioma**: na janela do firmware a nova caixa «Idioma do BARA» mostra os idiomas publicados pelo autor, descarrega da página dele o firmware do idioma escolhido e o ficheiro de textos, verifica-os com as impressões SHA-256 do autor e, depois da atualização, faz o rádio escrever os textos do idioma; também se pode usar um ficheiro .ext.bin já descarregado
- **Firmware do RT-950 Pro**: as ligações «Onde descarregar os firmwares» de todas as fichas (original, nicFW950, Ferrite, Hiram, BARA) incluem agora a página do BARA
- **Definições**: acrescentadas para Kenwood TH-D74, TH-D75 e TM-D750 e para Radioddity DB40-G

### Notas
- A escolha do idioma do BARA está verificada com um rádio simulado e com os ficheiros reais do autor (BARA 2.2.7, inglês e italiano), ainda não num rádio real. O programa não contém nem redistribui ficheiros do BARA: descarrega-os, por tua escolha, da página do autor. As definições novas foram comparadas com o CHIRP.

## IU0VYT Flash 4.75.0

### Novidades
- **Radtel RT-950 Pro com o firmware BARA**: novo separador «RT-950 Pro (firmware BARA)»: canais de 1 a 960, definições (incluindo os nomes das zonas), reconhecimento automático com «Identificar» e firmware; o BARA atualiza-se com o seu ficheiro .btf e troca-se com o firmware original, nicFW950, Ferrite e Hiram com as mesmas regras dos outros separadores; a partir do rádio ligado com o BARA o programa leva-o sozinho ao carregador
- **Arquivo de repetidores**: o painel lateral de edição fecha-se com o novo botão «✕ Fechar o painel», sempre visível no fundo do painel, ou com a tecla Esc; volta a abrir com um clique num repetidor da lista

### Notas
- O separador BARA está verificado com um rádio simulado e com os ficheiros reais do firmware (BARA 2.2.7), ainda não num rádio real: primeiro só a leitura. Os textos do BARA em línguas diferentes do inglês continuam a carregar-se com o programa BARA App do autor.

## IU0VYT Flash 4.74.0

### Novidades
- **Bajeton BJ-8300, firmware**: corrigida a atualização que na 4.73.0 não arrancava («o rádio não se apresentou em modo de atualização»): com o rádio posto à mão em modo de atualização (ligado mantendo premidas as duas teclas PTT laterais) o programa envia-lhe agora o comando de início, como o programa do fabricante; vale para atualizar, instalar o TEMPRA e voltar ao firmware original

### Notas
- A correção está verificada num rádio simulado e com os dois ficheiros de firmware reais (original V0.12 e TEMPRA V4.6T), ainda não no rádio real.

## IU0VYT Flash 4.73.0

### Novidades
- **Bajeton BJ-8300 com TEMPRA, «Identificar»**: o rádio com o firmware TEMPRA é agora reconhecido sozinho, a cada velocidade do cabo (460800, 115200, 57600 baud), e abre-se o seu separador; com o separador do firmware original um rádio com TEMPRA já não é lido por engano: o programa indica o separador certo
- **Bajeton BJ-8300, firmware**: o rádio só entra em modo de atualização à mão (ligado mantendo premidas as duas teclas PTT laterais): a janela guia agora só este procedimento, para atualizar, instalar o TEMPRA e voltar ao firmware original
- **TEMPRA**: nas definições também o indicativo, o destinatário e a última mensagem de APRS, a última mensagem Morse, o canal de C e o VFO de C
- **Quansheng UV-K1 / UV-K5 V3 com o firmware deltafw**: separador novo: canais, definições básicas, reconhecimento automático e carregamento do ficheiro .bin do deltafw; volta-se ao original ou a outro firmware como nos outros separadores
- **Arquivo de repetidores**: a coluna «Localizador» continua visível mas já não se edita na linha: o localizador corrige-se no painel lateral do repetidor

### Notas
- As novidades estão verificadas em rádios simulados (o TEMPRA também com o módulo do seu autor para o CHIRP, o deltafw com as fontes do firmware), ainda não em rádios reais: primeiro só a leitura.

## IU0VYT Flash 4.72.0

### Novidades
- **Arquivo de repetidores**: nova coluna «Localizador» na tabela do arquivo e na janela «Importar repetidores para o arquivo»; o localizador corrige-se à mão com um duplo clique, mesmo antes de importar
- **Bajeton BJ-8300 com o firmware TEMPRA**: novo separador para o firmware não original de tempraturbo (da V3.8T à V4.6T): canais, 16 bancos (coluna «Bancos»: um canal pode estar em vários bancos), nomes dos bancos e definições; atualização do TEMPRA e regresso ao firmware original com os ficheiros .anc
- **Um separador para cada firmware não original**: Quansheng UV-K5 / UV-K6 / UV-5R Plus com F4HWN, com egzumer e com IJV V3, UV-K1 / UV-K5 V3 com F4HWN Fusion e com IJV V4, V5, V6, TIDRADIO TD-H8 com a modificação de nicsure: cada separador gere os canais, as definições e o firmware do seu firmware
- **Kenwood TM-D710 e TM-D710G em «modo clone»**: definições do rádio (66 itens)

### Notas
- O separador TEMPRA está verificado num rádio simulado e com o módulo do seu autor para o CHIRP (os mesmos bytes pelo cabo), ainda não num rádio real: primeiro apenas a leitura.

## IU0VYT Flash 4.71.0

### Novidades
- **Radtel RT-950 Pro com Ferrite e com Hiram, «Local zone»**: nova coluna «Localizador» na tabela dos canais: a posição do repetidor (localizador, ou latitude e longitude) lê-se e escreve-se por cabo, e é o dado de que o rádio obtém a zona dos repetidores próximos; os repetidores enviados do Arquivo de repetidores levam consigo o localizador da lista (por exemplo a coluna «QRA (L)oc» da lista de IK2ANE)
- **Definições do Ferrite e do Hiram**: nova entrada «Posição fixa» (localizador ou coordenadas), que o rádio usa quando falta o GPS; a entrada da «Local zone» (Desligada, 10, 20, 30, 50, 80 km) passa a ter este nome
- **OpenGD77**: a mesma coluna «Localizador» para a posição do repetidor que o firmware guarda em cada canal

### Notas
- A posição dos canais está verificada em rádios simulados e ainda não foi experimentada num rádio real: primeiro só a leitura.
