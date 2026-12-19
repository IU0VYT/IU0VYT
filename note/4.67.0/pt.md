# IU0VYT Flash 4.67.0

<div align="center">
<table>
<tr>
<td align="center"><a href="https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0"><img src="../../docs/img/flags/en.svg" width="36" height="24" alt=""><br><sub>English</sub></a></td>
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

Página da versão no GitHub (em inglês), com a transferência: [V.4.67.0](https://github.com/IU0VYT/IU0VYT/releases/tag/V.4.67.0)

IU0VYT Flash V.4.67.0 para Microsoft Windows 10/11

### Novidades
- **Ferrite e Hiram: módulo SSB a partir dos ficheiros reais da Radtel**: corrigido «Instalar o módulo SSB…», que com todos os ficheiros .BTF originais (V0.27, V0.29, V0.30) respondia «neste ficheiro não está o módulo SSB»: os ficheiros da Radtel terminam com um bloco curto e o programa descartava-os antes de procurar. Agora o módulo é encontrado; um ficheiro que não é do RT-950 Pro tem a sua própria mensagem. A mesma correção no regresso ao firmware original a partir do Ferrite e do Hiram
- Galeria: 816 modelos de 64 marcas (766 com canais, 680 com definições).

### Notas
- Testado com êxito num RT-950 Pro real: com o Hiram, a instalação do módulo SSB, as zonas e o regresso ao firmware original V0.30; com o Ferrite, a instalação do módulo SSB.
- Programa independente, não afiliado aos fabricantes dos rádios.
- Bateria completa de testes superada: parte geral; 1225 comparações de estrutura e 507 leituras / escritas idênticas ao CHIRP.

---

Esta versão inclui também as novidades das versões 4.47.0 a 4.66.0, que não tiveram uma versão estável própria. Aqui estão, da mais recente.

## IU0VYT Flash 4.66.0

### Novidades
- **Ferrite e Hiram: as zonas**: coluna «Zona» na tabela de canais, janela «Nomes das zonas» que adiciona, renomeia e remove zonas, botão «Atribuir à zona…» para vários canais de uma vez; as zonas leem-se e escrevem-se com os canais. Corrige o canal escrito pelo programa que não aparecia no ecrã do rádio enquanto não lhe fosse dada uma zona (testado no RT-950 Pro com Hiram)
- **Ferrite e Hiram: módulo SSB**: botão «Instalar o módulo SSB…» na janela do firmware: o programa retira-o do seu ficheiro .BTF original da Radtel e entrega-o ao rádio ligado, que o verifica e o conserva; sem o módulo o rádio só recebe em AM e FM
- **Janela do firmware do RT-950 Pro**: com o Hiram, os botões, os avisos e a palavra de confirmação referem o Hiram e não o Ferrite; novo botão para guardar a cópia integral da memória também noutra pasta

### Notas
- As zonas e o módulo SSB ainda não foram testados num rádio real: leia primeiro o rádio e guarde a cópia.

## IU0VYT Flash 4.65.0

### Novidades
- **Radtel RT-950 Pro com o firmware Hiram**: nova ficha «RT-950 Pro (firmware Hiram)», reconhecida automaticamente, com canais, definições e gestão do firmware (atualizar, recarregar, substituir). Os quatro firmwares do rádio (original da Radtel, nicFW950, Ferrite, Hiram) trocam-se entre si em qualquer sentido com o mesmo procedimento guiado; a partir da ficha de outro firmware o rádio não é lido nem escrito
- **Ferrite e Hiram: mais definições**: 45 entradas novas, divididas em grupos: indicativo, cartão do proprietário, ecrã, pesquisa, posição e GPS, APRS, DTMF, recetor de HF

### Notas
- O Hiram não foi experimentado num rádio real: primeiro só leitura; para mudar de firmware, faça antes a cópia integral da memória e siga o procedimento guiado.

## IU0VYT Flash 4.64.0

### Novidades
- **Três rádios novos com os drivers do CHIRP**: móvel bibanda Yaesu FT-8000R (50 + 50 canais), móvel bibanda Retevis MA1 (999 canais) e repetidor GMRS Retevis RT97S (16 canais), com canais e definições
- **Verificação de atualizações**: a caixa «Procurar atualizações em cada arranque» do separador «Info» fica agora guardada depois de fechar o programa; antes a escolha perdia-se em cada reinício
- **Privacidade**: foi retirado de um comentário do código o endereço de e-mail de um autor do CHIRP (fica o nome)

### Notas
- Rádios novos verificados em rádios simulados e comparados byte a byte com o CHIRP; nenhum foi experimentado num rádio real: primeiro apenas a leitura.

## IU0VYT Flash 4.63.0

### Novidades
- **RT-950 Pro, nova opção «Recarregar»**: na janela do firmware, ao lado de «Atualizar» e «Substituir», «Recarregar» repõe o firmware do separador (original, nicFW950 ou Ferrite), mesmo na mesma versão: é a forma de sair do firmware de serviço «Backup & Restore» carregado por engano ou de remediar um carregamento falhado
- **Janelas do firmware mais simples**: explicações e legendas mais curtas, notas técnicas e frases repetidas removidas, caixas do firmware de serviço e das ligações recolhíveis
- **Hiram e firmwares derivados do Ferrite**: além dos canais, gerem-se as definições comuns com o Ferrite; o ficheiro .ffw sem assinatura (hiram-tx.ffw) carrega-se a partir do separador Ferrite, com um aviso e as mesmas verificações de impressões e zonas de memória
- **Quansheng UV-K5 com o carregador da série 5**: atualização do firmware com a transferência cifrada, segundo o protocolo publicado pelo programa livre K5TOOL (GNU GPL v3)
- **Privacidade**: nota no separador «Info» e ficheiro PRIVACY.md: o programa não recolhe dados; a procura de atualizações no arranque pode ser desligada; os nomes de quem comunicou defeitos foram retirados dos comentários do código

### Notas
- Novidades verificadas em rádios simulados. O ficheiro real do Hiram foi verificado pelo programa, mas o Hiram e o carregador da série 5 não foram testados num rádio real: primeiro só leitura.
- O pacote não inclui nenhum firmware: os ficheiros descarregam-se das páginas dos seus autores e continuam sob as suas licenças.

## IU0VYT Flash 4.62.0

### Novidades
- **RT-950 Pro, todos os firmwares também na versão estável**: a cópia completa da memória e o seu restauro, as passagens entre o firmware original, o nicFW950 e o Ferrite e a escrita das partes do ficheiro .ffw já não são funções de teste: o autor testou-as num RT-950 Pro real em 15/12/2026 e todas resultaram à primeira tentativa
- **Janela do firmware do RT-950 Pro**: explicação junto ao botão das partes do Ferrite (fica ativo depois de escolher o ficheiro .ffw), aviso sobre o firmware de serviço «Backup & Restore» (não o carregar sem necessidade, e como remediar), avisos do ficheiro .ffw atualizados
- **Firmwares derivados do Ferrite (por exemplo o Hiram)**: o rádio é reconhecido como «compilação não oficial» e só os canais são geridos; as definições não são lidas nem escritas, porque podem estar em posições diferentes. Um ficheiro .ffw não assinado pelo autor do Ferrite não é carregado
- **Cópias de segurança**: novo botão «Exportar uma cópia de segurança…» na janela do cabo: guarda onde quiseres um duplicado de uma cópia, relido e comparado; o original fica na sua pasta
- **Traduções e licenças**: todos os textos da janela do firmware do RT-950 Pro estão agora traduzidos nas 12 línguas; AUTORES_E_LICENCAS indica com precisão o que vem dos projetos nicFW950, Ferrite, Hiram e K5TOOL (apenas factos técnicos, nenhum código) e que o Ferrite tem licença PolyForm Noncommercial. Quansheng: um rádio com um carregador da série 5 é reconhecido e o programa para com uma mensagem clara

### Notas
- As funções do RT-950 Pro foram testadas pelo autor num rádio real (firmware original V0.30, nicFW950, Ferrite 0.9.12) com a 4.61.0. As novidades desta versão (firmwares derivados do Ferrite, exportação das cópias, carregador da série 5) estão verificadas em rádios simulados: o Hiram não foi testado num rádio real.
- O pacote não inclui nenhum firmware: os ficheiros descarregam-se das páginas dos seus autores e continuam sob as suas licenças.

## IU0VYT Flash 4.61.0

### Novidades
- **RT-950 Pro, restauro da cópia completa da memória**: funciona à primeira tentativa. A verificação final dos blocos faz-se agora logo após a escrita: antes vinha depois de uma espera em que o firmware de serviço voltava à velocidade inicial, e o rádio parecia não responder (função das versões de teste)
- **RT-950 Pro com Ferrite**: «Identificar» e a identificação automática reconhecem o rádio; antes era preciso escolher o separador à mão e aparecia o aviso «um dispositivo responde mas não se deixa ler»
- **«Identificar» com o separador já aberto**: para o RT-950 Pro com nicFW950 ou Ferrite e para os rádios com nicFW basta uma verificação breve, sem reler toda a memória
- **Janela do firmware do RT-950 Pro**: caixa sobre o firmware de serviço «Backup & Restore» (quando é preciso, como se usa, botão para o descarregar), ligações para as páginas onde descarregar a última versão do firmware original, do nicFW950, do Ferrite e do firmware de serviço, botão «Copiar o registo»; um restauro vale para uma única troca de firmware

### Notas
- O restauro da cópia completa e os passos que envolvem o Ferrite continuam a ser funções de teste. O autor experimentou-os num RT-950 Pro real com a 4.60.0; as correções desta versão estão verificadas em rádios simulados que se comportam como o real.
- Os textos novos da janela do firmware estão em italiano e em inglês.

## IU0VYT Flash 4.60.0

### Novidades
- **Radtel RT-950 Pro com Ferrite 0.9.12**: corrigido o erro «versão do rádio desconhecida» que aparecia em cada ligação a partir da ficha Ferrite (canais, definições, partes do ficheiro .ffw)
- **RT-950 Pro, restauro da cópia completa da memória**: já não termina com um erro na primeira tentativa. O firmware de serviço não confirma a gravação final: agora o programa volta a ler e verifica todos os blocos escritos e conclui sozinho (função das versões de teste)
- **RT-950 Pro, trocas de firmware nas versões de teste**: firmware original, nicFW950 e Ferrite em todos os sentidos, com procedimento guiado passo a passo, pequenos botões «i» que abrem uma breve explicação e a cópia completa da memória verificada pelo programa antes de cada troca que envolva o Ferrite. Nas versões estáveis mantém-se a troca entre original e nicFW950

### Notas
- As trocas que envolvem o Ferrite e o restauro da cópia completa são funções de teste: só aparecem nas versões de teste e estão verificadas em rádios simulados; os testes no rádio real estão em curso.
- Os textos novos das funções de teste estão em italiano e inglês.

## IU0VYT Flash 4.59.0

### Novidades
- **Radtel RT-950 Pro, substituição guiada do firmware**: na janela do firmware, «Substituir» acompanha agora passo a passo entre o firmware original e o nicFW950: o que fazer antes do carregamento (guardar canais e definições, cópia completa da memória recomendada, ficheiro .BTF original à mão) e o que fazer depois; o carregamento só arranca com todas as linhas marcadas. A passagem para o Ferrite fica apenas nas versões de teste; a partir do separador Ferrite o firmware só pode ser atualizado, e para voltar atrás o programa remete para o Ferrite Console do autor
- **Listas alternativas de 5 para 10**: no arquivo de repetidores os endereços diferentes do de IK2ANE que se podem guardar passam de 5 para 10, na janela «Listas alternativas» e no menu pendente do endereço; os já guardados ficam no seu lugar
- **Yaesu FT-70DR / FT-70DE alinhada com o CHIRP de dezembro de 2026**: canais digitais C4FM, tons cruzados (DCS só na transmissão, subtom / DCS, DCS / subtom), nome do canal reescrito só quando muda, bancos geridos como o rádio faz e mais 13 definições (51 ao todo)

### Notas
- A substituição guiada do firmware do RT-950 Pro segue as indicações dos autores dos firmwares, mas não foi experimentada num rádio real.
- Yaesu FT-70D: verificada pela comparação com o CHIRP e com um rádio simulado, não num rádio real: primeiro só a leitura.

## IU0VYT Flash 4.58.0

### Novidades
- **Listas alternativas no arquivo de repetidores**: em «Importar repetidores para o arquivo» podem guardar-se até 5 endereços diferentes do de IK2ANE, cada um com uma etiqueta facultativa (30 caracteres) e uma posição numerada; um endereço só é guardado se funcionar e uma posição ocupada só é substituída após confirmação. Os endereços guardados aparecem no menu pendente e na janela do novo botão «Listas alternativas»
- **Radtel RT-950 Pro, um firmware por ficha**: as três fichas (firmware original, nicFW950, Ferrite) têm cada uma «Atualizar o firmware»: atualiza-se o firmware da ficha ou substitui-se por um dos outros dois, e o programa verifica se o ficheiro escolhido é o correto
- **Cinco portáteis e um móvel com os controladores do CHIRP**: Boristone BR-3, Weierwei VEV-V8 Plus e VEV-V6, Kenwood TH-K20, Wouxun KG-UV96G (GMRS) e o móvel BridgeCom BCM-220; definições para BR-3, KG-UV96G e BCM-220
- **Alinhamento com o CHIRP de dezembro de 2026**: Kenwood TM-D750 (banda do canal escrita como o rádio espera), Wouxun KG-WV50 (posição dos canais) e família KG-UV8D (canais apagados como nos rádios de fábrica)

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.
- Yaesu FT-70D: ainda não alinhada com as alterações de dezembro do controlador do CHIRP; comporta-se como na versão 4.57.

## IU0VYT Flash 4.57.0

### Novidades
- **Cinco móveis com os controladores do CHIRP**: AnyTone AT-5888UV III (750 canais), Retevis RA87 (GMRS, dois lados de 100 canais), BTECH UV-50X3 (dois lados de 500 canais), Yaesu FTM-300DR e FTM-150E (999 canais, a cópia parte do rádio)
- **Definições para os cinco**: com as opções do CHIRP; ficam de fora as opções delicadas (limites de banda, bloqueio do rádio, palavra-passe de arranque)

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.

## IU0VYT Flash 4.56.0

### Novidades
- **Oito móveis com os controladores do CHIRP**: Luiton LT-725UV, Baojie BJ-218 (também Zastone e Hesenate) e BJ-318 (128 canais por banda), Wouxun KG-UV980P, KG-1000G, KG-1000G Plus e KG-UV920P-A (999 canais), Retevis RT98 (199 canais, também nas versões PMR446 e Freenet)
- **Definições para sete destes rádios**: todos exceto o Baojie BJ-318, com as opções do CHIRP; ficam de fora as opções delicadas (limites de banda, bloqueio do rádio, dados de fábrica)

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.

## IU0VYT Flash 4.55.0

### Novidades
- **Oito móveis com os controladores do CHIRP**: TYT TH-7800 e TH-9800 (800 canais), Kenwood TM-D750 (1000 canais, também D-STAR), Yaesu FTM-350 (501 canais por lado), Alinco DR-735T / DR-735E (1000 canais), Retevis RA86 (GMRS, 99 canais), Baojie BJ-9900 (128 canais por lado) e Zastone ZT-D9000 (512 canais)
- **Definições para mais dez rádios**: TYT TH-7800 e TH-9800, Retevis RA86 e RA25, AnyTone AT-779UV, Radioddity DB20-G, Yaesu FT-8800, FT-90R, FT-2900 / FT-1900 e FTM-350 (indicativo APRS), com as opções do CHIRP

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.

## IU0VYT Flash 4.54.0

### Novidades
- **Móveis Yaesu com os controladores do CHIRP**: FT-2800M (200 canais), FT-2900 / FT-1900 (200 canais; uma só ficha para as versões R, E e com transmissão alargada: o programa memoriza a versão declarada pelo rádio na leitura e usa-a na escrita), FT-8100R (99 canais VHF e 99 UHF), FT-90R (180 canais), FTM-3200D e FTM-7250D (199 canais, parte analógica); a cópia parte do rádio
- **Icom IC-2730A / IC-2730E e Wouxun KG-WV50 com os controladores do CHIRP**: canais do móvel bibanda Icom e do portátil Wouxun (nomes até 12 caracteres, também em chinês)
- **Correção**: com o firmware F4HWN Fusion 5.x (Quansheng UV-K1 e UV-K5 V3) mover um canal já não provoca um erro do programa (defeito presente desde a 4.15)

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.

## IU0VYT Flash 4.53.0

### Novidades
- **Móveis Icom com os controladores do CHIRP**: IC-2100H, IC-2200H, IC-208H, IC-2720H, IC-2300H, IC-2820H, ID-800H, ID-4100 e ID-5100: canais, com as definições do IC-2300H e as listas de indicativos D-STAR dos IC-2200H, IC-2820H e ID-800H; do ID-5100 leem-se os três tamanhos de memória (conforme o firmware)
- **Móveis Yaesu com os controladores do CHIRP**: FT-1802M (200 canais) e FT-1500M (130 canais); a cópia parte do rádio
- **Identificação automática**: se a porta do cabo não abrir (falta o controlador do cabo, porta ocupada por outro programa) a pesquisa deixa de recomeçar continuamente: o estado indica que a porta não abre, o registo de diagnóstico deixa de se encher e a pesquisa recomeça sozinha quando a porta volta a estar disponível

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.

## IU0VYT Flash 4.52.0

### Novidades
- **Móveis com os controladores do CHIRP**: AnyTone AT-5888UV (também Intek HR-2040, Polmar DB-50M, Powerwerx DB-750X), Leixen VV-898 / VV-898S / VV-898E e Jetstream JT270M / JT270MH (também com dois bancos de 99 canais), TYT TH-9000 / Luiton LT-580 / Retevis RT9000D, Kenwood TK-760 / TK-762 / TK-768 e TK-860 / TK-862 / TK-868, Yaesu FT-8800 (banda dupla, 1024 canais), Retevis RA25 / AnyTone AT-779UV / Radioddity DB20-G, Jetstream JT220M
- **Retevis RB86**: móvel GMRS que não está no CHIRP: canais e nomes obtidos do software do fabricante
- **Palavra-passe de programação a partir da janela do cabo**: para Retevis RB86, TIDRADIO TD-M11, Retevis C6 / C66, Radioddity Echo e Baofeng DR-1801UV: o utilizador escreve-a e o programa envia-a ao rádio como faz o software do fabricante; no TD-M11 também se pode ver, alterar e remover entre as definições
- **Correção**: mover um canal nos TYT TH-UV88 / TH-UV98, Retevis RT85 / RA89 / P2 / P62 e Explorer QRZ-1 já não provoca um erro do programa (um defeito presente desde a versão 4.2)

### Notas
- Nenhum dos rádios novos foi testado em hardware real: primeiro só a leitura.

## IU0VYT Flash 4.51.0

### Novidades
- **Móveis Kenwood**: TK-760G, TK-762G, TK-768G, TK-860G, TK-862G, TK-868G (canais e 24 definições) e TK-7102, TK-8102, TK-7108, TK-8108 (canais e 8 definições), com os controladores do CHIRP
- **Radtel RT-950 Pro com Ferrite**: 34 definições lidas e escritas (o rádio verifica-as); o ficheiro de atualização .ffw abre-se na janela do firmware, com a assinatura do autor e as impressões verificadas
- **Palavra-passe de programação**: no Baofeng DM-32UV já não impede a leitura nem a escrita; na família Radioddity GM-30 o programa tenta prosseguir e só para se for o rádio a não avançar
- **Apenas nas versões de teste**: para o RT-950 Pro, restauro da cópia completa da memória e escrita das partes do Ferrite: funções experimentais, ainda não testadas num rádio real

### Notas
- Nenhum dos rádios e funções novos foi testado na prática: primeiro só a leitura.
- O ficheiro .ffw ainda não foi aberto com um ficheiro real do autor do Ferrite; as funções experimentais do RT-950 Pro têm os textos apenas em inglês.

## IU0VYT Flash 4.50.0

### Novidades
- **«Identificar» com uma porta que não abre**: a pesquisa para de imediato e indica o motivo. Antes percorria todas as tentativas num instante e terminava com «Nenhum rádio reconhecido após 175 tentativas (0 s)» (cabo num hub USB, comunicado por um utilizador). «Parar» agora também interrompe uma pesquisa que está à espera da porta: antes respondia que a escrita não pode ser interrompida.
- **Textos que ficavam em italiano nas outras línguas**: corrigida a mensagem «Nenhum rádio reconhecido…», que ficava meio em italiano (comunicado por um utilizador).
- **Baofeng UV-5R5**: está agora entre os modelos do separador «UV-5RX (5RX)», com o qual um utilizador o leu e escreveu.
- **Rádios móveis, 33 modelos novos com os controladores do CHIRP (canais e definições)**: BTECH UV-2501, UV-2501+220, UV-5001, UV-25X2, UV-25X4, UV-50X2, GMRS-20V2, GMRS-50X1 e GMRS-50V2; QYT KT-8900, KT-8900R, KT-UV980, KT-7900D, KT-8900D, KT-5800, KT-980 Plus, KT-WP12 e KT-5000; WACCOM MINI-8900; Luiton LT-588UV; Anysecu WP-9900; Radioddity DB25-G; AnyTone AT-778UV, Retevis RT95, CRT Micron UV (também as versões com VOX), Midland DBR2500 e Yedro YC-M04VUS.
- **Kenwood, 6 rádios móveis novos**: TM-271, TM-281, TM-471, TM-V71, TM-D710 e TM-D710G, programados um canal de cada vez pela porta de PC (apenas canais).

### Notas
- Nenhum dos modelos novos foi testado num rádio real: primeiro apenas a leitura. Os rádios que se identificam como outro modelo da mesma família escolhem-se à mão.
- Kenwood TM-V71 / TM-D710: a leitura dos 1000 canais demora alguns minutos.

## IU0VYT Flash 4.49.0

### Novidades
- **Radtel RT-950 Pro com o firmware nicFW950 (versões 4, 5 e 6)**: o separador usa agora os dados deste firmware (posição dos canais, níveis de potência, largura automática, ligação) e tem a sua própria tabela de definições. Antes os canais destas versões não eram lidos corretamente. O RT-880 com nicFW880 não muda.
- **Radtel RT-950 Pro com o firmware Ferrite**: separador novo, experimental, para ler e escrever os canais (até 4000). Escolhe-se à mão.
- **Radtel RT-950 Pro, cópia completa da memória (4 MiB)**: botão novo na janela do firmware, para usar com o firmware «Backup & Restore» do autor do nicFW. Guarda um ficheiro .950spi. Só leitura: a reposição ainda não existe.
- **Firmware do autor do nicFW para o RT-950 Pro**: são reconhecidos e descritos o nicFW950 6.00.19d, o «Backup & Restore», o «recovery» e os firmware de teste.
- **Retevis, 4 modelos novos obtidos dos programas do fabricante**: H777D nas versões FRS e PMR (16 canais com nomes), RT22MAX (14 canais, 7 definições e a palavra-passe de programação entre as definições), RT7 (16 canais e 15 definições).
- **«Identificar» premido à mão com o separador do rádio já aberto**: já não volta a ler toda a memória: faz uma verificação breve e avisa que o rádio já está identificado (visto e testado no Bajeton BJ-9000). Botão novo «Esquecer os rádios já reconhecidos».
- **Identificação automática**: quando um rádio respondeu e o programa está a procurar o modelo aparece o aviso «Rádio detetado: a procurar o modelo. Aguarde, por favor.».

### Notas
- As novidades para o RT-950 Pro (nicFW950, Ferrite, cópia completa) não foram testadas num rádio real: primeiro só a leitura. O firmware «Backup & Restore» deve ser usado só no RT-950 Pro.
- Nenhum dos 4 modelos Retevis foi testado num rádio real: primeiro só a leitura. O H777D e o RT22MAX escolhem-se à mão («Identificar» não os distingue).

## IU0VYT Flash 4.48.0

### Novidades
- **Escrita após a cópia de segurança**: com «primeiro ler o rádio e guardar uma cópia de segurança» a escrita podia terminar de imediato com «o rádio não responde». Alguns rádios reiniciam depois de cada ligação, mesmo após uma simples leitura (visto nos Baofeng UV-5R III e UV-5R5, comunicado por dois utilizadores). Agora o programa espera e tenta de novo até o rádio estar pronto (até 45 segundos). A correção vale para todos os rádios.
- **Idiomas da interface**: removido o italiano que ficava nos outros 12 idiomas nas mensagens de erro, nos títulos das janelas de leitura e escrita e na linha de progresso («A ler… 90%»).
- **Retevis, 8 modelos novos obtidos dos programas do fabricante**: RT17, RT617, RT67, RT667, RB635 e RT618 (canais e definições); B3S e B63S (canais e 9 definições).
- **Palavra-passe de programação**: já não impede a leitura nem a escrita nos Radtel RT-13, RT-830, RT-850, RT-69 GPS, RT-4D, RT-6D, RT-1000 Pro, no Bajeton DM-5000 e na família Baofeng BF-T17 / BF-T18 / GT-18; a palavra-passe fica como está.
- **Baofeng UV-5R5**: agora está na lista de modelos, no separador UV-5R.

### Notas
- A correção da escrita após a cópia de segurança foi testada com rádios simulados, ainda não num rádio real.
- Nenhum dos 8 modelos Retevis foi testado num rádio real: primeiro só a leitura. Os B3S e B63S respondem como um Baofeng UV-5R: o separador tem de ser escolhido à mão.

## IU0VYT Flash 4.47.0

### Novidades
- **Retevis, 24 modelos novos obtidos a partir dos programas do fabricante**: B3B, B63B, RT22P, RT622P, RB666, RB666P (mesma memória de canais da nova versão do H777); RB45, RB645, RB47; B3H, B63H, RB647, RT68H, RT668H, NR10, NR610, RB66S, RB666S, RT68B, RT668B, RB669 (família do T18); RB65, RB66, RB66P (uma frequência e um tom por canal). A ligação, a leitura e a escrita foram reescritas de raiz e verificadas com os ficheiros de dados de fábrica dos programas. Os RB66 e RB66P, e os RB669, RT68H e RT668H, respondem com o mesmo código: a ficha certa tem de ser escolhida à mão.
- **Definições dos 24 modelos Retevis**: 241 itens ao todo (squelch, tempo máximo de transmissão, VOX, pesquisa, guia de voz, poupança de bateria, bip, teclas laterais…). Só são oferecidos os itens que o programa do modelo mostra; os valores dos 24 ficheiros de fábrica são todos opções admitidas.
- **Palavra-passe de programação**: nos 24 modelos Retevis e na nova versão do Retevis H777 não impede a leitura nem a escrita, como no CHIRP (o programa do fabricante, pelo contrário, para se a palavra-passe não for a escrita pelo utilizador). É um item das definições, em claro: pode ser vista, alterada e retirada. O comprimento e os caracteres são os do programa do fabricante: 6 caracteres (3 nos RB45, RB645, RB47 e RB66; 4 no RB66P), algarismos e letras (só algarismos nos RB65 e RB66). Nos B3H, B63H, RB45, RB645, RB66 e RB666, cujo programa não mostra a caixa da palavra-passe, um aviso lembra-o.
- **Definições para rádios que só tinham os canais**: família AnyTone (AT-D868UV, AT-D878UV, AT-D878UV II Plus, BTECH DMR-6X2 e DMR-6X2 PRO: 27 itens, a partir das descrições da memória do qdmr e do dmrconfig); TYT MD-UV380, MD-UV390, MD-2017 e MD-9600, Retevis RT3S e RT82 (os itens do Baofeng DM-1701); Radtel RT-880 e RT-950 Pro com o firmware nicFW880 / nicFW950 (17 itens, a partir da documentação do autor); TID TD-UV68 (os itens do TD-H8); Radtel RT-890 com o firmware M7OCM (53 itens).
- **Versões de teste**: uma cópia com um número mais alto do que a última versão estável publicada mostra uma barra de aviso («Versão de teste (beta testing)…») e, só ela, propõe a versão de teste seguinte, sempre descarregada do GitHub. Quem usa a versão estável não vê as versões de teste.

### Notas
- Nenhum dos 24 rádios Retevis foi testado em equipamento real, nem os canais nem as definições: primeiro só a leitura, depois uma única definição inofensiva. Se o rádio responder de forma inesperada, a leitura para com uma mensagem e nada é escrito no rádio.
- Com uma palavra-passe de programação já presente o programa tenta ler e escrever na mesma, como o CHIRP: não foi testado num rádio real.
- Os RB66 e RB66P, e os RB669, RT68H e RT668H, respondem com o mesmo código: a ficha certa tem de ser escolhida à mão.
