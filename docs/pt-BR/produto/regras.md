[English](../../product/rules.md)

# Regras de negócio

Cada regra tem um ID (RN-xx) para que as histórias, os testes e o código apontem para ela.
A tabela enuncia cada regra em uma frase.
A seção logo abaixo diz o que o produto garante, quem ele protege e como o usuário percebe.
Como o código faz isso está nos [docs de arquitetura](../../architecture/README.md); os testes que provam estão listados em [Testes](../../testing.md).

| ID | Regra | Detalhes |
| --- | --- | --- |
| RN-01 | **Trava da ficha.** O jogador edita a própria ficha até o início da primeira sessão da campanha. Depois disso, só o mestre e o sistema a alteram, salvo as duas configurações das Palavras de Interrupção ([RN-31](#rn-31-reações-e-a-janela-de-reação)) e a exceção da subida de nível, que deixa o dono acrescentar o que o próximo nível dá e trocar uma magia conhecida e uma invocação de Bruxo por outra, e as outras que o detalhe nomeia ([detalhes](#rn-01-trava-da-ficha)). Um personagem criado depois continua editável até o início da próxima sessão. | [Detalhes](#rn-01-trava-da-ficha) |
| RN-02 | **PV e espaços de magia.** Durante a sessão, o sistema controla PV e espaços de magia a partir das ações: dano, cura, magia conjurada, descanso. O mestre pode corrigi-los à mão a qualquer momento da sessão e tem a palavra final. | [Detalhes](#rn-02-pv-e-espaços-de-magia) |
| RN-03 | **Um personagem, uma campanha.** O personagem de um jogador fica em uma campanha. Dentro da campanha, o jogador tem um personagem vivo por vez. Um personagem morto não é apagado: fica no sistema, como base para outro personagem do jogador ou como NPC do mestre em outra campanha (RN-04). | [Detalhes](#rn-03-um-personagem-uma-campanha) |
| RN-04 | **NPCs reutilizáveis.** O mestre usa os próprios personagens em quantas campanhas quiser, inclusive um personagem de jogador morto (RN-03). | [Detalhes](#rn-04-npcs-reutilizáveis) |
| RN-05 | **Papéis por campanha.** Um usuário pode ser mestre em uma campanha e jogador em outra. | [Detalhes](#rn-05-papéis-por-campanha) |
| RN-06 | **Aviso de início da sessão.** Quando o mestre inicia a sessão, os membros recebem um aviso no app, para quem estiver com o app aberto. O link da sessão exige que a pessoa esteja logada e abre a sessão só para membros. | [Detalhes](#rn-06-aviso-de-início-da-sessão) |
| RN-07 | **Convite não é o link da sessão.** O convite adiciona alguém à campanha; o link da sessão só leva um membro até ela. O mestre escolhe quantos usos o convite tem e quanto tempo dura, e pode revogá-lo a qualquer momento. | [Detalhes](#rn-07-convite-não-é-link-da-sessão) |
| RN-08 | **Formato da importação.** O jogador ou o mestre escolhe o formato: a ficha do D&D Beyond ou a ficha em português, ambas em PDF preenchível. Não há importação de DOCX. | [Detalhes](#rn-08-formato-da-importação) |
| RN-09 | **Modo de XP.** Cada campanha dá XP por inimigos derrotados, por ouro ou por marcos. Nos dois primeiros modos, o mestre também dá XP quando quiser. | [Detalhes](#rn-09-modo-de-xp) |
| RN-10 | **Mapa sem spoiler.** O jogador recebe só o que o personagem dele pode saber: os pontos de interesse que o grupo descobriu, e nada do que o mestre escondeu. | [Detalhes](#rn-10-mapa-sem-spoiler) |
| RN-11 | **Notas do mestre.** Só o mestre lê e edita as notas do mestre. | [Detalhes](#rn-11-notas-do-mestre) |
| RN-12 | **Subir de nível.** O jogador sobe de nível pela edição guiada da ficha que a RN-01 permite enquanto o personagem "Pode subir de nível" ([MR-040](historias.md#mr-040-subir-de-nível-pela-ficha)). | [Detalhes](#rn-12-subir-de-nível) |
| RN-13 | **Mais de um mestre.** Uma campanha pode ter mais de um mestre, e um mestre pode passar a campanha para outro. | [Detalhes](#rn-13-mais-de-um-mestre) |
| RN-14 | **Criar campanha exige conta de mestre completa.** Qualquer conta pode jogar. Para criar uma campanha, a conta precisa ser de mestre completa, o que hoje só existe com o Google. | [Detalhes](#rn-14-criar-campanha-exige-conta-de-mestre-completa) |
| RN-15 | **Convite com aprovação.** Pelo link do convite, o jogador cria o próprio personagem na hora. O mestre aprova ou recusa esse personagem antes que ele conte para a campanha. | [Detalhes](#rn-15-convite-com-aprovação) |
| RN-16 | **Exclusão de conta e inatividade.** Quando um jogador exclui a conta, os personagens dele continuam ligados ao mestre da campanha e não são apagados. | [Detalhes](#rn-16-exclusão-de-conta-e-inatividade) |
| RN-17 | **Login do jogador sem Google.** O jogador entra com um login anônimo, sem e-mail nem nome real: o apelido do mestre junto com o apelido do jogador identifica a conta. | [Detalhes](#rn-17-login-do-jogador-sem-google) |
| RN-18 | **Dados físicos ou do app.** O mestre escolhe se a campanha deixa os jogadores escolherem os dados. Se deixa, cada jogador escolhe entre rolar no app ou rolar o dado físico e digitar o resultado. | [Detalhes](#rn-18-dados-físicos-ou-do-app) |
| RN-19 | **Iniciativa.** Numa batalha com vários NPCs iguais, cada um rola a própria iniciativa; o grupo não rola junto. | [Detalhes](#rn-19-iniciativa) |
| RN-20 | **O que o jogador vê dos inimigos no combate.** Os jogadores não veem os PV dos inimigos como número. Veem uma palavra: "Ileso", "Ferido", "Muito ferido" ou "Derrotado". | [Detalhes](#rn-20-o-que-o-jogador-vê-dos-inimigos-no-combate) |
| RN-21 | **Movimento na grade.** Na grade do mapa, cada quadrado tem 1,5 m e o movimento é um **círculo**: a distância entre dois quadrados é a linha reta entre os centros, e o que um combatente alcança é o círculo do movimento que lhe resta. Um cavaleiro monta e desmonta por metade do deslocamento, e uma montaria tirada de baixo dele pode derrubá-lo (teste de Destreza CD 10). | [Detalhes](#rn-21-movimento-na-grade) |
| RN-22 | **Condições e concentração.** O app marca condições (derrubado, envenenado...) e concentração, e avisa: quando um personagem concentrado sofre dano, o jogo pede ao dono dele o teste de resistência de concentração (RN-31). | [Detalhes](#rn-22-condições-e-concentração) |
| RN-23 | **Conteúdo da mesa.** O mestre cadastra classes, subclasses, raças, sub-raças, antecedentes, magias, talentos, opções, características de classe, armas e criaturas que valem só na campanha dele, ao lado do SRD 5.1. Os membros leem o conteúdo da campanha, menos as criaturas; só o mestre escreve. | [Detalhes](#rn-23-conteúdo-da-mesa) |
| RN-24 | **Regras da mesa.** No topo da página "Regras da mesa" fica o **estilo da mesa**: "Tudo no app" (dados no app, combate com mapa, névoa ligada nos mapas novos), "Mesa física" (dados físicos, combate sem mapa por padrão, névoa desligada) ou "Teatro da mente" (cada jogador escolhe os dados, combate sem mapa, sem névoa), e "Personalizado" quando as escolhas não batem com nenhum. | [Detalhes](#rn-24-regras-da-mesa) |
| RN-25 | **A grade e o combate sem grade.** As regras contam em quadrados de 1,5 m em todo mapa (RN-21). Um mapa desenhado com quadrados maiores é calibrado: "cada quadrado deste desenho vale 3 m" faz o app contar quatro quadrados de 1,5 m em cada um, e um alcance de 1,5 m continua sendo o vizinho. Sem mapa, o combate sabe quem está a até 1,5 m de quem, e cada ataque diz a que distância está o alvo. | [Detalhes](#rn-25-a-grade-e-o-combate-sem-grade) |
| RN-26 | **Portas.** Uma porta fechada bloqueia movimento, visão e luz, como uma parede, e conta como parede para cobertura. Quem anda até ela a abre, a menos que esteja trancada; o mestre abre, fecha e tranca qualquer porta, no editor e na sessão. | [Detalhes](#rn-26-portas) |
| RN-27 | **Quebra-cabeças.** O jogador nunca recebe a resposta de um quebra-cabeça: só o estado (as luzes, as rodas, os símbolos, a mensagem cifrada), a pista do mestre, as dicas soltas, quem fez a última jogada (o nome do personagem) e, depois de resolvido, o que aconteceu (o texto que o mestre escreveu em "Ao resolver" ou uma frase genérica). | [Detalhes](#rn-27-quebra-cabeças) |
| RN-28 | **Imagens geradas por IA.** Só o mestre gera e edita, com um limite de imagens por campanha por mês. | [Detalhes](#rn-28-imagens-geradas-por-ia) |
| RN-29 | **Monstros no combate.** Um monstro do bestiário (MR-042) entra no combate como NPC: o jogador vê só a palavra de estado (RN-20), o mestre vê a ficha da criatura do SRD, e ele conta no XP por inimigos pelo nível de desafio (ND). | [Detalhes](#rn-29-monstros-no-combate) |
| RN-30 | **Limites do que uma conta cria.** Uma conta é mestre de no máximo 10 campanhas, o servidor inteiro gera no máximo 100 imagens por dia e mantém no máximo 5 pedidos de imagem vivos ao mesmo tempo (o que está sendo feito e quatro esperando), além das 20 por mês de cada campanha (RN-28). | [Detalhes](#rn-30-limites-do-que-uma-conta-cria) |
| RN-31 | **Reações e a janela de reação.** Uma reação por rodada; quando acontece algo que uma reação pode mudar, o jogo espera o reator, o mestre responde por todo NPC, e o jogador de uma reação de NPC lê só "Esperando o mestre". O teste de resistência de concentração também é uma janela. | [Detalhes](#rn-31-reações-e-a-janela-de-reação) |
| RN-32 | **Conjurar fora do combate.** Um personagem conjura uma magia fora de um combate, sem turno e sem economia de ações: uma magia conjurada em uma ação vale na hora, e uma que leva minutos ou horas (ou um ritual) é concluída pelo mestre quando o tempo de jogo passou. Um ritual não gasta espaço de magia e leva 10 minutos a mais. Uma conjuração interrompida falha e não gasta espaço. | [Detalhes](#rn-32-conjurar-fora-do-combate) |
| RN-33 | **Escolhas de classe e raça.** Uma classe ou uma raça pode pedir que o jogador escolha algo (um Estilo de Luta, uma Ancestralidade Dracônica, Pacto e invocações, Metamagia, um Inimigo Favorito, um terreno, os +1 do Meio-elfo...). Um personagem não é criado com uma escolha em aberto; uma ficha travada que tem uma continua funcionando e a completa depois, e a subida de nível também pede as escolhas que ficaram para trás. | [Detalhes](#rn-33-escolhas-de-classe-e-raça) |
| RN-34 | **Testes de disputa e ações especiais.** Agarrar, empurrar e escapar são disputas de Força (Atletismo) contra Força (Atletismo) ou Destreza (Acrobacia); um empate não muda nada. Agarrar e empurrar chegam até o alcance natural da criatura. Arrastar uma criatura agarrada reduz o deslocamento à metade. Esconder-se compara o total de Furtividade com a Percepção passiva de cada criatura (um empate mantém o escondido notado); Ajudar dá vantagem; um teste em grupo passa quando pelo menos metade passa; uma criatura surpresa não faz nada no primeiro turno. O jogador nunca lê os números de um NPC, a CD de escapar, quem notou um escondido nem o total de outro jogador. | [Detalhes](#rn-34-testes-de-disputa-e-ações-especiais) |
| RN-35 | **Traços de raça e a Queda Lenta do monge em combate.** Um meio-orc levado a 0 PV mas não morto de vez fica com 1 (Relentless Endurance, uma vez por descanso longo, usado pelo app sozinho); o acerto crítico dele com um ataque de arma corpo a corpo rola mais um dado de arma (Savage Attacks); um monge de nível 4 que cai num fosso é perguntado se usa a reação para tirar 5 vezes o nível dele do dano de queda (Queda Lenta); a Fuga Ágil do goblin é Desengajar ou Esconder-se como ação bônus; um halfling cujo d20 mostra 1 (um ataque, ou um teste de perícia ou de resistência que o jogador rola) recebe "Tirou 1: rolar de novo?" antes do resultado, e a nova rolagem vale; num teste de resistência em que o app rola pelo halfling de um jogador na ação de outra pessoa, o app rola o 1 de novo sozinho (Sortudo); um guerreiro que falha num teste de resistência (de um efeito, de concentração ou de morte) recebe "Falhou na salvaguarda. Usar Indomitável para rolar de novo?" e a nova rolagem vale (Indomitável); um ladino de nível 20 cujo ataque erra ou cujo teste de habilidade falha recebe "Errou o ataque. Usar Golpe de Sorte para acertar?" ou "Falhou no teste. Usar Golpe de Sorte para contar o d20 como 20?" (Golpe de Sorte). | [Detalhes](#rn-35-traços-de-raça-e-a-queda-lenta-do-monge-em-combate) |
| RN-36 | **Quem lê uma linha da conversa da cena.** Uma linha é para a mesa toda ou para leitores escolhidos; o mestre sempre lê todas as linhas, pode escolher qualquer conjunto de jogadores, e um jogador escolhe todos ou "só o mestre". Quem não foi escolhido nunca recebe a linha: nem o texto, nem a imagem, nem a existência, nem a contagem, nem um aviso de que foi enviada, numa leitura, no stream, no resumo ou na voz. O mestre fala como narrador ou como um NPC da campanha; um jogador, como o próprio personagem (RN-18) ou fora do personagem. | [Detalhes](#rn-36-quem-lê-uma-linha-da-conversa-da-cena) |
| RN-37 | **Áreas que as magias mantêm no mapa.** Espíritos Guardiões, Raio Lunar, Névoa Mortal, Teia, Área Escorregadia, Constrição, Névoa Obscurecente, Escuridão, Névoa Fétida, Silêncio, Crescer Espinhos, Muralha de Fogo e Esfera Flamejante deixam a área no mapa enquanto duram. Uma criatura faz o teste de resistência da magia quando a área a pega, no máximo uma vez por turno para cada área (Esfera Flamejante pede, além disso, o teste de cada criatura que ela atinge ao rolar). O teste de uma área que só segura quem está nela (Teia), pedido no começo de um turno e que teve resultado (seja quem for que o rolou), é essa vez: sair e voltar no mesmo turno, ou atravessar a área, não pede nada nem interrompe caminhada alguma; um teste fechado sem resultado, inclusive o dispensado, não conta. Espíritos Guardiões, Raio Lunar, Névoa Mortal e Teia pedem o teste de quem entra e de quem começa o turno dentro, e a conjuração não atinge ninguém (Teia põe o efeito nas criaturas dentro na conjuração). Área Escorregadia pede o teste das criaturas dentro na conjuração, de quem entra e de quem termina o turno dentro, nunca no começo do turno. Constrição pede o teste só das criaturas dentro na conjuração. Névoa Fétida pede o teste de quem começa o turno dentro. Crescer Espinhos não pede teste e fere a criatura por cada quadrado que ela percorre, em que é empurrada ou por que é arrastada lá dentro, nunca uma criatura que voa. Todo jogador vê a zona, e o mestre decide quem notou o chão camuflado. Muralha de Fogo pede o teste das criaturas dentro na conjuração e depois fere, sem teste, quem entra nela e quem termina o turno dentro ou a até 3 m do lado que queima. Esfera Flamejante pede o teste de quem termina o turno a até 1,5 m dela e, na hora, de quem ela atinge ao ser rolada com uma ação bônus (até 9 m, parada pelas paredes). Um dano que não pede teste pode ser rolado na hora, no turno de qualquer um. Névoa Obscurecente, Escuridão e Silêncio não pedem teste de ninguém: as duas primeiras (e a Muralha de Fogo) mudam o que se enxerga, num mapa com névoa e, num combate, num mapa sem névoa também, e Silêncio ensurdece, protege de trovão e impede magias verbais. A área acaba com a concentração ou com o tempo, e se move onde a magia permite. A área de um conjurador escondido é só do mestre. | [Detalhes](#rn-37-áreas-que-as-magias-mantêm-no-mapa) |
| RN-38 | **Ações de teste de resistência de uma criatura.** O mestre usa, no turno de um NPC, uma ação dele que pede um teste de resistência (um sopro, um olhar). O app rola o teste de cada alvo contra a CD da ficha, abre o dano que o teste governa (metade se passar, quando a ação diz) e gasta a ação. O jogador lê o resultado de cada alvo e o dano que toma, nunca a CD nem a ficha. | [Detalhe](#rn-38-ações-de-teste-de-resistência-de-uma-criatura) |
| RN-39 | **Condição de um teste falho.** Uma criatura que falha no teste de uma ação recebe a condição que a ação nomeia, a menos que seja imune ou já a tenha. A duração e o teste repetido são anotações para o mestre; o app não conta o tempo. | [Detalhe](#rn-39-condição-de-um-teste-falho) |
| RN-40 | **Efeito extra no acerto de uma criatura.** Um ataque de criatura (de um NPC, da criatura de um personagem ou da forma de fera de um druida) que pede um teste do alvo ao acertar, ou o agarra, oferece o efeito ao mestre depois que o dano caiu, ou, num ataque sem dano, depois que o acerto se confirma, passadas as reações (um Escudo que o impede não deixa nada): "Aplicar" ou "Dispensar". Agarrar dá a condição e faz o atacante segurar o alvo: a disputa de escape é contra a CD de fuga da ficha, que só o mestre lê. Um ataque cujo texto diz algo mais que acontece depois do acerto lembra o mestre disso. O jogador nunca recebe essa oferta nem o lembrete. O empurrão ou o puxão de um ataque próprio de uma criatura da mesa é outra oferta, e o dono da criatura a recebe (RN-35). | [Detalhe](#rn-40-efeito-extra-no-acerto-de-uma-criatura) |
| RN-41 | **Ações sem rolagem.** Uma ação de criatura que não rola nada (um poder que o texto descreve) é usada como lembrete: gasta a ação e escreve uma linha no registro, e o mestre lê o texto do SRD. | [Detalhe](#rn-41-ações-sem-rolagem) |
| RN-42 | **Ataque de monstro com várias partes de dano.** O acerto de um ataque da ficha causa todas as partes de dano da ação (uma espada mais fogo) como um só dano a aplicar, cada parte resistida pelo próprio tipo. | [Detalhe](#rn-42-ataque-de-monstro-com-várias-partes-de-dano) |
| RN-43 | **A Inspiração do mestre.** O mestre concede Inspiração a um personagem de jogador como recompensa; o personagem a tem ou não, nunca mais de uma. Gastá-la dá vantagem numa jogada de ataque, num teste de resistência ou num teste de habilidade do próprio personagem. Nenhum outro jogador lê quem a tem. | [Detalhe](#rn-43-a-inspiração-do-mestre) |
| RN-44 | **Infusões do artífice.** O artífice põe numa peça uma infusão que conhece. O número de infusões em uso é limitado pelo nível na classe, e uma a mais encerra a mais antiga, ou a que o jogador escolher. O dono e o mestre as leem e mudam; nenhum outro jogador as lê. | [Detalhe](#rn-44-infusões-do-artífice) |
| RN-45 | **A decisão do mestre.** Um limite de regra que nenhuma decisão de produto assinada cobre segue o SRD 5.1, a menos que um dos motivos do [detalhe](#rn-45-a-decisão-do-mestre) valha. Onde o SRD 5.1 deixa um resultado ao julgamento do mestre, o app não aplica nada dele e o mestre decide na mesa. | [Detalhe](#rn-45-a-decisão-do-mestre) |
| RN-46 | **O SRD não diz nada.** Onde o SRD 5.1 não dá regra para um caso que o app encontra, o app não acrescenta nenhuma e a mesa decide. | [Detalhe](#rn-46-o-srd-não-diz-nada) |
| RN-47 | **Um registro que o app não guarda.** Onde seguir o SRD 5.1 exige algo de que o app não guarda registro nenhum, o app não aplica nada disso e o mestre aplica na mesa. A lista desses registros é fechada. | [Detalhe](#rn-47-um-registro-que-o-app-não-guarda) |

## RN-01: Trava da ficha

O jogador edita a própria ficha até o início da primeira sessão da campanha.
Depois disso, só o mestre e o sistema a alteram.
Um personagem criado depois (o substituto de um morto, ou o de quem entrou tarde) continua editável até o início da próxima sessão.
Os números que o sistema calcula nunca são editáveis.
As marcas de uma arma (mágica, prateada, adamantina) e os bônus mágicos (+1 a +3) da armadura, do escudo e das armas seguem a mesma regra do equipamento que a ficha leva: o dono as define enquanto a ficha é editável, o mestre sempre, e o dono não pode depois da trava.

- **A história.** A história do personagem (personalidade, aparência, passado, aliados) tem a própria trava: depois que a ficha trava, o jogador só a edita quando o mestre a libera, personagem por personagem, até o início da próxima sessão ou até o mestre travá-la de novo.
- **O que o mestre vê primeiro.** Antes de iniciar uma sessão, o mestre é avisado de quais fichas ainda têm perícias ou magias a escolher, e confirma. A trava não espera por elas.
- **Personagens reservados** ([MR-049](historias.md#mr-049-personagens-reservados-e-links-para-assumir)) não têm jogador para trancar do lado de fora. Eles travam com a primeira sessão que começa depois que um jogador os assume.
- **Recusa.** Uma ficha travada, um personagem morto ou uma história travada recusa a edição do jogador. A tela mostra a ficha só para leitura.
- **Equipar não é editar.** Equipar ou guardar a armadura, o escudo ou uma arma que a ficha já lista não é uma edição da ficha: o dono faz isso depois da trava, quando as regras de combate permitem.
  - Fora de combate é de graça.
  - Em combate, só na vez do dono: a primeira arma sacada ou guardada no turno é grátis, a segunda arma e o escudo gastam a ação, e a armadura é recusada.
  - O mestre equipa e guarda a qualquer momento, sem custo.
- **Preparar magias não é editar.** Uma classe que prepara magias troca a lista preparada depois de um descanso longo (SRD 5.1), e o dono faz isso com a ficha travada.
  - Cada descanso longo dá uma troca; a que não foi usada não se soma à seguinte, e um descanso curto ou um nível ganho não dão nenhuma. Um salvamento a gasta, mesmo com a lista igual.
  - Nunca enquanto o personagem está em um combate.
  - O mestre muda a lista a qualquer momento, sem gastar a troca do dono.
  - Menos magias que o limite é permitido, e os minutos que o SRD pede para preparar não são contados.
  - A concentração numa magia que sai da lista continua, e também uma conjuração já declarada (uma conjuração em andamento, uma magia guardada numa ação preparada, uma conjuração à espera de uma reação ou de um dado). Uma conjuração em andamento, também um ritual, termina como começou enquanto uma classe da ficha ainda puder conjurar a magia, também quando o mestre tira a magia das magias conhecidas ou do grimório nesse meio tempo. Uma conjuração ainda não declarada é recusada.
- **Talentos.** Só o mestre adiciona ou remove um talento no editor da ficha. Os talentos de um jogador vêm da subida de nível guiada, e um salvamento do jogador que os altere é recusado.
- **Configurações de jogo.** As duas configurações das Palavras de Interrupção, o "Perguntar" e a chave "Também nas jogadas de aliados", não são cobertas pela trava da ficha.
  - O dono e o mestre as mudam na ficha travada e em um combate em andamento ([RN-31](#rn-31-reações-e-a-janela-de-reação)).
  - O "Perguntar" fica depois do combate.
  - A chave desliga no fim de cada combate e quando o bardo sai dele.

**A exceção da subida de nível** ([MR-040](historias.md#mr-040-subir-de-nível-pela-ficha)).
Enquanto o personagem "Pode subir de nível" (RN-12), o dono pode editar até uma ficha travada, mas só para acrescentar o que o próximo nível dá.
O servidor monta a ficha nova a partir da guardada e a confere com as regras, então nada além disso pode mudar.

| A subida de nível guiada pode mudar | Nunca muda (o servidor recusa, dizendo o campo) |
| --- | --- |
| Um nível de uma classe que o personagem já tem, ou de uma classe nova (multiclasse) | Nome, raça, antecedente, valores-base |
| O aumento de valor de habilidade, só em um nível que o tem (+2 em uma habilidade ou +1 em duas, nenhuma acima de 20 no valor do próprio personagem (sem o que um item usado dá), ou acima do limite da característica quando uma o aumenta) | Armadura, escudo, armas |
| Os PV do nível (média, dado rolado no app ou dado físico digitado) | As outras classes e tudo que os níveis anteriores já tinham, fora o que uma troca deixa |
| Os truques e magias que a tabela da classe dá, e novas magias preparadas; uma magia conhecida e, para o Bruxo, uma invocação trocadas por outra (abaixo) | Uma ficha que acabaria com um problema que a antiga não tinha (uma magia fora da lista da classe ou acima do nível, preparadas demais) |
| A subclasse, no nível dela, e as opções, perícias e especialização que o novo nível oferece | |

- **Itens e valores.** Um item usado que define um valor (as Manoplas de Poder do Ogro, Força 19) é escrito na ficha separado do valor do próprio personagem: o valor é o maior dos dois, e a subida de nível não muda o do item. Para um item que soma até um máximo (uma pedra Ioun), quem edita escreve o valor com ele, e de novo depois de um aumento.
- **Uma subclasse própria é do mestre.** A subida de nível guiada não aceita uma subclasse escrita à mão: o mestre a escreve no editor da ficha. A própria subida pede a classe nova da multiclasse, o Arcanum Místico do Bruxo, a Maestria de Magias e as Magias Assinatura do Mago, os Segredos Mágicos Adicionais do Colégio do Conhecimento e os inimigos e terrenos favoritos do Patrulheiro.
- **Trocar uma magia conhecida.** Num nível de uma classe que conhece as suas magias (Bardo, Patrulheiro, Feiticeiro, Bruxo), uma magia que o personagem conhece por ela pode ser trocada por outra da lista da classe, ou da lista expandida do patrono, de um nível que a classe conjura no novo nível. No primeiro nível de conjuração da classe não há o que trocar (o do Patrulheiro é o nível 2). A ficha não diz por qual classe uma magia é conhecida: com outra classe que mantém magias conhecidas ou um livro de magias, só uma magia da lista desta classe ou da lista expandida dela pode sair, e ao lado de um livro de magias nenhuma da lista de preparadas da ficha; sem outra, qualquer uma, uma dos Segredos Mágicos inclusive. Magias que vêm de uma característica, de uma raça, do Pacto do Tomo, do Livro de Segredos Antigos ou do Arcanum Místico não são trocadas. As magias da lista de outra classe continuam no número que o próprio nível dá.
- **Trocar uma invocação.** Num nível de Bruxo, uma invocação pode ser trocada por outra cujo pré-requisito o personagem cumpre no novo nível. As escolhas que a invocação abriu (os dois rituais do Livro de Segredos Antigos) vão junto, e uma troca que deixa outra escolha sem o pré-requisito que ela tinha é recusada. Uma ficha que já tem mais opções do que a classe dá pode subir de nível sem passar mais do limite, entrando uma invocação pela que sai. Uma invocação ou uma magia é pega uma vez num nível: as escolhas novas do nível e a troca não podem pegá-la as duas. As duas trocas, a troca de uma escolha pela regra da mesa e a troca de uma opção de característica da mesa podem ser feitas no mesmo nível, uma de cada. A um jogador nunca é oferecido o que a mesa aposentou ou desligou.
- **As magias expandidas de um patrono** (O Ínfero, ou uma subclasse da mesa que marca as magias como expandidas) são magias da própria classe: podem ser aprendidas ou recebidas numa troca, e não contam como de outra classe.
- **Uma ficha guardada que já não passa nas regras de hoje** recebe a recusa que pede ao mestre que corrija a ficha.
- **Um jogador que não pode subir de nível** (o personagem não "Pode subir de nível", é um NPC ou está no nível 20) também é recusado.
- **Uma escolha que o nível não oferece.** A subida de nível de um jogador (a prévia e a subida em si) que envia uma opção, ou a opção que uma troca assume, que o nível não oferece àquele personagem é recusada só com a recusa: nenhuma ficha de depois volta. A prévia do mestre continua como antes.
- **O dado de vida** segue o modo de dados da campanha (RN-18). O dado rolado no app é rolado pelo servidor e guardado para aquele personagem e nível, então pedir de novo devolve o mesmo resultado. Uma campanha que obriga o dado físico recusa o dado do app, e o contrário.
- **O mestre lê toda subida de nível** em "O que mudou".

Veja [Personagens](../../architecture/characters.md) e [Subida de nível](../../architecture/rules-level-up.md).

## RN-02: PV e espaços de magia

Durante a sessão, o sistema controla PV e espaços de magia a partir das ações: dano, cura, magia conjurada, descanso.
O mestre também pode corrigir à mão, a qualquer momento da sessão, PV, PV temporários, espaços de magia (e de pacto), dados de vida e os usos dos recursos de classe e raça: o mestre tem a palavra final.

- **A correção** exige uma sessão aberta, mantém cada valor entre 0 e o máximo dele, e avisa na hora o mestre e o dono do personagem. Reenviar não muda nada. Na Forma Selvagem, ela também define os PV da fera.
- **Quem lê o quê.** O jogador lê só os números do próprio personagem. O mestre lê os de todos.
- **Os valores duram** de uma sessão para a outra. Os máximos vêm da ficha, e um personagem cujos PV nunca foram definidos está com PV cheios, qualquer que passe a ser o máximo.
- **A mão do mestre no combate.** "Dano/Cura" e "Valor exato" valem para o personagem de um jogador como para um NPC, sem resistências. O dano a partir de mais de 0 tem todas as regras de um dano (PV temporários, PV da fera na Forma Selvagem, Relentless Endurance, dano massivo, a queda, a salvaguarda de concentração). Em 0 ele não muda nada: nem falha em salvaguarda contra a morte, nem morte. O valor exato são os PV atuais (os da fera na Forma Selvagem) e deixa os temporários como estão. Os mortos não mudam. Um combate ainda em preparação não pede salvaguarda de concentração. O mestre pode desfazer cada correção sozinha: o que outra abriu continua.
- **A linha de uma correção** dos PV de um personagem por esses controles fica no registro do combate. O mestre e o jogador do personagem leem a mudança e os PV (e a fera, na Forma Selvagem), ou os PV temporários quando a correção mudou só esses; os outros jogadores leem a linha sem os números e sem qual dos dois foi.
- **Dano.** Os PV temporários vão primeiro, e os PV param em 0 (RN-03).
  - Num NPC, num monstro ou numa criatura de um personagem, o dano vale na hora, depois das resistências, vulnerabilidades e imunidades da criatura do SRD dele (imunidade zera, resistência divide por dois arredondando para baixo, vulnerabilidade dobra).
    Uma resistência ou imunidade "a ataques não mágicos" vale para um ataque que não é mágico.
    Ela não vale para uma magia, para o ataque de uma criatura cujas armas são mágicas (o traço Magic Weapons, Angelic Weapons ou Hellish Weapons), nem para dano que não é ataque (uma armadilha, uma zona, um efeito de queimadura).
    A arma de um personagem não é mágica, a menos que a ficha ou uma regra de arma a marque como mágica, prateada ou adamantina, ou que tenha um bônus mágico que vale.
    Os três qualificadores de um bloco de estatísticas (não mágico, exceto prateado, exceto adamantino) são aplicados pelo material da arma.
    Além de uma arma com bônus mágico que vale, só o golpe desarmado dos Golpes de Chi (monge a partir do nível 6, também como monge multiclasse) é mágico sem marca.
    A magia dos Golpes de Chi vale para essas resistências e imunidades e para mais nada: sem bônus de acerto ou de dano, e não vale para uma arma de monge.
    As marcas são escritas pela API da ficha e pelo efeito de regra de arma de uma característica da mesa, que marca as armas que o filtro escolhe e o golpe desarmado.
    As marcas são definidas pela API da ficha e pelas regras de arma; o formulário da ficha não as edita.
    O registro do mestre diz o motivo ("Resistência a perfurante de ataque não mágico nem prateado"). O jogador vê só o dano.
  - Num personagem de jogador, o dano rolado **espera o mestre**, que o aplica ("Aplicar 5 de dano") ou o descarta ("Não aplicar"). O mestre pode aplicar um valor diferente (uma resistência que o app não aplica). O registro guarda os dois números para o mestre, e o jogador vê só o que sofreu.
    O mestre rola, aplica ou descarta esse dano na vez de quem for, também o que ficou de um ataque de oportunidade, de uma ação lendária ou de uma ação preparada.
    O dano de um personagem de jogador que ainda falta rolar, em qualquer alvo, o mestre também pode rolar, seja de quem for a vez; o jogador ainda pode rolar primeiro.
  - O que a própria ficha do personagem protege é aplicado ao dano rolado como passos que o mestre lê, antes de o mestre aplicá-lo: uma raça, um talento ou uma característica da mesa com resistência, imunidade ou vulnerabilidade a tipos de dano (ou, "de ataques não mágicos", a contundente, perfurante e cortante), e a fúria do bárbaro. A imunidade leva a 0, depois a resistência divide por dois (arredondando para baixo), depois a vulnerabilidade dobra; a mesma proteção de duas fontes conta uma vez só. Um ataque de uma ficha ou de um bloco de estatísticas que não é marcado como mágico conta como não mágico.
  - Um item mágico da ficha dá as resistências e imunidades dele, depois de sintonizado quando o item pede sintonia. Um item listado conta como em uso. O passo que diz o nome do item é lido pelo mestre e pelo dono do alvo.
  - Uma ficha imune a uma condição não recebe nenhum dos efeitos que a dão (de uma magia, de um adicional, de uma armadilha, uma agarrada ou um empurrão que derruba); a mudança das condições feita pelo próprio mestre não é bloqueada.
  - A criatura de um personagem tem PV próprios. O dano dela vale na hora, e em 0 ela é dispensada.
  - O dano de uma armadilha segue o mesmo caminho. Fora de um combate, o que espera o mestre sobrevive até ele aplicar ou descartar.
  - A resistência, a imunidade e a vulnerabilidade de um personagem valem contra todo dano do tipo delas, de ataque ou não (uma armadilha, uma zona, um efeito de queimadura, o fogo da Repreensão Infernal), num combate e fora dele.
    O mestre as lê como passos antes de aplicar, e aplicar sem um número dele aplica o que os passos dão; um número que ele digita vale como está.
    O teste de concentração é calculado sobre o dano que de fato entrou.
- **Bônus mágico do equipamento.**
  Uma arma com bônus mágico (+1 a +3) soma o bônus à jogada de ataque e ao dano da sua própria linha, e essa linha é mágica.
  Uma armadura ou um escudo com bônus mágico soma o bônus à classe de armadura.
  O bônus é separado da proficiência e do modificador de habilidade, e fica quando o dano é o da mão secundária, que perde o modificador de habilidade.
  Só vale para uma peça equipada: uma peça guardada não soma nada.
  Um escudo não soma nada enquanto uma arma de duas mãos está equipada, e uma peça que pede sintonização não soma nada até o personagem se sintonizar com ela.
  A ficha lista cada bônus com a origem e diz por que um não soma nada.
  Ela também lista o que um item mágico soma à classe de armadura, aos testes de resistência, à iniciativa, a todas as perícias ou ao dano de uma arma da ficha (as Braçadeiras de arquearia num arco).
  Dois itens diferentes se somam, e duas cópias do mesmo item valem uma vez.
  Duas armas com a mesma chave são uma linha e dividem o bônus.
- **Cargas de itens mágicos (SRD 5.1, "Magic Items": a entrada de cada varinha, cajado, anel e outro item que tem cargas).**
  Um item mágico que tem cargas guarda um número fixo, e a ficha mostra quantas restam.
  O catálogo diz, para cada item assim, quantas cargas ele guarda, se algumas voltam ao amanhecer e quantas, e o que a última carga faz.
  As cargas que voltam ao amanhecer são todas ou dados como 1d6 + 1, como o item diz.
  A última carga pode não fazer nada, perder o item na hora, ou pedir um d20 em que 1 perde o item e 20 devolve algumas cargas nos itens que dizem isso.
  A perda tem três desfechos, como o item diz: ele some (as varinhas e os cajados de fogo, gelo, cura e enxame de insetos), vira um item comum sem magia que fica na ficha como aquilo de que é feito (os cajados de encantamento, de golpe e dos bosques), ou guarda só o bônus de ataque e de dano (o cajado de poder).
  Um item cujas cargas o SRD sorteia (a lâmina da sorte, o ladrão de nove vidas) não tem nenhuma definida quando é novo: o mestre as define, de 0 até o máximo.
  A estatueta das cabras de marfim recupera todas as cargas no sétimo amanhecer depois que a última foi gasta.
  O amanhecer é do mestre: "Amanhecer" dá a vez do amanhecer aos itens de todos os personagens, e o descanso longo faz o mesmo como parte do descanso quando o pedido pede, e por padrão não pede.
  Um descanso curto nunca recarrega itens.
  Num amanhecer, um item que recupera cargas as recebe como a entrada dele diz (todas, ou os dados dele), até o máximo, e um item cheio fica como está.
  O app rola os dados de um amanhecer, também numa mesa de dados físicos, porque o mestre os rola pela mesa.
  O mestre que rolou os dados na mesa corrige as cargas do item à mão, como a ficha permite.
  As estatuetas só contam o amanhecer enquanto não têm nenhuma carga, e recuperam todas no sétimo.
  Uma estatueta com carga sobrando não conta amanhecer.
  Um item perdido nunca recarrega, e um item que espera o d20 da última carga espera a rolagem primeiro.
  Cada item que recuperou cargas fica registrado no histórico da sessão, e só o mestre e o dono o leem.
  Um item que não recarrega (um talismã, um escaravelho) guarda o que sobrou até o mestre corrigir.
  Salvar a ficha nunca muda as cargas, e tirar um item da ficha descarta o que ele gastou.
  Um jogador lê as cargas só dos próprios personagens, e o mestre lê todas.
- **Usar uma poção ou outro consumível (SRD 5.1, "Magic Items": poções e pergaminhos).**
  "Usar" gasta uma unidade de um consumível da ficha: cada entrada é uma unidade, e a entrada sai da ficha enquanto o histórico guarda o uso.
  Uma poção de cura devolve pontos de vida com os dados da sua entrada (2d4 + 2, 4d4 + 4, 8d4 + 8, 10d4 + 20), nunca acima do máximo, e a resposta diz o que foi de fato recuperado.
  Uma poção de resistência dá uma hora de resistência ao tipo de dano dela, contada em tempo de jogo como os outros efeitos fora de combate, e só o dono e o mestre a leem.
  Beber fora de combate não custa turno.
  Em combate, toda poção custa a ação do turno de quem usa, uma que é só texto inclusive.
  Beber custa a ação de quem usa, e dar uma poção a uma criatura a até 1,5 metro (5 pés) custa a ação de quem dá; a poção age então em quem a recebe.
  Ativar uma poção é uma ação, não Usar um Objeto, então a ação extra de Velocidade não a paga.
  Num combate que ainda não começou não há turno: a poção gasta a unidade e nenhuma ação, e a resistência vai para o combatente.
  Curar um druida em forma de fera devolve os pontos de vida da fera, em combate e fora dele.
  Uma criatura com 0 pontos de vida está inconsciente e não age, mas outra criatura pode dar a ela uma poção, que a acorda.
  No registro a mesa lê quem usou qual poção e em quem, e só o mestre e os jogadores dos dois personagens leem os dados e os pontos de vida.
  Uma poção pode ser dada a outro personagem: a entrada de quem dá é a gasta, quem recebe é curado ou resiste, e uma criatura morta, ou com três falhas nos testes de morte, não recebe poção.
  O mestre pode usar ou dar uma poção por qualquer personagem, e por um personagem de jogador num combate em andamento ele fica preso ao mesmo turno, à mesma ação e aos 1,5 metro (5 pés).
  Uma poção não gera o [aviso do mestre](#o-aviso-do-mestre): ela é recusada.
  Uma poção da ficha de um NPC é gasta e registrada como texto, e o mestre conta o que ela fez.
  Um NPC combatente de um combate em andamento não é barrado pelo turno nem pela ação.
  Dada a um personagem de jogador, a poção de um NPC cura ou dá resistência, exceto num combate em andamento, onde é recusada por estar fora de alcance.
  "Dar a…" lista só os personagens que o uso aceitaria.
  Para uma poção num combate em andamento, lista os personagens de jogadores a até 1,5 metro (5 pés) de quem dá, com a palavra de como estão (de pé ou caídos), como a ordem do combate a mostra a todos.
  A lista segue a palavra que cada jogador já lê: uma criatura está caída em 0 PV e de pé acima disso, sejam quais forem os testes contra a morte, e uma morte que o mestre confirmou fica fora.
  A lista do mestre deixa de fora uma criatura com três falhas nos testes de morte, e o uso a recusa sem gastar nada.
  Para essa poção, quem dá e não está no combate recebe os personagens que também não estão nele.
  Para qualquer outro consumível, e fora de combate, lista os outros personagens do grupo que não estão mortos, sem dizer como estão.
  Os pontos de vida do personagem de um jogador não são de outro jogador ler ali.
  Numa mesa de dados físicos o jogador digita as faces dos dados de cura, uma para cada dado.
  O app aplica sozinho só as poções de cura e de resistência, os itens da lista de poções dele.
  Toda poção custa o turno e a ação num combate, as que o app aplica e as que são só texto.
  Uma poção que é só texto é gasta e registrada como texto, e paga a ação.
  Um óleo está na categoria de poções do SRD mas não é poção aqui: aplicá-lo leva um minuto ou dez, então ele é gasto e registrado como texto, sem turno e sem ação, e o mestre decide o tempo.
  Todo outro consumível, um pergaminho por exemplo, é gasto e registrado sem turno e sem ação.
  A resposta mostra o texto dele para a mesa aplicar, e o mestre decide o tempo dele.
  Um pergaminho de magia não é conjurado.
  O "Desfazer última ação" do mestre desfaz o uso feito num combate em andamento: a unidade volta ao lugar dela na ficha de onde saiu, também quando foi dada a outro, e voltam a ação, os pontos de vida, os testes contra a morte e o efeito, o que foi substituído também.
  Um pergaminho, um óleo ou um item só de texto devolve a unidade (e a ação, quando é uma poção).
  A unidade não entra de novo quando a ficha tem uma entrada com o mesmo id e a mesma chave; uma cópia posta de volta à mão com um id novo não conta, então a ficha fica com as duas.
  Ela volta sintonizada como estava.
  Um personagem excluído depois do uso não recebe nada em ficha, e o resto é desfeito.
  Um uso fora de um combate, ou num combate que não começou, não tem desfazer.
- **Munição (SRD 5.1, "Weapons": a propriedade de munição).**
  Flechas, virotes, balas de funda e dardos de zarabatana são contados na ficha, um número para cada tipo.
  O dono define a quantidade enquanto a ficha está aberta para edição, e o mestre a qualquer momento.
  Um tipo para o qual o personagem não tem contagem não é contado: o tiro não gasta nada até o dono ou o mestre definir uma quantidade.
  Um tipo contado em 0 recusa o tiro.
  Uma arma com a propriedade recarga dispara uma vez numa ação, numa ação bônus ou numa reação, mesmo com Ataque Extra.
  O Surto de Ação e a ação extra de Velocidade são ações à parte, então cada uma permite um tiro a mais.
  Uma arma arremessada, um golpe improvisado e a infusão Disparo Repetido não têm esse limite.
  O mestre é avisado de um tiro a mais e pode seguir mesmo assim.
  Depois que um combate termina, um minuto procurando no campo de batalha devolve metade, arredondada para baixo, das peças de cada tipo que o personagem disparou nele, uma vez para cada combate.
  Um jogador lê a munição só dos próprios personagens, e o mestre lê toda.
- **Sintonização.**
  Um personagem fica sintonizado com no máximo três itens mágicos ao mesmo tempo, e só um item que a ficha lista como um que pede sintonização pode ser sintonizado.
  Um descanso curto ou longo abre uma janela para cada personagem que ele cobre, e nessa janela o dono sintoniza um item ou encerra uma sintonização; o mestre faz qualquer um dos dois a qualquer hora.
  Alguns itens pedem algo do personagem (uma classe, uma raça, um alinhamento, ser conjurador).
  O app confere as restrições dos itens do SRD; quando a ficha não cumpre uma, ou o app não consegue decidir, só o mestre sintoniza, e o registro do servidor diz quem fez.
  Só uma cópia de um item fica sintonizada de cada vez.
  Salvar a ficha nunca muda quem está sintonizado: um item mágico novo começa sem sintonia.
  A trava da ficha não prende a sintonização, ela prende a lista de itens e o tipo.
  Um personagem que morre continua sintonizado até o mestre encerrar.
  O app não encerra uma sintonização sozinho (distância, outro sintonizado, morte): o mestre encerra à mão.
- **Integridade Corporal do monge da Mão Aberta (nível 6).**
  A ação do próprio monge cura três vezes o nível de monge em pontos de vida, até o máximo.
  Não tem rolagem nem dados para digitar.
  Tem um uso por descanso longo.
  Um personagem multiclasse conta só os níveis de monge.
  Ela é usada num combate, no turno do monge, e não há como usá-la fora de um combate.
  Um monge em 0 PV está caído e não pode usá-la.
  Só o dono e o mestre leem o número no registro.
  O "Desfazer última ação" do mestre devolve os pontos de vida, o uso e a ação.
- **Canalizar Divindade do clérigo.**
  Preservar a Vida (Domínio da Vida) restaura pontos de vida às criaturas a até 9 m que o clérigo nomear, até cinco vezes o nível do clérigo no total, cada uma até no máximo metade do seu máximo.
  Não restaura um morto-vivo nem um constructo.
  O jogador do clérigo só pode nomear as criaturas que ele lê; qualquer outra é recusada como fora do combate.
  Se o clérigo não nomear ninguém, o app divide os pontos entre o lado do clérigo que quem pede lê, quem está mais ferido primeiro.
  Expulsar Mortos-Vivos faz cada morto-vivo a até 9 m que possa ver ou ouvir o clérigo fazer um teste de resistência de Sabedoria contra a CD do clérigo, e os que falham ficam expulsos por um minuto.
  A criatura expulsa leva o efeito "Expulso".
  O mestre lê cada teste e quem foi expulso, no registro e na resposta.
  O jogador do clérigo lê os testes dos mortos-vivos que pode ler.
  Num mapa com névoa, depois, o jogador lê só os que viu na ação e que o mestre não tinha escondido nem então nem desde então.
  O resultado de Preservar a Vida lista cada criatura restaurada que quem lê pode ler, com o valor pedido e o restaurado.
  Os pontos de vida depois vão só a quem lê os números daquela criatura, o mestre e o jogador que a controla.
  As duas gastam a ação e um uso.
- **Magias e recursos.** Uma magia gasta o espaço (ou o espaço de pacto) quando é conjurada, e um reenvio não gasta duas vezes. Uma magia de cura cura na hora, até o máximo, e levanta quem estava em 0. Os usos de classe e raça (Retomar o Fôlego, Surto de Ação, Fúria...) também são contados. Um recurso sem limite mostra "ilimitado".
- **O "Desfazer última ação" do mestre** desfaz a última ação; cada desfazer também fica registrado.
  O jogador que tem uma rolagem ou uma magia desfeita com a folha aberta, ou o turno desfeito, é avisado, com o que voltou; quem não perdeu a vez não lê nada.
  Lacuna conhecida: o que voltou depois de um ataque ou uma magia desfeitos não nomeia o uso de uma característica de classe.
  Marcar cobertura, esconder ou mostrar uma criatura e "Ajustar" um personagem não fecham o "Desfazer": ele volta a ação anterior e deixa o que o mestre mudou.
  Se o "Ajustar" mudou pontos de vida que a ação também mudou, o "Desfazer" é recusado.
  Ele também é recusado quando o mestre ajustou, depois da ação, um personagem que ela envolve, mesmo que o ajuste seja de outra coisa: o mestre segue à mão.
  Um "Ajustar" que encerra os efeitos de uma concentração fecha o "Desfazer".
  O fim de um turno, ou da parte de um integrante, também é um passo, mesmo quando foi o jogador que encerrou: até alguém agir, "Desfazer" devolve tudo o que o fim e o começo do turno seguinte mudaram no combate ([os casos](../../architecture/play/undo.md#the-end-of-a-turn)).
  O aviso de uma correção de iniciativa volta junto com o turno que o encerrou.
  Se aquele fim começou uma rodada nova, a ordem, cada total de iniciativa, cada correção que ainda esperava e o aviso dela voltam como estavam.
  Um dano que o mestre passou por cima ao encerrar o turno continua descartado, e é o próximo passo.
  Uma pergunta respondida que tem um "Desfazer" próprio volta antes.
  Uma ação que faz o turno passar volta junto com o turno.
  Remover um combatente de um combate em andamento tem o seu: ele devolve quem saiu como estava (RN-22).
  O que não tem um "Desfazer" próprio fecha o desfazer, também quando faz o turno passar.
  Uma fúria encerrada por um dano ou pela mão do mestre volta com o desfazer dele, menos a de um Frenesi.
  "Deixar passar" no Escudo Arcano, no Aparar ou na Repreensão Infernal, e o "Sem reação" do mestre num acerto, é um passo próprio, respondido pelo jogador ou pelo mestre por ele: o primeiro "Desfazer" abre a pergunta de novo, e o segundo desfaz o ataque ou o dano que veio antes.
  Quando deixar passar faz seguir uma ação que esperava a resposta (uma magia, um ataque, um teste ou uma rolagem de dano), e numa queda ou numa desmontagem, não há o que desfazer.
  O "Sem reação" do mestre na rolagem de um ataque é a exceção: o "Desfazer" volta o ataque que ele deixou seguir.
  Com "Sempre", uma magia cuja conjuração esperou o "Sem reação" do mestre não volta: depois da pergunta sobre o acerto dela, só o primeiro "Desfazer" é oferecido.
  Uma Repreensão Infernal usada se desfaz em dois passos quando o teste de resistência do agressor é do mestre: o primeiro "Desfazer" tira o fogo e o teste espera de novo; o segundo devolve o que a conjuração gastou e a reação, e a pergunta volta ao começo.
  Um fogo que foi digitado é mais um passo antes desses: o primeiro "Desfazer" faz ele voltar a esperar.
  Quando o app rola o teste na hora, um "Desfazer" só volta tudo.
  Depois de usar Contramágica ou Palavras de Interrupção, o "Desfazer" não oferece nada anterior.
  A resposta sobre a Resistência Lendária numa magia que esperava por ela não é um passo: o "Desfazer" passa por ela.
  A resposta ao teste de resistência de um efeito, rolado ou dispensado, é um passo próprio: o "Desfazer" abre a pergunta de novo, desfaz o que a resposta fez (o efeito que acabou ou entrou, o turno que passou) e devolve o que a rolagem gastou (também a Inspiração e um uso de Resistência Lendária).
  A resposta a um teste de concentração, rolada ou "Manter", é um passo próprio: o "Desfazer" abre a pergunta de novo, e o seguinte desfaz a mudança anterior à resposta, que é a que pediu o teste quando nada veio no meio.
  Ele devolve o que a falha encerrou e o que a rolagem gastou: a Inspiração, o dado guardado, Indomável, um dado de manobra, uma nova rolagem com usos, a Resistência Lendária e o dado de Resistência.

**Descansos** (SRD 5.1, "Resting").
O mestre faz um descanso curto ou longo pela mesa, depois de uma confirmação que lista o que volta para cada personagem.

| Descanso | O que volta |
| --- | --- |
| Curto | Os recursos que recarregam em um descanso curto ou longo, e os espaços de pacto do bruxo. Cada jogador gasta dados de vida um de cada vez, rolados no app ou digitados de um dado real (RN-18), e cura a rolagem mais o modificador de Constituição. Os dados de vida só se gastam ao fim de um descanso curto, até um combate começar (um combate em preparação não o encerra), e não com os PV no máximo; a chamada do próprio mestre segue o mesmo limite, e ele corrige PV e dados de vida à mão. |
| Longo | Todo recurso que não recarrega ao amanhecer ou nunca recarrega, todos os espaços de magia, todos os PV e metade do total de dados de vida (pelo menos um). Os PV temporários acabam. Um personagem em 0 PV quando o descanso é feito não ganha nada: o nível de exaustão dele também fica. |

- O descanso longo também pode ser o amanhecer dos itens mágicos: quando o pedido pede, os itens que recarregam ao amanhecer recarregam no mesmo passo, e um descanso enviado duas vezes recarrega uma vez.
  O pedido não pede por padrão, e isso não significa nada num descanso curto.
- O app não conta horas: o mestre é avisado quando a sessão já teve um descanso longo. Um descanso é recusado enquanto um combate está em andamento.
- Os dados de vida são guardados por tamanho de dado (SRD, "Multiclassing").
- **Recuperação Arcana** (Mago): uma vez por descanso longo, depois de um descanso curto, o jogador escolhe espaços gastos cujo nível combinado seja no máximo metade do nível de mago, arredondado para cima, nenhum de nível 6 ou maior. Só conta o nível de mago, e nunca os espaços de pacto. A folha do descanso curto tem uma seção "Recuperação Arcana", e depois ela diz "Recuperação Arcana: usada; volta no descanso longo." Uma recusa não muda nada.
- **Recuperação Natural** (Druida, Círculo da Terra): a mesma recuperação com metade do nível de druida, arredondado para cima. Só conta o nível de druida, e nunca os espaços de pacto. Um druida de outro círculo não a tem. A folha do descanso curto tem uma seção "Recuperação Natural", e depois ela diz "Recuperação Natural: usada; volta no descanso longo." Uma recusa não muda nada.
- **Cura pelas Mãos, Conjuração Flexível e Metamagia.** A Cura pelas Mãos gasta pontos num toque, ou 5 pontos para curar um veneno ou uma doença; num morto-vivo ou num construto os pontos são gastos e a resposta diz só que nada aconteceu, então o jogador não aprende nada sobre o tipo dele (RN-10). A Conjuração Flexível transforma pontos em um espaço de nível 1 a 5 que um descanso longo tira, e um espaço de volta em pontos. A folha de conjuração oferece só as opções de Metamagia que o personagem conhece, com o custo, e uma desabilitada diz por quê.
  Com a Magia Distante escolhida, a lista de alvos usa o alcance dobrado, e um alvo além dele diz isso.
- **Magias de vida e tipo de criatura.** Curar Ferimentos, Palavra Curativa, Curar Ferimentos em Massa, Palavra Curativa em Massa, Oração Curativa, Cura Completa e Cura Completa em Massa não curam morto-vivo nem construto, e Estabilizar não estabiliza nenhum.
  Malogro não causa dano a morto-vivo nem a construto.
  Comando não faz nada a um morto-vivo; um construto ainda obedece.
  O espaço de magia é gasto.
  Uma criatura planta resiste a Malogro com desvantagem e sofre o máximo que seus dados dão.
  O jogador lê só que a magia não teve efeito ("Sem efeito") e não aprende nada sobre o tipo da criatura (RN-10).
  O mestre lê o porquê.
- **Inspiração de Bardo.** Uma ação bônus, um dado de cada vez, para outra criatura a até 18 m que possa ouvir. O dado dura 10 minutos de **tempo de jogo**, que só anda quando o mestre o move, uma conjuração leva tempo ou acontece um descanso. Quem o tem decide depois do d20 e antes do resultado: "Usar a Inspiração de Bardo (d8)?". Fora de um combate o bardo a dá pelo painel da sessão ("Inspiração de Bardo", "Dar a …"). Quando um combate leva quem tem o dado, o dado vai junto e volta quando o combate termina.
- **Ajuda** aumenta o máximo e o atual de PV de cada alvo em 5 (e mais 5 por nível do espaço acima do 2º) até o mestre encerrar ("Encerrar Ajuda"). Um descanso longo a encerra para o personagem de um jogador, um descanso curto não. Duas Ajudas não se somam. Quando acaba, os PV perdem só o que passa do novo máximo, então ninguém que ainda tinha PV cai a 0 por causa disso. O máximo da própria ficha aparece ("máximo 38 da ficha"), e o registro diz "A Ajuda de Sálvia acabou".
- **Escudo Arcano** aparece como "CA 18" com a soma "13 + 5" e o rótulo "Escudo Arcano +5 até a sua vez" para o jogador, e como "CA 13 + 5" na ordem do mestre. Ele acaba quando o turno do conjurador começa. Só o mestre e o conjurador leem "O Escudo Arcano de X acabou", porque a magia pode ter respondido a um ataque de uma criatura escondida (RN-10).

Veja [Ataques e dano](../../architecture/play/attacks-and-damage.md), [Descansos e recursos](../../architecture/play/rests-and-resources.md) e [Efeitos duradouros](../../architecture/play/lasting-effects.md).

## RN-03: Um personagem, uma campanha

O personagem de um jogador fica em uma campanha.
Dentro da campanha, o jogador tem um personagem vivo por vez, e só cria um novo quando o atual morre.
Um personagem morto não é apagado: fica no sistema, como base para outro personagem do jogador ou como NPC do mestre em outra campanha (RN-04).
Para jogar outra campanha, ao mesmo tempo ou numa continuação anos depois, o jogador faz uma cópia ([MR-021](historias.md#mr-021-copiar-personagem), ainda não construída).

- **Um segundo personagem vivo é recusado**, e a recusa diz qual é o vivo. Assumir um personagem reservado por um link ([MR-049](historias.md#mr-049-personagens-reservados-e-links-para-assumir)) também conta, e uma pessoa cujo único personagem está morto pode assumir. Um personagem reservado não tem jogador, então não conta contra ninguém.
- **Testes contra a morte.** Um personagem em 0 PV está "Caído". No começo do turno dele, ele rola um teste de resistência contra a morte, no app ou digitado (RN-18): 10 ou mais é um sucesso, menos é uma falha, um 1 natural são duas falhas, um 20 natural volta com 1 PV. O teste contra a morte é um teste de resistência: o que dá vantagem ou desvantagem em todos os testes de resistência (a exaustão 3, por exemplo) vale para ele, e o que depende de um atributo não vale. Com vantagem ou desvantagem, são rolados ou digitados dois d20, e o 1 e o 20 naturais são lidos no dado que conta. Um teste que espera a resposta do jogador diz como rolou pelos dados sorteados, mesmo que algo mude nesse meio tempo; só o jogador do personagem e o mestre leem como ele rola e por quê. Três sucessos o deixam estável ("Estável"). Dano enquanto caído conta uma falha (duas num acerto crítico). Os PV temporários levam o dano primeiro, também em 0 PV: a falha no teste contra a morte conta o que passou dos PV temporários, então um golpe que eles absorvem inteiro não conta nenhuma e deixa estável quem está estável. Um personagem em 0 PV, estável ou morrendo, está inconsciente (SRD 5.1), dentro e fora de um combate. Num combate ele também fica Derrubado, quando cai ou quando entra nele com 0 PV, e continua assim depois de uma cura até se levantar (RN-22). Os ataques contra ele têm vantagem, os de armadilha também, e um acerto a até 1,5 m é crítico, ou seja, duas falhas; com o Derrubado, um ataque de arma ou de magia de mais de 1,5 m tem vantagem e desvantagem, que se anulam numa jogada normal; para ataques de arma e de magia, o modo sugerido que quem ataca lê ("Como rolar o d20") já diz isso. Ele falha sem dado nos testes de resistência de Força e de Destreza de uma magia, de uma armadilha, do efeito extra de um ataque, de uma zona, de uma cena e de um teste de grupo, e o dano cai como em qualquer teste falho. O mesmo vale para uma criatura Paralisada, Petrificada ou Atordoada (e para a Inconsciente por outro motivo). Qualquer cura zera as contagens. As contagens ficam com o personagem enquanto ele está com 0 PV, de um combate para o outro: quem está estável entra estável, e quem tem três falhas entra morrendo, para o mestre confirmar. Qualquer PV recuperado, dentro ou fora de um combate, acaba com elas: acima de 0 PV elas não significam nada, uma nova queda começa em 0 e 0, e três falhas só valem como morte em 0 PV (ou no nível 6 de exaustão). O turno não termina até a rolagem ser feita, nem para o mestre: quando o jogador não está, o mestre rola pelo personagem, no app ou digitando o resultado, e só então encerra o turno. Fora do combate o app não rola testes contra a morte. Fora do combate também, um personagem com três falhas está morto para qualquer cura: magia de cura, Ajuda, qualquer item dado ao personagem, Estabilizar e dado de vida são recusados como num combate ("TARGET_DEAD") e não gastam nada, e um descanso da mesa não dá nada a ele e segue para os outros. Estabilizar deixa estável quem tem menos falhas, também no combate em que ele está. A correção de PV pelo mestre nunca é recusada.
- **Morte instantânea** (SRD 5.1). Um dano que deixa o máximo de PV ou mais depois de chegar a 0 (em 0 PV, tudo o que passou dos PV temporários) mata na hora, num golpe de quem está acima de 0, em 0 PV e através da forma de fera de um druida: o personagem fica em 0 PV com três falhas e nenhum sucesso, e o mestre confirma a morte. O bônus de Ajuda e a exaustão contam no máximo. A regra vale para um dano aplicado num combate: o dano de uma armadilha que espera fora do combate deixa o personagem em 0 PV sem falha, mesmo quando é aplicado com um combate em andamento. Antes de aplicar, só o mestre lê a partir de quanto o dano mata.
- **Três falhas não matam sozinhas.** O mestre vê "Morrendo · 3 falhas" e a pergunta "Confirmar a morte" / "Ainda não". Os jogadores continuam lendo "Caída" e as contagens, que são públicas: o app nunca diz que alguém morreu antes do mestre. A confirmação não pode ser desfeita com "Desfazer".
- **Um personagem morto não recebe cura** (num combate, uma magia de cura, Estabilizar, uma cura pelas Mãos, Preservar a Vida, uma poção ou uma característica da mesa que cura, dirigidas a um, são recusadas antes de gastar qualquer coisa, e Preservar a Vida não reparte pontos com ele; uma cura já a caminho quando o alvo morre, uma rolagem de cura ou a cura do Toque Vampírico, não cura nada), e o jogador dele continua lendo o combate.
- **Reviver (o mestre).** Um personagem morto pode voltar a viver com 1 PV e nenhum teste contra a morte contado, mantendo o estado que tinha antes (rascunho ou travado). Não gasta nada e não tem limite de tempo. É recusado enquanto o jogador tem outro personagem vivo. Num combate em andamento o personagem mantém o lugar dele na ordem, e o registro diz "O mestre reviveu <nome>".
- **Revivificar** ("Revivificar", SRD 5.1: 3º nível, toque, diamantes que valem 300 po) devolve com 1 PV uma criatura que morreu no último minuto, mas não uma que morreu de velhice ou perdeu uma parte do corpo. Num combate o app conta o minuto como 10 rodadas a partir da rodada da morte. Fora do combate o mestre responde se foi há menos de um minuto. Uma Contramágica responde a ela como a qualquer conjuração (RN-31), e um Revivificar anulado ainda gasta o espaço e a ação. A lista de um jogador tem só as criaturas que a magia alcança agora, e nenhuma recusa diz por que outra está faltando (RN-10). O interruptor do mestre "Revivificar não funciona nesta morte" tira uma criatura da lista.
- **Na tela**, o turno de quem está caído diz "Brisa está caída", com as marcas e "Rolar teste contra a morte".

Veja [Morte e reviver](../../architecture/play/death-and-revival.md).

## RN-04: NPCs reutilizáveis

O mestre usa os próprios personagens em quantas campanhas quiser.
Isso inclui um personagem de jogador morto (RN-03), que o mestre pode reaproveitar como NPC em outra campanha.

Um NPC é um modelo: os PV e a posição dele vivem no combatente de cada combate, então um combate em uma campanha nunca muda o NPC nas outras.
Um NPC pertence ao mestre que o criou, e os jogadores nem veem nem criam NPCs.
Usar o mesmo NPC em outras campanhas é a [MR-022](historias.md#mr-022-reutilizar-npcs).

## RN-05: Papéis por campanha

Um usuário pode ser mestre em uma campanha e jogador em outra.
O papel pertence à participação em uma campanha, não ao usuário.

## RN-06: Aviso de início da sessão

Quando o mestre inicia a sessão, os membros recebem um aviso no app, para quem estiver com o app aberto.
O link da sessão exige que a pessoa esteja logada (com o Google; a RN-17 não está construída) e abre a sessão só para membros.

- O aviso aparece sob a barra do app, com um link "Ao vivo" na barra. O app procura sessões abertas a cada 30 segundos enquanto a aba está visível. Não há notificação push com o app fechado.
- Na página da campanha não há aviso: a faixa da sessão é o anúncio. A faixa de um jogador mostra "Entrar na sessão" quando uma sessão começa e o tira quando ela termina, sem recarregar.
- Quem não é membro, inclusive um membro pendente, não consegue abrir a página da sessão. Vê "peça um convite ao mestre".

## RN-07: Convite não é link da sessão

O convite adiciona alguém à campanha; o link da sessão só leva um membro até ela.
O mestre escolhe quantos usos o convite tem e quanto tempo dura, e pode revogá-lo a qualquer momento.

- Os padrões são 1 uso e 7 dias. O mestre escolhe de 1 a 20 usos e de 5 minutos a 30 dias.
- O link da sessão não carrega segredo. A participação é conferida a cada chamada, e no stream ao vivo de novo a cada 60 segundos.

## RN-08: Formato da importação

O jogador ou o mestre escolhe o formato: a ficha do D&D Beyond ou a ficha em português, ambas em PDF preenchível.
Não há importação de DOCX.

**Não construída** ([MR-007](historias.md#mr-007-importar-ficha-em-pdf), Depois).
O comportamento pretendido: o importador lê os campos do PDF e mostra o resultado para revisão antes de salvar.

## RN-09: Modo de XP

Cada campanha dá XP por inimigos derrotados, por ouro ou por marcos.
Nos dois primeiros modos, o mestre também dá XP quando quiser.

| Modo | De onde vem o XP | "Pode subir de nível" (RN-12) quando |
| --- | --- | --- |
| Por inimigos | O nível de desafio (ND) dos inimigos derrotados, ou XP que o mestre digita | O XP da ficha alcança o próximo nível |
| Por ouro | 1 XP por peça de ouro, convertido quando o grupo volta à cidade ("Voltar à cidade") | O XP da ficha alcança o próximo nível |
| Por marcos | O mestre marca um marco e escolhe quem sobe de nível. Nenhuma tela mostra um número de XP | Uma marca de marco está acima do nível da ficha |

- **A divisão** é o total dividido pelo número de personagens, arredondado para baixo. O resto se perde de propósito, porque o SRD não diz o que fazer com ele: o app nunca inventa XP, o mestre é avisado de quanto se perdeu, e pode concedê-lo à mão. Uma criatura de ND 0 vale 10 XP na tabela, e o mestre digita 0 para uma que não ataca.
- **Quem recebe.** Um personagem de jogador vivo da campanha. No fim de um combate o mestre vê o XP de cada inimigo derrotado, a soma, quem recebe (por padrão, quem lutou e não morreu) e a divisão escrita ("350 XP ÷ 3 = 116,67, arredondado para baixo. 2 XP se perdem na divisão."). "Dar 116 XP a cada um" dá o prêmio do combate, e "Agora não" deixa "XP do combate ainda não dado"; um combate cujos derrotados não dão XP não deixa essa linha. "Dar XP" funciona a qualquer momento e pede um motivo (até 120 caracteres) e um valor (1 a 1.000.000).
- **O XP de um NPC** vem preenchido a partir do nível de desafio dele, e o mestre pode digitar outro valor ("Usar 50 XP" volta ao da tabela). Só o mestre o lê (RN-20).
- **Desfazer.** O mestre desfaz só o último prêmio. Ele fica no histórico como "Desfeito", e o desfazer tira de volta o que cada ficha ganhou.
- **Histórico.** A campanha inteira lê o histórico (quem deu, quando, por quê, quanto cada um recebeu), e os jogadores são avisados ao vivo quando o XP muda.
- **Mudar o modo** depois que a campanha existe é do mestre. Se já foi dado XP, o app pergunta primeiro e diz quantos prêmios e quanto XP. Nada é convertido: o XP e o histórico ficam, e o novo modo vale dali em diante. Os avisos de subida de nível mudam com o modo, porque são lidos dele.
- **Tesouro.** "Voltar à cidade" converte o ouro dos tesouros que o grupo achou e que ninguém converteu ainda, 1 XP por peça de ouro, uma vez cada, só numa campanha por ouro. Desfazer o último prêmio os libera. Um tesouro gerado ([MR-044](historias.md#mr-044-gerar-tesouro)) conta só o ouro dele (moedas, gemas, objetos de arte); itens mágicos nunca viram XP. Nos outros modos o tesouro só vai para o resumo da sessão. Veja [Tesouro](../../architecture/maps/treasure.md).
- **Marcos planejados.** Numa campanha por marcos, o mestre escreve os marcos de antemão (textos de até 120 caracteres, no máximo 100 por campanha), em qualquer ordem. Quando o grupo chega a um, o mestre o marca e escolhe quem sobe de nível. Um marco é alcançado uma vez, "Dar a mais alguém" o dá a quem ficou de fora, e desfazer a marca o devolve a planejado. "Registrar um marco fora da lista" cobre o que ninguém planejou. Um marco alcançado nunca é editado nem removido. Uma campanha que conta XP recusa tudo isso.
- **Quem vê o quê (RN-20).** Os marcos planejados pertencem ao mestre. O jogador recebe só os alcançados, com o dia, a hora e quem subiu de nível.
- **Telas.** O editor de NPC tem "Nível de desafio (ND)" e "XP ao derrotar". Mudar o ND refaz o XP a partir da tabela. A página da campanha tem "Experiência" para todo membro, e "Desfazer" só para o mestre, com a pergunta no lugar e o foco em "Voltar".

Veja [Progressão](../../architecture/progression.md).

## RN-10: Mapa sem spoiler

O jogador recebe só o que o personagem dele pode saber.
O que o mestre escondeu nunca chega ao dispositivo do jogador: nem em uma resposta, nem em um evento ao vivo, nem em uma imagem.
O servidor deixa as coisas escondidas fora da resposta, nunca em branco: nenhum ID, nenhum nome, nenhuma descrição.
Tudo que o jogador pede e não pode ver é respondido como se não existisse.
O mestre vê tudo, e pode abrir um mapa "como" um personagem para ver exatamente o que aquele jogador recebe.

**Mapas e pontos.**
Um mapa e um ponto nascem escondidos, e o mestre revela e esconde cada um.
O token de um NPC nasce escondido. O token de um personagem de jogador é visível, e o de uma criatura também (a criatura está do lado do grupo). Escolher o mapa atual da sessão o revela.
O jogador vê o mapa revelado e o mapa atual, só com os pontos revelados e os tokens visíveis; um ponto de submapa leva só a um mapa que o jogador também vê.
Enquanto um combate acontece num mapa, nenhum token de NPC está no mapa de um jogador nem na tela da mesa, com ou sem névoa de guerra; o ajuste do próprio token fica como está e volta a valer quando o combate termina.

**Mover tokens fora do combate** ([MR-012](historias.md#mr-012-acompanhar-a-sessão)).
Fora do combate o mestre move o token de qualquer personagem; o jogador move só o próprio, sozinho, e só num mapa em que o mestre ligou "Os jogadores movem os próprios personagens" (desligado por padrão), e só enquanto vê esse token.
O token anda em direção ao quadrado e para antes de uma parede, de uma porta trancada ou de um quadrado marcado "Não dá para passar", sem limite de deslocamento.
Ele também para no primeiro quadrado da área de uma armadilha que dispara ao entrar e que o personagem não conhece, e a armadilha dispara ([MR-035](historias.md#mr-035-armadilhas)).
O mestre é avisado do motivo da parada; o jogador só quando o quadrado no caminho é um que ele vê ou lembra: do contrário a resposta diz apenas que parou, e o jogador nunca descobre o que há ali (um NPC escondido, um quadrado na névoa).
O mestre retirar o interruptor enquanto um jogador se move faz o servidor recusar aquele movimento, e a tela do jogador diz "O mestre voltou a mover os tokens.".

**A cena** ([MR-015](historias.md#mr-015-ações-da-cena-de-rp), [MR-031](historias.md#mr-031-npcs-na-cena)).
O mestre pode esconder um NPC no palco ("Escondida dos jogadores") e uma ação de cena ("Escondida"), ao preparar ou ao vivo.
Um NPC escondido conta para o limite de 4 do palco, mas nenhum jogador o recebe: nem o nome, o retrato ou o lugar no palco, nem na cena aberta, nem em um aviso ao vivo, nem na lista de conjurações ou como alvo.
Uma ação escondida não chega a nenhum jogador: nem o nome, a CD, as tentativas ou as rolagens, e a rolagem de um jogador nela é recusada exatamente como a de uma ação que não existe.
Esconder e mostrar dão aos jogadores o mesmo aviso de qualquer mudança da cena, então o que estava escondido sai da tela deles, ou entra nela, na hora; pôr algo no palco escondido, tirá-lo, ou mudar uma ação que continua escondida avisa só o mestre.
"Dar a fala" a um NPC escondido o mostra: o toque do mestre quer dizer que ele fala agora.
Uma fala que o mestre manda na conversa da cena como um NPC escondido o nomeia para os leitores que ele escolheu e nada mais dele: nem o retrato, nem um lugar no palco; só "Dar a fala" o mostra.
Uma conjuração feita por um NPC ou sobre um NPC, enquanto uma cena está aberta só para alguns, é lida na lista e no registro pelos jogadores que estavam na cena quando ela foi feita (e, na que leva tempo, quando foi concluída), e por ninguém que entrou depois.
A que leva tempo e é concluída sem cena aberta mantém esses jogadores; a concluída com a cena aberta para todos passa a seguir a cena aberta dali em diante, como uma conjuração feita nesse momento.
A conjuração do próprio personagem continua sendo dele, sem o alvo NPC para o jogador que não estava entre eles.

**Quem está na cena** (["Quem está na cena"](historias.md#mr-015-ações-da-cena-de-rp), [MR-015](historias.md#mr-015-ações-da-cena-de-rp)).
Uma cena fica aberta para a mesa toda, inclusive um jogador que entra depois, ou para exatamente os jogadores que o mestre escolhe, e que ele pode mudar enquanto ela está aberta.
Um jogador que está fora não recebe cena nenhuma, exatamente como quando nenhuma está aberta: nem o nome, o ponto, a descrição, as ações, as rolagens, o palco ou os retratos, nem o teste em grupo pedido nela, nem um aviso ao vivo, e uma rolagem dele é recusada como se nenhuma cena estivesse aberta.
Um jogador que entra lê a cena na hora e um jogador que sai a perde na hora, cada um avisado pelo mesmo aviso de qualquer mudança da cena.
Com o interruptor do mestre "Os jogadores podem entrar" ligado, um jogador que está fora lê o nome da cena e que pode entrar, e nada mais, e entrar o faz um dos jogadores dela para o que vem depois (uma imagem mostrada aos jogadores da cena chega a ele; uma mostrada a jogadores escolhidos não).
O mestre pode nomear qualquer jogador da campanha, também o jogador de um personagem morto: a audiência é sobre jogadores, não personagens.
Os testes passados nela contam no resumo só para o mestre e os jogadores que estavam dentro, também quando a ação é escondida depois; uma cena fica "descoberta" para as anotações do grupo quando está aberta para todos e, enquanto está aberta para só alguns jogadores, por cada um deles sozinho: as anotações de nenhum outro jogador listam o nome dela nem a aceitam como rótulo.
Uma pista revelada a um jogador que está fora chega às anotações dele e nada mais da cena.

**Quem vê a imagem** (["Quem vê a imagem"](historias.md#mr-028-mostrar-uma-imagem-aos-jogadores), [MR-028](historias.md#mr-028-mostrar-uma-imagem-aos-jogadores)).
A imagem que o mestre mostra tem uma audiência: a mesa toda (a única quando nenhuma cena está aberta ou a cena aberta está aberta para todos), os jogadores da cena (o padrão enquanto uma cena está aberta para só alguns, acompanhando quem está dentro enquanto essa cena continua aberta) ou jogadores escolhidos.
O mestre a muda enquanto a imagem é mostrada: "Mostrar a toda a mesa" a alarga, "Mudar quem vê" escolhe os jogadores.
Um jogador tirado perde a imagem na hora, na leitura, no fluxo ao vivo e na rota da imagem; um jogador incluído a recebe na hora.
Quando a cena fecha, outra abre, ou ela abre para todos, uma imagem mostrada aos jogadores dela fica com esses mesmos jogadores e com mais ninguém, e uma imagem deixada com os jogadores ("Deixar com os jogadores") fica só com os jogadores da audiência dela.
Um jogador fora da audiência nunca recebe a imagem, o nome ou o ID dela, nem no resumo; apagar a imagem avisa só o mestre e os jogadores que a viram.
Uma imagem deixada de novo com os jogadores guarda a audiência mais ampla; só tirá-la a estreita.

**Névoa de guerra** ([MR-036](historias.md#mr-036-névoa-de-guerra-pela-visão)).
Num mapa com a névoa ligada, o jogador recebe só o que o personagem dele vê agora ou já viu: decidem as paredes e a luz que o mestre pintou, os pontos de luz e as luzes carregadas, as nuvens e a Escuridão que as magias deixam no mapa, e a visão no escuro, a visão às cegas, a visão verdadeira e a Visão do diabo da ficha.

- Não chegam a ele: a imagem do mapa (ele recebe só ladrilhos dos quadrados que viu ou de que se lembra, preto no resto), um ponto que ele nem vê nem lembra, o token de um NPC fora da visão dele, a camada de luz, ou uma parede longe do que ele vê.
- O token de um personagem de jogador sempre chega. Um token que o mestre escondeu ainda ilumina o mapa, e o jogador vê a claridade, não quem a carrega.
- O que foi visto fica, escurecido e sem criaturas, até o mestre limpar ("Esquecer o que foi visto") ou mudar a grade ou a imagem.
- Um mapa em "Claro" (luz base clara) mostra a planta toda aos jogadores, mas as criaturas e os pontos ainda seguem o que os personagens veem, e uma porta secreta aparece como parede. Uma sala que deve ficar secreta usa "Penumbra", que um calabouço gerado recebe.
- Num mapa com névoa o mestre é avisado, e só o mestre, de cada personagem de jogador que não enxerga onde está: cada casa de onde ele olha está escura (a luz de base é "Escuro" e nenhuma luz pintada ou fonte de luz a alcança, contando as luzes de NPCs que os jogadores não veem, ou ele está numa Escuridão) e ele não tem visão no escuro, visão às cegas, visão verdadeira nem Visão do diabo que funcione ali (a visão no escuro não funciona numa Escuridão). Num mapa sem névoa ninguém está no escuro. Em "Penumbra" e "Claro" ninguém está, a menos que haja uma Escuridão.
  O aviso é lido de novo quando as luzes ou a Escuridão mudam, por exemplo quando uma luz carregada se apaga ou uma Escuridão aparece ou acaba.
- Névoa Obscurecente, Névoa Fétida e Muralha de Fogo bloqueiam a linha de visão, e Escuridão anula a luz e a visão no escuro (RN-37). A nuvem, a muralha ou a Escuridão de um conjurador escondido ainda aparece aos jogadores como os quadrados que eles não veem agora: a área dela, sem zona e sem conjurador.
- A imagem de um mapa com névoa é só do mestre: mostrá-la na sessão, deixá-la com os jogadores, ou usá-la como retrato ou como fundo de outro mapa gera uma cópia.
- O combate num mapa com névoa está na RN-20. O jogador de um personagem morto vê o que o grupo vivo vê. Um combate encerrado não tem névoa.

**O que o jogador lê de um ataque.** O motivo de um modo aparece como "Outra fonte" quando depende dos sentidos de uma criatura, de uma criatura ao lado que o jogador não vê ou de uma área que o jogador não vê (a nuvem ou a Escuridão de um conjurador escondido). Um jogador nunca lê que sentido uma criatura tem.

**A luz num teste de Percepção.** Um teste de Sabedoria (Percepção) que não nomeia um quadrado (uma ação de cena, um teste em grupo ou uma jogada que o mestre pede, a dica de um quebra-cabeça) é lido onde o personagem está, num mapa com névoa: o mapa do combate quando o personagem está num combate, senão o mapa do ponto da cena aberta. Ele tem desvantagem:

- na penumbra: "Você está na penumbra: desvantagem na Percepção";
- no escuro: "Você está no escuro: desvantagem na Percepção" (a visão no escuro tira a penumbra e transforma o escuro comum em penumbra, que dá a frase de cima; a Escuridão mágica continua escura para ela);
- numa Névoa Obscurecente, numa Névoa Fétida ou numa Muralha de Fogo: "Você está numa área que bloqueia a visão: desvantagem na Percepção" (só este quando o escuro também vale).

A visão às cegas tira os três; a visão verdadeira tira a penumbra e o escuro, não a nuvem, e a Visão do diabo tira o escuro, não a penumbra. O teste não falha sozinho: o app sabe o quadrado em que o personagem está, não o que ele procura, então o mestre diz quando falha.
O mestre marca um teste como "Pela audição ou pelo olfato" ("A luz não conta neste teste."), numa ação de cena ou em "Pedir um teste", só para Percepção, e ele não considera a luz. A dica de um quebra-cabeça não tem essa marca.
O jogador lê o motivo que vale sem as áreas que ele não vê: quando a luz ou uma área que ele vê já dá a desvantagem, ele lê essa frase, seja o que for que também cubra o personagem. O motivo aparece como "Outra fonte" só quando uma área que ele não vê é o que dá a desvantagem. O mestre lê o que vale.
Um teste que espera uma resposta (Sortudo, um dado de Inspiração de Bardo) guarda o modo e os motivos com que foi pedido. Os dados de efeitos como Orientação, Bênção e Perdição são lidos quando a resposta chega.
O mestre que digita os dados por um jogador lê como aquele teste vai ser rolado.
A busca de armadilhas lê os quadrados que procura, não isto ([MR-035](historias.md#mr-035-armadilhas)), e a percepção passiva de uma armadilha não muda com esta regra.

Veja [Névoa de guerra](../../architecture/maps/fog.md).

**Imagens.**
A galeria é do mestre. O jogador baixa uma imagem só enquanto a vê: o fundo de um mapa que ele vê, ou a imagem que o mestre mostra na sessão.
O mestre pode deixar uma imagem com os jogadores ("Deixar com os jogadores") e tomá-la de volta. Um jogador que não pode ver a imagem recebe a mesma resposta de uma imagem que não existe.
O retrato de um NPC é servido só enquanto o NPC está no palco da cena aberta.

**Cenas, pistas e ganchos** (MR-015, MR-029, MR-030, MR-031).
O mestre pode abrir um ponto de cena escondido; a cena chega aos jogadores e o ponto continua fora do mapa deles. Uma cena conta como descoberta quando o mestre revela o ponto ou a abre, para o grupo todo, e o nome dela pode então rotular uma nota do jogador, mas só para uma cena de um mapa que o jogador pode abrir. A CD de uma ação de cena e os ganchos do mestre nunca chegam a um jogador (RN-20).

**Armadilhas, tesouros, luzes e camadas** (MR-034 a MR-036, MR-041, MR-044).

- Uma armadilha não revelada ao personagem do jogador nunca chega a ele: nenhum ID, nenhuma posição, nenhum evento. Ela chega quando o mestre a revela a esse personagem ou a todos, quando o personagem a nota ou a encontra, ou quando ela disparou. Então o jogador lê nome, descrição, posição, área e estado, nunca as CDs, o gatilho nem o efeito.
- Uma busca por armadilha lê igual quando não há nada e quando o teste falhou. O jogador lê "passou" ou "falhou", nunca a CD.
- Um tesouro escondido não carrega nem descrição nem valor. Depois de achado, todos que veem o mapa leem os dois e quem o achou. O histórico de XP que um jogador lê diz só quantos tesouros um "Voltar à cidade" converteu e o total de ouro.
- Um ponto de luz nunca vai a um jogador (ele vê a luz, não o ponto). Das camadas pintadas, o jogador recebe só parede, terreno difícil e cobertura. Uma luz carregada vai só ao mestre e ao dono dela.
- Um movimento interrompido por uma armadilha desconhecida não diz nada dela antes. Num combate diz só que parou; fora dele, depois que a armadilha disparou, quem moveu e o mestre leem que uma armadilha parou o movimento.

**Calabouços gerados.** A lista de salas e o registro do gerador são do mestre. Um jogador não lê nada deles, antes ou depois de o mapa ser revelado.

**Personagens reservados** ([MR-049](historias.md#mr-049-personagens-reservados-e-links-para-assumir)).
Nenhum jogador lê um personagem que o mestre fez para um jogador assumir, até alguém assumi-lo: nem em listas, nem por ID, nem no grupo, no combate, no mapa, no XP ou no resumo da sessão. A pessoa com o link, depois de logada, vê só nome, raça, classe, nível, quem o enviou e o nome da campanha.

**A tela da mesa** (a TV da mesa).
O mestre a abre numa tela que a mesa toda vê, e ela lê como um jogador sem personagem: o que todo jogador pode ler, e nada do que só um deles lê.
O mestre escolhe seguir o que a mesa vê ou fixar um item, e o servidor decide o que aparece.
O que vai para a TV:

| Parte | A TV recebe | A TV nunca recebe |
| --- | --- | --- |
| "Mapa" | O mapa como o grupo o vê: pontos revelados, tokens visíveis e os quadrados que o grupo vê ou lembra. Com a névoa ligada e a "Visão do grupo" desligada, só que o mapa está escondido pela névoa | A imagem do mapa num mapa com névoa, pontos escondidos, armadilhas, tesouros, luz, células não vistas, um token que nenhum personagem vê |
| "Ordem e vez" | Os combatentes que a mesa vê com nome, inicial e uma palavra de estado (RN-20), de quem é a vez e "Vez do mestre" quando a vez é de um combatente que a mesa não vê. Uma criatura da mesa no combate tem nome. O servidor manda a palavra de estado: FALLEN para um personagem de jogador caído ou estável, DEFEATED para um morto, como o jogador a lê | Pontos de vida, classe de armadura, iniciativa, condições, um NPC escondido, um NPC não visto num mapa com névoa |
| "Combate" | A rodada e até 6 linhas do registro que todo jogador lê ("Último no combate"). O servidor manda até 6 em todo combate; o app escolhe quantas desenhar | Uma linha que só alguns jogadores leem, as linhas do mestre, um combatente escondido, os dados de um NPC, o nome de conteúdo da mesa que o mestre escondeu (RN-23). Só combate iniciado, combate encerrado, porta aberta e as entradas contadas como movimento, ataque, magia ou ação viram linha; nenhum outro tipo vira |
| "Imagem e documento" | A imagem mostrada à mesa toda (a TV não tem documento próprio: o documento da campanha é do mestre) | Uma imagem para jogadores escolhidos, uma deixada com os jogadores, a galeria |
| "Cena" | O nome e a descrição de uma cena aberta à mesa toda, e os NPCs que a mesa vê no palco, com quem fala agora | Uma cena para jogadores escolhidos, um NPC escondido, ganchos, pistas, ações e CDs |
| "Rolagens" | Até 3 rolagens livres feitas para a mesa toda | Uma rolagem "Só eu" |
| "Conversa" | Nada: a conversa nunca vai para a TV (RN-36) | Toda linha, a narração para a mesa toda inclusive |
| "Conteúdo da mesa" | Só o nome que a ordem ou o registro já dá a todo jogador (uma criatura da mesa no combate). Uma magia ou ação da mesa é contada como "conjurou uma magia" ou "agiu", nunca pelo nome | Nunca a entrada em si nem uma entrada que o mestre escondeu |
| "Do mestre" | Nada | Notas, o documento da campanha, ganchos, pistas e CDs, os ajustes do mestre, perguntas pendentes |

Uma cena ou uma imagem para jogadores escolhidos não aparece; o painel do mestre avisa ("Cena aberta só para alguns").
Só o mestre abre a tela da mesa: um jogador é recusado, e quem não é da campanha recebe a resposta de uma campanha que não existe.
Ver [MR-056](historias.md#mr-056-mostrar-a-mesa-em-uma-tela) e [A tela da mesa](../../architecture/play/table-screen.md).

**Outros segredos.**
O motivo que o mestre dá ao pedir ajustes em um personagem (RN-15) chega só ao mestre e ao dono.
As notas de um jogador são privadas dele. O mestre não as lê.

**A busca por armadilha é igual para toda armadilha.**
O menu do jogador é Percepção, Investigação e "Outra perícia…", com uma linha constante "Algumas armadilhas só se acham com uma perícia específica", seja o que for que esteja por perto.
A Percepção alcança a CD de uma armadilha para notá-la e a Investigação a CD para encontrá-la. Outra perícia encontra só as armadilhas para as quais o mestre a listou; para as demais, a busca lê exatamente como uma busca que ficou aquém ("Achou" ou "Nada", nunca "Falhou"), ao mesmo custo.

**A segunda criatura de um truque.**
A lista de quem pode levar o dano, a recusa de uma criatura fora dela e a linha do ataque nunca contam ao jogador sobre uma criatura escondida, ou sobre uma que ele não viu.

Os testes que provam isso estão descritos em [Testes](../../testing.md#leak-tests-rn-10): uma campanha com uma coisa escondida de cada tipo, toda leitura, todo evento ao vivo, toda imagem e todo ladrilho de névoa pedidos por todo tipo de pessoa, e uma guarda que falha quando um procedimento novo não é classificado.

## RN-11: Notas do mestre

Só o mestre lê e edita as notas do mestre.
Nenhuma outra resposta as carrega, e um teste automático prova que um jogador nunca as recebe.

## RN-12: Subir de nível

O jogador sobe de nível pela edição guiada da ficha que a RN-01 permite enquanto o personagem "Pode subir de nível" ([MR-040](historias.md#mr-040-subir-de-nível-pela-ficha)).
A página tem os passos Habilidades, Vida, Escolhas, Magias e Resumo, sem os passos que não têm nada a escolher.
O mestre também pode aplicar o novo nível no editor da ficha.
A tela completa de subida de nível da [MR-017](historias.md#mr-017-subir-de-nível) é para depois do MVP.

- **Quando vale.** Numa campanha por inimigos ou por ouro, quando o XP da ficha alcança o próximo nível (300 para o nível 2, 900 para o 3, 2.700 para o 4...). Numa campanha por marcos, quando existe uma marca de marco cujo nível a ficha ainda não passou. Ninguém sobe de nível a partir do nível 20.
- **Quem vê o aviso.** O mestre e o dono, de um personagem de jogador vivo.
- **As telas.** O rótulo "Pode subir de nível" (seta e palavras, nunca só cor) aparece em "Personagens dos jogadores", em "Experiência" e na ficha. Numa campanha de XP a ficha mostra a barra de XP e "Chegou aos 2.700 XP do nível 4.", seguido de "Suba o nível pelo botão abaixo." para o dono ou "Suba o nível na ficha." para o mestre. O botão "Subir para o nível N" é só do dono, na ficha travada. Sem a marca, a rota diz que ainda não é possível subir de nível, e o mestre é avisado de que a subida de nível é do jogador.
- **Depois da subida de nível** o rótulo some sozinho, e as sessões abertas são avisadas de que o XP mudou.
- **Multiclasse** (SRD 5.1). O primeiro passo, "Subir em qual classe?", oferece cada classe que o personagem tem e "Uma classe nova". Uma classe nova pede 13 na habilidade principal de toda classe que o personagem tem e da nova (o Guerreiro: Força ou Destreza; o Monge, o Paladino e o Patrulheiro: as duas habilidades). Um jogador é recusado na subida de nível e na criação, e o editor do mestre pode passar disso com um aviso. A classe nova entra no nível 1 dela, só com as proficiências da tabela de multiclasse e nunca equipamento. Ataque Extra, os usos de Canalizar Divindade e Defesa sem Armadura não se somam. As magias conhecidas e preparadas são de cada classe, e os espaços seguem a tabela de conjurador multiclasse (Magia de Pacto à parte). O SRD é omisso sobre uma segunda classe com Magia de Pacto e sobre Segredos Mágicos entre classes, então o app trata cada classe sozinha.
- **Os PV atuais acompanham o máximo.** Quando um salvamento muda o máximo da ficha, um personagem cujos PV atuais estão definidos ganha o que o máximo ganhou, então um ferimento continua um ferimento; um máximo que cai nunca deixa o atual acima dele.

Veja [Subida de nível](../../architecture/rules-level-up.md).

## RN-13: Mais de um mestre

Uma campanha pode ter mais de um mestre, e um mestre pode passar a campanha para outro.

**Não construída** ([MR-023](historias.md#mr-023-passar-ou-dividir-a-campanha), depois do MVP).
Uma campanha tem um mestre, o criador dela.
Quando construída, a campanha só é excluída quando o último mestre sai (veja [Privacidade](../privacidade.md#excluir-a-conta)).
Veja a [ADR-0011](../../adr/0011-authorization-roles-per-campaign-checked-per-request.md).

## RN-14: Criar campanha exige conta de mestre completa

Qualquer conta pode jogar.
Para criar uma campanha, a conta precisa ser de mestre completa, o que hoje só existe com o Google.

Toda conta vem do login OIDC (Google em produção), então toda conta é de mestre completa.
O único portão é a lista opcional de e-mails autorizados a criar campanhas (RN-30).
Quando outro jeito de entrar chegar (RN-17), criar uma campanha deverá recusar contas sem identidade Google, como a [ADR-0009](../../adr/0009-table-accounts-for-players-without-google.md) propôs.

## RN-15: Convite com aprovação

Pelo link do convite, o jogador cria o próprio personagem na hora.
O mestre aprova ou recusa esse personagem antes que ele conte para a campanha.

- **O convite.** O mestre marca "Exigir aprovação do mestre" num convite. Quem o aceita vira membro pendente e vai direto criar um personagem, que nasce pendente e editável.
- **O que um membro pendente pode fazer.** Ver o nome da campanha e o modo de XP, criar, ler e editar o próprio personagem, ler as regras da mesa (RN-24) e fazer habilidades com os 4d6 que o servidor guarda. Todo o resto responde como se ele não estivesse na campanha. Uma sessão não trava um personagem pendente, e ele não pode morrer. A ficha dele mostra "Aparece quando o mestre aprovar o personagem." no lugar das notas do jogador e do painel de criaturas.
- **O mestre decide.** Aprovar torna o personagem um rascunho e o jogador um membro. "Recusar personagem" apaga o personagem e a participação pendente, e o jogador precisa de um convite novo; a confirmação dela é desenhada como uma ação sem volta.
- **Pendente sem personagem.** O mestre vê quem está pendente sem personagem, com quando entrou e quando expira, e pode removê-lo. Uma participação assim é apagada sozinha 30 dias depois da entrada, e a partir daí a pessoa deixa de contar como membro.
- **Um convite comum** (sem aprovação, ainda válido) aceito por um jogador pendente o torna membro na hora, gasta um uso e aprova o personagem que estava esperando. Um convite com aprovação não muda nada para ele.
- **Pedir ajustes ("Pedir ajustes").** O mestre pode devolver o personagem com um motivo (1 a 500 caracteres, obrigatório). O personagem continua pendente, e o jogador lê o motivo, edita e toca em "Enviar de novo". Editar nunca envia sozinho. O mestre pode aprovar ou recusar a qualquer momento, e pedir de novo substitui o motivo. Só o mestre e o dono leem o motivo. Ele é apagado quando o personagem é aprovado ou recusado, quando o personagem, a campanha ou a conta é excluída, e quando um convite comum aprova o jogador.

Veja [Campanhas](../../architecture/campaigns.md#pending-member).

## RN-16: Exclusão de conta e inatividade

**Não construída.**
Não há tela para excluir a conta nem configuração de inatividade.
Este é o comportamento pretendido:

- Quando um jogador exclui a conta, os personagens dele continuam ligados ao mestre da campanha e não são apagados, ou são apagados junto com a conta se a pessoa preferir.
- Quando um mestre exclui a conta, ele tem 30 dias para voltar entrando de novo com a mesma conta; depois disso, tudo é apagado. Em qualquer exclusão, tudo some de vez 30 dias depois.
- Cada pessoa escolhe no perfil quanta inatividade leva a excluir a conta; o padrão é 1 ano.

Um personagem que um jogador assumiu por um link ([MR-049](historias.md#mr-049-personagens-reservados-e-links-para-assumir)) e cujo jogador depois excluiu a conta fica com o mestre como qualquer outro, não reservado; o mestre pode devolvê-lo à reserva e enviá-lo a outra pessoa.
Veja [Privacidade](../privacidade.md#excluir-a-conta) para o fluxo completo, inclusive a ressalva sobre dados pessoais no texto livre do personagem.

## RN-17: Login do jogador sem Google

**Não construída.**
Toda conta entra pelo provedor OIDC (RN-14).
Este é o comportamento pretendido: o jogador entra com um login anônimo, sem e-mail nem nome real.
O apelido do mestre junto com o apelido do jogador identifica a conta de forma única (o apelido é por mesa, não por campanha, como a [ADR-0009](../../adr/0009-table-accounts-for-players-without-google.md) propôs).
O jogador entra sem senha; quando a primeira sessão de 30 dias expira, ele precisa definir uma senha ou vincular o Google para continuar.

## RN-18: Dados físicos ou do app

O mestre escolhe se a campanha deixa os jogadores escolherem os dados.
Se deixa, cada jogador escolhe entre rolar no app ou rolar o dado físico e digitar o resultado.
Se não deixa, todos usam o tipo que o mestre define.

| Configuração da campanha | A rolagem do jogador |
| --- | --- |
| "Cada jogador escolhe" (o padrão) | Escolhido a cada rolagem: "Rolar no app" ou "Digitar o resultado". A preferência guardada só define qual a tela destaca |
| Todos rolam no app | Um valor digitado é recusado |
| Todos rolam os próprios dados | A rolagem do app é recusada |

- Uma mudança vale a partir da próxima rolagem. Os NPCs sempre rolam no app, e o mestre pode digitar um valor.
- Com um dado físico o jogador digita a soma dos dados sem o modificador (a face do d20, de 1 a 20), e o app soma o modificador. A soma precisa caber entre o mínimo e o máximo dos dados.
- A regra cobre a iniciativa, as rolagens de ataque e de dano, os ataques de magia, o dano e a cura de magias, o Retomar o Fôlego, os testes contra a morte, o d20 de uma ação de cena de RP, a busca por armadilhas, as dicas de quebra-cabeça, o teste em grupo, os dois lados de uma disputa, o Esconder-se, o teste de habilidade da Contramágica e os valores de habilidade em 4d6 de uma ficha nova. Um modo que o mestre forçou recusa o outro jeito com "A campanha mudou a forma de rolar os dados. Recarregue a página.".
- Os dados do amanhecer dos itens mágicos, rolados pelo mestre pela mesa toda, são sempre rolados pelo app, como as exceções de "rolar de novo" acima.
- O teste de resistência de um alvo de magia é sempre rolado pelo app com o bônus da ficha.
- Uma magia com várias jogadas de ataque (raios: Raio Ardente) pede um d20 digitado por jogada numa mesa com dados físicos, ou o par quando aquela jogada tem vantagem ou desvantagem: uma entrada para cada jogada, na ordem dos alvos e dos raios de cada alvo. Vale também quando a magia é liberada pela janela de uma ação preparada. Um d20 só não serve para várias jogadas de ataque.
- O "rolar de novo?" de uma característica da mesa (RN-23) é rolado pelo app mesmo quando o mestre força os dados físicos: é o único d20 que o jogador não pode digitar.
- Os PV rolados quando um personagem é criado não fazem parte desta regra.
- Telas: o painel "Dados" do mestre, o "Como você rola os dados" do jogador, e as folhas de rolagem, que mostram "Rolar no app" e "Digitar o resultado" na ordem da preferência, ou só o jeito que um modo forçado permite.

## RN-19: Iniciativa

Numa batalha com vários NPCs iguais, cada um rola a própria iniciativa; o grupo não rola junto.

- O app rola todas as cópias de NPC de uma vez, uma rolagem cada (d20 mais o bônus da ficha). O jogador rola a própria, no app ou digitando o d20 físico (RN-18). As exceções são as criaturas de uma mesma invocação de um personagem de jogador, que dividem uma rolagem, e uma criatura comandada pela ação bônus do dono, que não rola nenhuma.
- A ordem é o maior total, depois o maior bônus, e quando os dois empatam o mestre decide. O combate só começa com todas as iniciativas lançadas.
- **Corrigir uma iniciativa.** Num combate em andamento, o mestre pode mudar o total, de 1 a 99, de um combatente que já tem um. As criaturas de uma mesma invocação mudam juntas; uma criatura comandada, uma montaria que leva um cavaleiro e um combatente derrotado não têm correção própria.
  Vale na hora quando o combatente continua do mesmo lado, antes ou depois, do turno atual. A correção espera quando o turno está entre o lugar antigo e o novo, quando é o turno desse combatente ou quando o total antigo ou o novo é o que está na vez; ela entra quando a rodada muda, antes de o primeiro grupo da nova rodada ser escolhido.
  Uma nova correção substitui a que espera, e o mestre pode desistir dela; com uma correção esperando, digitar o total de agora também a desfaz e não é erro. Ninguém age duas vezes numa rodada nem perde um turno.
  Todos leem no registro a linha da correção de um personagem ou de uma criatura de jogador, com os dois totais e, quando ela espera, a rodada a partir da qual vale. Da correção de um NPC, nenhum jogador lê número nem linha: só vê a ordem mudar quando ela passa a valer. Enquanto a correção de um NPC espera, e sempre no caso de um NPC escondido, os jogadores não veem nada.
- **Entrar num combate em andamento.** O mestre pode pôr o personagem de um jogador num combate em andamento, com os pontos de vida, os efeitos, a forma, a concentração e as criaturas, e sem iniciativa.
  O jogador dele a rola, no app ou digitando o d20, com tudo o que mexe nessa rolagem na preparação, ou o mestre rola.
  Até lá ele espera em último, não recebe turno, e o combate segue.
  A mesa inteira e a tela da mesa leem que ele, ou uma criatura dele, ainda espera a iniciativa; de um NPC, nunca leem, nem de uma criatura comandada, que não tem iniciativa para jogar.
  Depois de rolar, ele age a partir do seu lugar: nesta rodada se o lugar vem depois do turno atual, senão na próxima; com o mesmo total do grupo que está na vez, ele entra no grupo a partir da próxima rodada.
  Até o primeiro turno começar, o jogador e o mestre leem se o personagem age nesta rodada ou na próxima.
  Uma pergunta sobre esse d20 (Sortudo, dado de Inspiração de Bardo) espera até ser respondida, em qualquer rodada.
  Quando um dado de Inspiração de Bardo acaba, a pergunta dele termina e o jogador rola de novo.
  Quando ninguém que possa agir está com o turno, a rolagem começa um, e isso não se desfaz.
  Num combate em andamento, uma segunda rolagem é recusada, também a do mestre.
  "Desfazer" desfaz a rolagem e depois a entrada; depois do fim de um turno só se chega a eles desfazendo antes esse fim, como em toda ação.
  Ele aparece na linha do registro de quem entrou.
- **Uma criatura do mestre que entra num combate em andamento, com mapa,** recebe um quadrado na hora. Ela fica na ficha do personagem dela no mapa quando o quadrado tem espaço, senão onde a [Colocação](#rn-21-movimento-na-grade) põe uma criatura sem quadrado.
  Uma escondida também é colocada e continua escondida. O personagem de um jogador, e as criaturas dele, sem ficha no mapa ficam para o mestre colocar.
  Quando o mapa não tem espaço, a criatura fica sem quadrado: não tem alvos e os ataques dela ficam desligados.
  Uma criatura que já estava no combate sem quadrado continua como está.
- Um personagem reservado (ainda não assumido por um jogador) não luta.
- **Turno compartilhado.** Combatentes lado a lado na ordem com o mesmo total, jogadores e NPCs, jogam um único turno: o turno de todos começa junto, cada um com a própria economia de ações, cada jogador encerra a própria parte, e o turno passa quando o último termina. Quem está sozinho num total é um grupo de um. Um reforço com o mesmo total age a partir do próximo turno do grupo. Quem sai, morre ou é derrotado deixa de segurar o turno.

Veja [Combate](../../architecture/play/combat.md).

## RN-20: O que o jogador vê dos inimigos no combate

Os jogadores não veem os PV dos inimigos como número.
Veem uma palavra: "Ileso", "Ferido", "Muito ferido" (metade dos PV ou menos) ou "Derrotado".
Também não veem a classe de armadura dos inimigos nem as rolagens que o mestre faz pelos NPCs.
Veem se acertaram ou erraram ("Acertou", "Errou", "Crítico") e o dano que sofrem.
O mesmo vale fora do combate: a CD de uma ação de cena, as rolagens de outros jogadores, os ganchos, as pistas não reveladas, as notas de outros jogadores, uma ação de cena que o mestre escondeu, um NPC do palco que o mestre escondeu e uma cena aberta para outros jogadores que não ele nunca chegam a um jogador.
O mestre vê tudo.

**Combatentes e o registro.**

- Um NPC escondido não vem de jeito nenhum: nem na ordem, nem no mapa, e o turno dele aparece como "Vez do mestre". O turno de uma criatura que um jogador não vê dura, para esse jogador, até serem respondidos os testes de resistência que o seguram. (Um teste que não segura nada, como o que o dano de um jogador pede a uma criatura que ele não vê, pode continuar aberto quando o turno passa.)
- O registro do combate omite toda linha que envolva um combatente escondido, os dados de um NPC e os PV dele. A linha de uma reação segue a mesma regra, seja qual for o lado escondido: o jogador de quem reagiu a mantém, sem o nome do outro. Quem reage escondido e anula a magia de um jogador deixa uma linha que não nomeia ninguém, e as Palavras de Interrupção na jogada de uma criatura escondida desde então deixam uma que nomeia só o bardo.
- As resistências, vulnerabilidades e imunidades de uma criatura (inclusive as a ataques não mágicos, listadas como "Resistência a perfurante de ataque não mágico" ou "... de ataque não mágico nem prateado") são do mestre. O dano que um jogador lê num NPC é o dano como rolado, então nem um total reduzido à metade nem uma linha faltando diz a que o alvo resiste.
- O mesmo vale para o dano num personagem depois que o mestre o aplica: o dono do alvo e o mestre leem o valor sofrido. Outro jogador lê, na linha de uma magia, de uma ação de criatura ou do efeito extra no acerto dela, o valor como rolado; na linha de um ataque e na de uma armadilha, o que as proteções que ele pode saber deixam do valor rolado, ou o número que o mestre definiu, se definiu um, nunca o que um efeito escondido, ou só do dono, faz com ele.
- A tela do jogador lista só os motivos de vantagem ou desvantagem que ele pode ver. A vantagem que uma criatura tem porque o mestre a escondeu (RN-34) é do mestre: o jogador atacado não lê modo nem motivo, mesmo depois que a criatura é mostrada. O dado extra da Destruição Divina contra um morto-vivo ou ínfero aparece como "+1d8" sem motivo.
- A cobertura chega ao jogador só como um grau e uma origem ("Meia cobertura, do mapa"), nunca como uma classe de armadura ou "+2 sobre 14". Um alvo que o jogador não vê não está na lista.
- **A característica de uma criatura que transforma um teste de resistência falhado em sucesso** (Resistência Lendária) é do mestre: o jogador lê que o teste de resistência da criatura teve sucesso, nunca a rolagem que falhou, quantos usos restam nem o nome da característica.
- **O que uma criatura gastou das ações com limite** (Recarga, N/dia), a rolagem de Recarga no começo do turno dela e o motivo da recusa de uma ação gasta são do mestre e do jogador que controla a criatura; os outros jogadores não leem nenhum deles.
- **O que o desenho aceita.** Dividir um turno com um NPC visível mostra que os dois empataram. Os números das cópias de um NPC que os jogadores leem não têm lacuna deixada por uma cópia que eles nunca leram: uma cópia que o mestre traz escondida recebe o menor número que nenhuma cópia do combate tem, e uma cópia que os jogadores já leram fica com o seu nome e o seu número. A lista do mestre nunca tem duas cópias com o mesmo nome e número.

**Turnos conjuntos.**
Um jogador vê um grupo só se ele tem um personagem de jogador.
Um grupo de NPCs pertence ao mestre: o jogador vê os NPCs pelo nome, sem caixa e sem total, e no turno deles lê "Vez dos Goblins".
Um membro escondido nunca é nomeado: o turno espera a parte do mestre como "Falta o mestre".

**Magias e reações.**

- O teste de resistência de um alvo vai ao jogador como uma palavra (passou ou falhou). Os dados vão ao mestre e ao dono de um personagem alvo, nunca de um NPC. A CD vai ao mestre e ao conjurador, e ao dono do alvo que faz o teste quando a regra da mesa "Os jogadores veem a CD dos testes de resistência" está ligada (RN-24).
- A chave e os usos por dia de um uso inato vão ao mestre e ao dono do conjurador, e os outros jogadores leem só que a conjuração foi inata ("conjuração inata").
- Uma conjuração que toca um combatente escondido não deixa linha para o jogador. O aviso de reação não carrega nem o atacante nem o total do acerto. O jogador não pode mirar em um alvo escondido.
- **Magias que leem PV** (Sono, Leque Cromático, Palavra de Poder Atordoar, Palavra de Poder Matar, Estabilizar, Cura Completa) são resolvidas com os PV reais, e o jogador ainda vê só palavras. O conjurador vê o próprio total (`5d8 (2, 4, 1, 5, 3) = 15`) e quem foi afetado ("adormeceu"; "Sem efeito" para um alvo que a magia não afetou), nunca os PV de um alvo nem o motivo. O mestre vê o total, os PV de cada criatura, o que sobrou e o motivo. Os outros jogadores veem só quem foi afetado e a condição. Os alvos são listados na ordem do conjurador, não na ordem do total, que revelaria quem tem menos PV. Palavra de Poder Matar num personagem de jogador o leva a 0 com três falhas, e o mestre confirma a morte (RN-03). O que Sono e Leque Cromático fazem, e quem eles ignoram, está na [RN-22](#rn-22-condições-e-concentração). O jogador lê uma criatura ignorada como quem a soma não alcançou; o mestre lê o motivo, e o jogador de um elfo ou meio-elfo lê as palavras do Ancestral Feérico só sobre o próprio personagem.
- **Uma cura que depende do dano causado** (Toque Vampírico) é metade do dano que o golpe causou, depois das resistências do alvo, onde quer que o dano caia: os PV temporários, os PV e o que passa de 0 contam.
  A cura é uma linha do registro, escrita em todo golpe que acerta, com 0 quando nada cura.
  Os números dela vão só ao mestre e ao dono de quem conjura; os outros jogadores leem a linha sem números, e, quando o alvo está escondido, nenhum jogador lê a linha, nem o dono de quem conjura.

**Cenas de RP** (MR-015).
A CD de uma ação pertence ao mestre. Um jogador nunca recebe a rolagem de outro jogador.

- O ponto de cena tem o interruptor "Mostrar a CD aos jogadores", desligado por padrão. Desligado, o jogador não recebe CD e não é avisado se uma rolagem passou. Ligado, o jogador vê a CD de cada ação que tem uma e se as próprias rolagens passaram ("Passou · CD 12", "Não passou · CD 10"), só para rolagens feitas enquanto a CD aparecia. Ligar depois não revela rolagens antigas.
- Cada ação tem um limite de tentativas por jogador (1 por padrão, de 1 a 5, ou 0 para sem limite, que ainda para em 200 rolagens por personagem cada vez que a cena é aberta). Um personagem esgotado é recusado. O jogador lê só as próprias tentativas ("Restam 2 de 3 tentativas"). O mestre pode "Dar mais uma tentativa". Fechar e reabrir a cena zera as contagens.
- A tela do mestre mostra a CD de cada ação e, em cada rolagem, "Passou · CD 12" ou "Não passou · CD 13", com "Só você vê a CD" (ou "Os jogadores veem a CD"). A tela do jogador com o interruptor desligado não tem CD, nem "CD", nem "passou" em lugar nenhum.

**Ganchos, pistas e notas** (MR-029, MR-030).
Um jogador nunca recebe os ganchos do mestre, uma pista não revelada a ele, a nota de outro jogador ou o nome de uma cena não descoberta.
O mestre escolhe a quem revelar cada pista; o botão diz quem recebe e fica desabilitado sem ninguém selecionado. Cada jogador recebe uma pista uma vez, e não existe "esconder de novo".
As notas pertencem a quem as escreveu. O botão "Anotações" e o painel da ficha existem só para o jogador.

**NPCs no palco** (MR-031).
O jogador recebe de um NPC no palco só o nome, o retrato e se ele fala.
Quando o NPC sai, a imagem dele para de carregar e a tela volta às iniciais.

**Destaques do combate e o resumo da sessão** (MR-032).
Os destaques nunca nomeiam um NPC, e o dano a um NPC escondido entra só como número.
Todo membro recebe as categorias com os números dos vencedores; o mestre recebe a tabela com os números de cada jogador, e um jogador só a própria linha.
O "Resumo da sessão" acrescenta "Mais testes passados fora do combate", contando só rolagens feitas enquanto a cena mostrava a CD.
O texto de um marco planejado que foi alcançado e depois desfeito fica no histórico de XP, porque os jogadores já o tinham visto. Um marco nunca alcançado nunca chega a um jogador.

**As criaturas do personagem** (MR-037).
Os PV de uma criatura são um número só para o dono e o mestre. Os outros jogadores recebem a palavra de estado na ordem, no registro e nos eventos ao vivo, e nunca a CA, as ações ou o movimento. A iniciativa, o dono, o tipo e o nome de uma criatura são públicos; uma criatura comandada pela ação bônus do dono não tem iniciativa. O painel de criaturas de outro jogador não existe.
Um druida em Forma Selvagem tem uma reserva separada de PV da fera, um número só para o mestre e o jogador do druida. O druida mantém os PV temporários na forma, e eles vão primeiro: a fera só perde o que passar deles, e uma nova concessão fica com o número maior. Todos que veem o combatente sabem qual fera é. Os olhos do familiar são só do mestre e do dono, embora as condições que eles dão sejam rótulos públicos.

**Luz do sol no combate** (RN-29). Se o mestre ligou o sol, onde ele alcança (o mapa todo ou os quadrados que ele pintou), qual criatura está nele e qual traço de luz do sol ela tem são só do mestre, num mapa que o jogador vê em parte ou não vê. O jogador lê, no máximo, "Outra fonte" como a fonte de uma rolagem que o sol mudou.

**Monstros do bestiário** (RN-29).
O app nunca diz ao jogador qual criatura um monstro é, além do nome que o mestre deu. A criatura, o ND e os PV rolados são do mestre.
O mesmo vale para as ações dele (RN-38 a RN-42): a ficha, as CDs, a CD de fuga, os testes que os alvos do NPC rolam para o mestre e a chave da ação nunca chegam a um jogador. O jogador lê o nome da ação, se cada alvo que ele vê passou ou falhou e o dano que toma; a oferta de efeito extra é só do mestre.

**Combate num mapa com névoa** ([MR-036](historias.md#mr-036-névoa-de-guerra-pela-visão), RN-10).
Cada jogador vê só os NPCs que o personagem dele vê agora (com "Visão do grupo", os que o grupo vê). Um NPC que ele não vê é como um escondido: fora da ordem, sem nome, estado nem quadrado, o turno dele é "Vez do mestre", e nomeá-lo é respondido como se não existisse. Os personagens de jogador e suas criaturas nunca somem. Atacar um inimigo que o personagem não vê não é possível no app: o jogador avisa o mestre.

- O registro guarda quem podia ver cada linha quando ela aconteceu, então uma linha continua do jogador depois que o NPC some no escuro, e uma que ele não viu nunca aparece depois. A linha de uma magia que o próprio personagem do jogador conjurou é sempre dele. A linha de uma Queda Suave diz a todo jogador os personagens e as criaturas do grupo que ela salvou, e a cada jogador só os NPCs que ele viu.
- Os movimentos de um NPC escondido e o que o mestre faz com combatentes escondidos não dizem nada aos jogadores.
- A cobertura que o jogador lê conta só o terreno que ele conhece e as criaturas que ele vê. O ataque de oportunidade exige que o reator perceba quem se move a partir do próprio espaço (RN-21).
- Quando o mestre dispara uma armadilha, todo jogador lê o nome dela no registro do combate, mesmo que o quadrado dela esteja no escuro. O que ela fez a um NPC que o jogador não viu não aparece na linha dele.
- **O que continua visível:** o jogador sabe que algo aconteceu quando chega um aviso de combate sobre um NPC que ele viu sair.

Veja [Combate sob névoa](../../architecture/play/fog.md#combat-under-fog) e [Testes](../../testing.md#leak-tests-rn-10).

## RN-21: Movimento na grade

Na grade do mapa, cada quadrado tem 1,5 m e o movimento é um **círculo**.
A distância entre dois quadrados é a linha reta entre os centros (um passo na diagonal custa cerca de 2,1 m, não 1,5 m), e o que um combatente alcança é o círculo do movimento que lhe resta.
O app impede o jogador de se mover além do movimento do turno: avisa e recusa.
O mestre move qualquer um para qualquer lugar, mas não para dentro de uma parede. A única exceção é um NPC que ele arrasta no turno dele: esse movimento é como o de um jogador (a linha exata, entulho e criaturas contados, o movimento do NPC gasto, parando em paredes e em quadrados marcados "Não dá para passar"), e um arrasto além do movimento que resta é recusado até o mestre confirmar "Mover mesmo assim", que o move de graça, sem limite e sem ataques de oportunidade, como o "Movimento forçado". Fora do turno dele, e para o personagem de um jogador, o arrasto do mestre continua sendo uma colocação livre.

| Regra | O que o jogador recebe |
| --- | --- |
| Deslocamento | O deslocamento é reduzido em 3 m com armadura pesada cujo requisito de Força não é atendido (anões não são atrasados). Uma condição que zera o deslocamento ou impede o movimento não deixa nenhum. Cada deslocamento é o limite da sua superfície (SRD 5.1, "Using Different Speeds"): o de caminhada no chão, o de natação na água, o de escalada numa superfície escalável, e o de voo em toda parte enquanto a criatura está no ar (uma criatura sem deslocamento de caminhada nem de voo usa no chão o melhor entre o de natação e o de escalada). O turno tem uma só conta do que foi gasto: quando a criatura passa de um deslocamento para outro, o que já gastou é descontado do novo, e sem nada sobrando ela não anda mais. Sem deslocamento de natação ou de escalada, a água e a superfície escalável ficam limitadas ao deslocamento de caminhada e mantêm o custo a mais. O Correr, os efeitos e as condições que não deixam deslocamento valem para cada deslocamento. O salto é a pé: o deslocamento de caminhada o paga, e o que resta depois é contado no deslocamento da superfície em que ele cai. O contador na tela é o que resta no deslocamento da superfície em que a criatura está; para a que anda e voa é o máximo que resta por qualquer um dos dois, sobre o maior dos dois deslocamentos |
| Andar e voar | A criatura que anda e voa, e não paira, escolhe "A pé" ou "Voando" em cada parte do movimento, e o que já andou sai de cada deslocamento. No chão o terreno difícil, o rastejar e o Crescer Espinhos a alcançam; só andar a pé conta para o impulso. O salto começa e termina no chão e é pago pelo deslocamento a pé. Mover-se "A pé" para onde já está pousa a criatura no ar: nada é gasto, ninguém a ataca por isso, nenhuma armadilha dispara, e ela entra na área que estiver no chão ali, com a regra da própria área (Área Escorregadia e Crescer Espinhos a pegam, Constrição não); a montaria pousa com quem a monta, e quem desmonta fica no ar quando a montaria está no ar e tem deslocamento de voo, e quem sai da montaria com Passo Nebuloso fica no chão. No turno de uma criatura, o mestre a pousa ou levanta ao escolher o outro modo e soltar o token no próprio quadrado, também sem nada restando para mover. A criatura derrubada de um jogador não levanta voo antes de se levantar. O contador mostra o máximo que resta por qualquer um dos dois. Sem mapa não há escolha |
| Deslocamentos de um NPC do bestiário | Um NPC de uma criatura do bestiário traz os deslocamentos de voo, natação, escalada e escavação da ficha dela. O deslocamento de caminhada é o da ficha do NPC, que o mestre pode editar; uma criatura que voa e cuja ficha de criatura não tem deslocamento de caminhada (um fantasma, um enxame de morcegos) nunca anda num combate, diga o que disser a ficha do NPC. A carta do NPC lista os outros deslocamentos em metros depois do de caminhada, com "(paira)" para a criatura que paira. Uma condição que não deixa deslocamento os esconde |
| Terreno difícil | Cada quadrado difícil em que se entra custa 1,5 m a mais, uma vez por quadrado. Quem voa ignora o do chão (pintado, Área Escorregadia, Constrição, Crescer Espinhos); a Teia enche o ar, então quem voa também paga |
| Nadar e escalar | Cada metro nadado em água que o mestre pintou, ou escalado numa superfície escalável, custa 1 metro a mais, a menos que a criatura tenha deslocamento de natação ou de escalada (da ficha, de uma característica, de um efeito ou de uma forma de Forma Selvagem); com esse deslocamento a superfície também é paga dele, então quem nada com deslocamento de natação maior que o de caminhada vai mais longe na água que no chão. Quem voa não paga nada, e um salto custa só o comprimento dele. A tela diz "Inclui 4,5 m nadando e 3,0 m rastejando." ao lado do custo, cada acréscimo com a sua palavra. O jogador planeja pela água que já viu; a água que ele não viu para o movimento onde o deslocamento acaba, sem dizer o motivo |
| Rastejar | Uma criatura caída que anda a pé paga 1 metro a mais por metro, no mapa e no movimento gasto por número. Isso se soma aos outros acréscimos: sobre terreno difícil ou na água ela paga 3 por metro, não 4 |
| Paredes, colunas, cantos apertados | Recusam o movimento. Quadrados de meia cobertura (um muro baixo, caixotes) não custam nada |
| Outras criaturas | Passar pelo espaço de uma criatura não hostil custa como terreno difícil. Uma criatura que o jogador de quem anda não vê cobra esse acréscimo uma vez no percurso, por mais quadrados dela que o caminho cruze. O espaço de uma criatura hostil só pode ser atravessado se ela for dois tamanhos maior ou menor (um halfling, com Agilidade Halfling, atravessa qualquer uma maior). Ninguém termina um movimento no espaço de outra criatura (uma criatura Miúda pode dividir com criaturas Miúdas) |
| Criaturas maiores que um quadrado | Uma criatura Grande ocupa 2 por 2 quadrados, uma Enorme 3 por 3, uma Imensa 4 por 4, e anda com o espaço inteiro (a montaria leva o cavaleiro). Cada passo conta os quadrados em que ela entra para paredes, terreno, criaturas, portas, armadilhas e a entrada numa zona (Crescer Espinhos conta todo passo com algum quadrado dentro), o fim precisa do espaço livre ou de um em que ela caiba espremida, e ela só provoca quando nenhum quadrado que ela ocupa fica no alcance do inimigo. Onde paredes, colunas, quadrados marcados "Não dá para passar" ou portas que não abrem ao andar (trancada, grade levadiça, secreta) só deixam lugar para uma criatura um tamanho menor, ela se espreme (SRD 5.1): anda ali e pode terminar ali, cada passo espremido custa 1,5 m a mais, só os quadrados que ela ocupa contam para armadilhas, zonas, ataques de oportunidade e visão, e espremida ela tem desvantagem nos ataques e nos testes de resistência de Destreza e é atacada com vantagem. Uma criatura nunca faz outra se espremer. O mestre também pode colocá-la ali; um teletransporte e uma colocação automática escolhem só um espaço inteiro livre (paredes, colunas e portas fechadas contam). Um empurrão de habilidade ou de magia, a ação de empurrar e o arrasto de quem agarra continuam espremidos onde só resta um espaço menor e não gastam deslocamento da criatura movida. Um empurrão não abre porta: o de habilidade ou de magia para qualquer criatura numa porta fechada, a ação de empurrar só uma criatura grande. Quem agarra abre com a própria caminhada as portas fechadas para si mesmo, e a criatura arrastada não entra em nenhuma; ninguém desmonta atravessando uma porta fechada; a criatura arrastada, o cavaleiro que desmonta e o que é jogado da montaria vão para um quadrado inteiro livre quando há um, senão para um em que caibam espremidos. Uma forma que cresce no lugar se espreme quando só assim cabe |
| Alcance | O alcance de ataques e magias entre duas criaturas é medido entre os quadrados mais próximos delas, de centro a centro, arredondado para baixo, então um alcance de 1,5 m vale nos oito lados. Uma arma com a propriedade alcance chega a 3 m, também para o ataque de oportunidade. No mapa toda criatura é presa ao próprio alcance, ou ao alcance longo de um ataque à distância: além dele o jogador é recusado e o mestre é [avisado](#o-aviso-do-mestre). Uma criatura sem quadrado fica a critério do mestre |
| Salto | O salto em distância é igual ao valor de Força em pés com corrida (pelo menos 3 m a pé logo antes, neste turno) e metade parado. O salto em altura é 3 pés mais o modificador de Força com corrida e metade parado. Um salto em distância custa só o comprimento dele e não atravessa uma parede. A criatura derrubada de um jogador não salta, no ar ou não: levanta-se antes. O mestre pode fazê-la saltar |
| Colocação | Uma criatura que chega ao mapa sem quadrado é colocada em piso livre a pelo menos 3 quadrados de todo personagem de jogador, o mais perto possível do ponto de batalha do encontro (ou do meio do mapa) |
| Teletransporte e movimentos forçados | O movimento forçado do mestre nunca provoca. Um teletransporte lançado (Passo Nebuloso) leva o conjurador ao espaço que o jogador escolheu, e também não provoca nada |

- **O navegador não faz conta de movimento.** O servidor envia o alcance (cada quadrado e o custo dele) e a tela o desenha: um círculo tracejado do movimento restante, cada quadrado alcançável tingido, o custo em metros ao lado do quadrado escolhido. Um quadrado recusado dentro do círculo diz por quê (parede, inimigo, ocupado, custo extra) sem nomear o que está no caminho, e um fora dele diz só "Longe demais". O movimento restante passa para a parte seguinte ("Você já andou 3,0 m").
- **Obstáculos não vistos.** O servidor para um movimento antes de uma parede, antes de uma criatura que não pode ser atravessada, antes do primeiro quadrado que o movimento restante não paga, ou no primeiro quadrado da área de uma armadilha. Uma caminhada que atravessaria uma Teia também termina no primeiro quadrado dela, quando a teia pediria um teste à criatura naquele momento, e o teste é pedido ali (RN-37). Se a causa é algo que o jogador não conhece, a tela diz só "Você parou antes: algo bloqueou o caminho." (RN-10). Fora de um combate o movimento também para no primeiro quadrado da área de uma armadilha armada que dispara ao entrar e que o personagem não conhece; a armadilha dispara, e quem moveu e o mestre leem "Parou: uma armadilha disparou.". Uma armadilha conhecida é atravessada, e quem termina dentro de qualquer área armada a dispara. Num grupo cada armadilha para o primeiro token que entra nela (menos quadrados, depois a ordem pedida) e os demais chegam; tokens de PNJ não param nem disparam. O movimento só para onde um token que pousa dispararia a armadilha ([MR-035](historias.md#mr-035-armadilhas)).
- **Cobertura** (SRD 5.1): meia +2, três quartos +5 na CA e nos testes de resistência de Destreza, calculada para cada ataque a partir das linhas entre os quadrados das duas criaturas (com uma criatura maior que um quadrado, vale a linha que dá a menor cobertura). Os graus não se somam, e uma parede na linha é cobertura total. As magias que o SRD diz que ignoram cobertura (Chama Sagrada) não recebem nenhuma. O mestre pode marcar cobertura em um combatente. Quando um jogador ataca, criaturas escondidas dos jogadores não contam como cobertura. Ninguém mira num alvo em cobertura total: o jogador é recusado e o mestre é [avisado](#o-aviso-do-mestre); a marca do mestre e as paredes do mapa continuam dele.
- **Lados.** Os personagens de jogador e suas criaturas são o grupo, os NPCs são inimigos, e o mestre pode marcar um NPC como "Aliado".

**Ataques de oportunidade.**
Sair do alcance de um inimigo provoca um ataque de oportunidade, que o app oferece a quem pode fazê-lo, exceto depois de Desengajar ("Desengajar").

- O reator precisa ser hostil, perceber quem se move, ter a reação livre, poder agir (não incapacitado, derrubado nem derrotado) e ter um ataque corpo a corpo. O alcance é o maior alcance corpo a corpo dele, pelo menos 1,5 m, medido entre os quadrados mais próximos dos dois. Um salto em altura não move ninguém e não provoca.
- Quem pode responder à oferta e não vê quem se moveu onde ele está agora lê o modo do ataque e nenhuma das fontes; o mestre lê as fontes.
- **Flyby.** Uma criatura cuja ficha tem Flyby (a coruja, a coruja gigante, a cobra voadora) não provoca ataque de oportunidade enquanto se move no ar: o movimento não oferece o ataque, e o aviso do movimento não marca quadrado nenhum para o mestre nem para o jogador dono da criatura. Para outro jogador (quem monta uma montaria que não é sua, por exemplo), o aviso marca os quadrados como para uma criatura voadora sem o traço. O mestre ainda pode oferecer o ataque à mão, com ou sem mapa. No chão ela provoca como qualquer outra criatura. O jogador a quem o ataque não é oferecido não lê nada sobre o porquê.
- **Quem percebe quem se move.** Só um reator que percebe quem se move recebe a oferta do ataque, e ele percebe a partir dos quadrados do próprio espaço, com os próprios sentidos.
  A visão às cegas alcança quem se move quando o reator está cego, quando quem se move está invisível e quando o reator não notou o esconderijo dele.
  O sentido sísmico faz tudo isso e atravessa paredes, luz e nuvens, mas só com quem está no chão.
  A visão verdadeira alcança quem está invisível e enxerga na escuridão mágica, mas não vence um esconderijo nem a cegueira.
  A Visão do diabo enxerga na escuridão mágica, com o alcance da visão no escuro da ficha da criatura.
  A visão às cegas que vem da Ecolocalização (Echolocation) ou dos Sentidos Cegos (Blind Senses) se perde enquanto a criatura está surda.
  Um sentido só funciona dentro do alcance dele.
  Sem mapa, o alcance não é medido, e num mapa sem névoa a luz e as paredes não contam.
  Uma montaria e quem a monta são vistos quando um dos dois é visto.
  Uma criatura que o mestre escondeu não é oferecida a nenhum personagem de jogador, seja qual for o sentido dele.
  Um personagem de jogador precisa que o jogador dele também veja quem se move.
- Quem controla o reator (o jogador, ou o mestre por um NPC) ataca, recusa ("Não atacar") ou, para um jogador ausente, o mestre segue sem esperar ("Seguir sem esperar"). O ataque é lido a partir de onde quem se move deixou o alcance, e a cobertura conta dali.
- **O modo do d20.** O ataque tem vantagem ou desvantagem como qualquer outro, lido com quem se move no quadrado que deixou; uma oferta feita à mão lê quem se move onde está.
  Quem pode responder vê o motivo, e uma fonte que o mestre guarda aparece como "Outra fonte". O jogador de quem se move e os demais não leem nenhum dos dois.
  Com dados físicos a folha pede um d20, ou dois quando o modo manda. Se o modo mudou antes de os dados serem enviados, a folha pede o novo número.
- **O turno de quem se move espera** ("Esperando a reação do mestre") até a oferta e o dano do ataque dele estarem resolvidos: o jogador não pode encerrar o turno, agir, atacar, conjurar nem se mover. A espera pela oferta em si não prende o mestre: ele continua podendo agir, mover e encerrar esse turno, o que pula as ofertas. Mas enquanto um ataque já anunciado por uma oferta espera uma resposta (sobre o dado dele, ou de uma reação a ele), essa resposta vem primeiro também para o mestre: ele não pode encerrar o turno antes dela, e enquanto o que espera é uma reação ele também não pode agir, embora ainda possa mover as peças. Ele mesmo pode dar essa resposta. Uma oferta que ninguém pode mais responder é pulada sozinha.
- Se o ataque leva quem se move a 0 PV, ele volta para onde saiu do alcance.
- O mestre também pode oferecer um por conta própria ("Oferecer ataque de oportunidade"), para um alcance que o app não viu, com mapa ou sem; valem as mesmas regras, menos os lugares e o Flyby de quem se move: alcance, quadrado, luz e paredes são a palavra do mestre, e o alcance de um sentido conta quando os dois estão no mapa. Na névoa, o jogador do reator ainda precisa ver quem se move para ser perguntado; senão o mestre retira a oferta ou segue sem esperar.
  Uma oferta à mão para um NPC cuja reação já foi gasta gera o [aviso do mestre](#o-aviso-do-mestre), e o ataque que responde a ela não é perguntado de novo sobre a mesma regra.
  A oferta é uma linha do menu "Mais ações" do cartão do NPC, com mapa ou sem.
  O painel abre no próprio lugar.
  Num mapa, os candidatos têm um anel.
  A distância é só uma dica.
  Quem decide é sempre o mestre.
- Um jogador lê um aviso antes de um movimento que pode provocar ("Sair do alcance do Goblin 2 pode provocar um ataque de oportunidade"), montado só com o que esse jogador vê, então pode ser diferente das ofertas. Ele conta cada criatura hostil que o jogador vê e que não está visivelmente cega nem incapacitada, com alcance de 1,5 m, e não considera sentidos, esconderijos nem invisibilidade. O aviso do mestre é exato. Um reator escondido provoca do mesmo jeito, e quem se move lê só "Esperando o mestre". Os outros jogadores não veem nada.
- Um movimento que entra numa armadilha que o personagem conhece pergunta "Isso entra no Fosso escondido. Mover assim mesmo?".
- "Desfazer última ação" desfaz movimentos, saltos e a marca de Desengajar. Um movimento cuja oferta foi respondida só pode ser desfeito depois de desfazer a resposta.

**Combate montado** (SRD 5.1, "Mounted Combat").
Um cavaleiro monta ou desmonta de uma montaria disposta de um tamanho acima do seu (um cavaleiro Médio precisa de uma montaria Grande; o pônei e o mastim de Convocar Montaria são pequenos demais para ele).
Montar exige a montaria a até 1,5 m e custa metade do deslocamento do cavaleiro na superfície onde ele está, sem contar a Disparada; desmontar custa o mesmo e pousa num quadrado vizinho livre.
Um movimento comporta uma montada ou uma desmontada.
O jogador monta as próprias criaturas e as montarias que o mestre marcou como "Montaria" do lado do grupo, e o mestre monta qualquer criatura.
Uma criatura sem marca do mestre age por conta própria.
O par ocupa um só lugar, o espaço da montaria, e o turno da montaria continua sendo dela.

- **Montaria adestrada** (a montaria de Convocar Montaria, ou uma marcada como "adestrada") toma a iniciativa do cavaleiro e age logo depois dele, num turno conjunto que termina quando as duas partes terminam.
  Só pode usar Disparada, Desengajar e Esquivar, e o jogador do cavaleiro a move, com o deslocamento e o movimento dela.
  O cavaleiro não se move por conta própria enquanto monta.
- **Montaria independente** mantém a própria iniciativa e o próprio turno, e leva o cavaleiro junto.
- **Desmontada forçada.** Quando a montaria é movida contra a vontade (um empurrão ou uma repulsão) ou o cavaleiro é derrubado, o jogador do cavaleiro faz um teste de resistência de Destreza contra CD 10 (uma janela, como a de concentração da RN-31): se falhar, o cavaleiro cai derrubado a até 1,5 m da montaria.
  O mestre rola pelo cavaleiro NPC.
- **Montaria derrubada ou abatida** abre uma janela de reação para o cavaleiro (RN-31): ele gasta a reação para cair de pé ou cai derrubado a até 1,5 m.
  Uma montaria dispensada pelo conjurador deixa o cavaleiro cair de pé, sem janela.
- **Um ataque de oportunidade** contra o par pode mirar a montaria ou o cavaleiro.
- **Convocar Montaria** (SRD 5.1) dá ao personagem uma só montaria vinculada.
  Uma nova conjuração traz de volta a mesma montaria com os PV cheios, com a forma, o nome e o tipo, e recusa outra forma ou outro tipo.
  "Dispensar" manda a montaria embora e mantém o vínculo, e "Libertar" encerra o vínculo.
  Num combate que tem a montaria, qualquer um dos dois custa a ação do dono; o mestre e a dispensa fora do combate são gratuitos.
  Com 0 PV a montaria desaparece e o vínculo fica, então uma nova conjuração a traz de volta.
  A Inteligência da montaria é no mínimo 6, e nenhum efeito lê um valor menor.
  O conjurador escolhe celestial, feérico ou ínfero; só o dono e o mestre leem a escolha.
  Uma magia que mira só o conjurador também pode alcançar a montaria (`also_steed`) enquanto ele a cavalga: um efeito duradouro cai nos dois, e qualquer outra magia deixa uma nota de texto.
- O jogador lê o vínculo entre duas criaturas só quando vê as duas; uma montaria escondida deixa o cavaleiro como se estivesse sozinho, e nenhum jogador lê a marca do mestre nem a rolagem de outro.

**Esculpir Magias** (SRD 5.1, Escola de Evocação).
Um mago de evocação a partir do nível 2, ao conjurar uma magia de evocação que afeta outras criaturas que ele vê, poupa até 1 + o nível da magia delas (o nível em que é conjurada). Uma criatura poupada passa no teste de resistência sem rolar e não sofre dano quando a magia causaria metade; a linha do teste diz "Esculpir Magias".
O conjurador nunca está entre elas, e só podem ser nomeadas criaturas que a magia alcança e que o conjurador vê.

**Evasão** (SRD 5.1, Monge 7 e Ladino 7; também a escolha Defesa de Caçador Superior do patrulheiro e a característica Evasão de uma criatura).
Num teste de resistência de Destreza que causa metade do dano em caso de sucesso, uma criatura com Evasão não sofre dano se passa e sofre metade se falha.
Vale para o teste de uma magia, o de uma armadilha e o do agressor contra Repreensão Infernal, e não enquanto a criatura está incapacitada (Incapacitado, Paralisado, Petrificado, Atordoado ou Inconsciente).
Outra habilidade, ou um teste que não reduz o dano à metade, não muda.

Veja [Movimento em combate](../../architecture/play/movement.md), [Mapas e a grade](../../architecture/rules-maps.md#grid) e [Desenho do combate](../../design/combat.md).

## RN-22: Condições e concentração

O app marca as condições (derrubado, envenenado...) e a concentração, e lembra a mesa quando uma regra se aplica.
Ele aplica sozinho só a velocidade 0 das condições que a definem (agarrado, impedido, paralisado, petrificado, atordoado, inconsciente) e a vantagem ou desvantagem que elas dão às jogadas de ataque e aos testes de resistência de Destreza do impedido.
Todo outro efeito de uma condição fica por conta do mestre; o diálogo "Mudar condições" avisa isso.
Quem fica inconsciente, e o personagem de jogador que cai a 0 PV num combate, também fica Derrubado, e continua assim ao acordar ou ser curado até a criatura se levantar (SRD 5.1, Unconscious). O mestre pode tirar.
Uma criatura invisível contornada pelo Fogo das Fadas não ganha nada por estar invisível, como atacante ou alvo: nem nas jogadas de ataque, nem contra uma Esquiva, nem nas reações.
O esconderijo de uma criatura contornada continua contando.
As vantagens em testes de resistência que valem contra um tipo de fonte (as raciais: a Bravura do halfling contra ficar amedrontado, o Ancestral Feérico do elfo contra ficar enfeitiçado, a Esperteza Gnômica do gnomo em testes de Inteligência, Sabedoria e Carisma contra magia, a Resiliência Anã do anão contra veneno; e as de uma característica da mesa ou de um item mágico, como o Manto de resistência a magia contra magia) se aplicam sozinhas quando o app sabe contra o que é o teste: o de uma magia (magia, e veneno, encanto ou medo quando a magia causa ou impõe), o de um efeito que dura (magia, se for de uma magia, mais o que o efeito dá) e o de uma armadilha (veneno, encanto, medo), e o cartão da rolagem diz qual característica ou item dá a vantagem. Um teste sem fonte conhecida (o de concentração, um teste que o mestre pede) mantém o lembrete da ficha, e o mestre decide.
O mestre define as condições de um combatente e encerra a concentração; o jogador encerra só a concentração do próprio personagem.
Uma condição com duas fontes (um efeito e uma marca do mestre, uma armadilha, uma agarrada, um empurrão, a visão de um familiar) acaba com a última delas.
Os demais leem uma condição que também se sustenta sozinha como se nenhum efeito a desse, e a lista do mestre mostra os dois cartões, em que encerrar "Do mestre" tira só a marca.
Tirar uma condição da lista do mestre encerra todas as fontes dela.
Uma cura encerra todas as fontes da condição que ela cura, inclusive um efeito que a dá. Enquanto um efeito deixa a criatura Derrubada, ela não pode se levantar; sem um efeito assim, levantar-se tira a condição.

O mestre pode tirar o personagem de um jogador de um combate em andamento, mesmo com 0 PV.
Ele leva o que teria no fim do combate: os efeitos com o tempo que resta e a concentração; um efeito sob uma concentração cujo conjurador caiu ou não guarda efeitos, como um monstro, acaba.
O que ele pôs nos outros continua neles com o tempo que resta, uma contagem que corria no turno dele passa a correr no turno de quem foi afetado, e uma concentração que segue mantém os efeitos que segurava (a Marca do Caçador sai com quem a fez); o que dura até um turno dele acaba, mesmo sob essa concentração, e também o que era mantido por uma concentração que não segue. As áreas dele acabam e soltam quem seguravam.
As criaturas dele, inclusive a própria montaria, saem junto; outra montaria fica, quem o montava fica no chão, as agarradas dele acabam e as perguntas abertas se fecham, devolvendo uma Inspiração gasta numa delas.
Um dano ainda por resolver que o cite, ou cite uma dessas criaturas, é resolvido antes. Ele pode voltar como uma entrada tardia.

Num combate em andamento, cada "Encerrar" de um efeito, "Tirar de um alvo" e "Encerrar zona" do mestre é um passo do "Desfazer": o que acabou volta a estar lá como estava.
O "Desfazer" do mestre volta a retirada de um combate em andamento num passo só: quem saiu, com as criaturas dele, volta a estar lá como estava, e o turno também.
Ele é recusado, dizendo quem e nenhum número, quando o que saiu mudou desde então, ou quando o combate acabou.
A retirada de um combatente escondido e o desfazer dela são só do mestre ([os casos](../../architecture/play/undo.md#a-removal-from-a-running-fight)).
O registro diz "<nome> saiu do combate.": a todos quando é o personagem de um jogador ou uma criatura que os jogadores veem, só ao mestre quando é uma que ele mantém escondida. Seja quem for, também um NPC, um monstro ou uma criatura que saiu junto com um personagem, as linhas escritas antes continuam iguais para cada leitor: o nome fica, e uma criatura que estava escondida quando saiu continua sem nome para os jogadores. Os destaques do combate e o resumo da sessão contam essas criaturas e personagens como se não tivessem saído. O mesmo vale para uma criatura que o próprio jogador dispensa na luta, sem linha nenhuma no registro.
A linha também diz o nome das criaturas que saíram com o personagem de um jogador, a todos que a leem, a tela da mesa inclusive.
Enquanto o combate corre, o mestre e o jogador daquele personagem sabem quem saiu (e com quais criaturas) até ele estar no combate de novo; o mestre continua sabendo depois do fim, para saber quem recebe XP.

Quem vê um combatente lê que ele está concentrando.
O mestre e o jogador do próprio combatente leem o nome da magia.
Os demais leem o nome se ele é do grupo e não o leem se é inimigo, até o mestre escolher para aquele combatente.
Até lá, os demais não leem o nome de uma concentração enquanto ela mantém um efeito que o mestre escondeu.
A escolha do mestre vale até o fim do combate, inclusive nas concentrações seguintes.
A concentração de uma magia preparada é lida só pelo mestre e pelo jogador de quem a preparou (RN-10).
Quando um personagem concentrado leva dano, o jogo pede ao dono o teste de resistência de concentração: Constituição contra CD 10 ou metade do dano, o que for maior (RN-31).
O "Desfazer" do mestre volta um teste respondido e devolve a concentração que a falha encerrou ([RN-02](#rn-02-pv-e-espaços-de-magia)).
O teste de concentração conta o golpe inteiro, inclusive o que os PV temporários absorveram.
Uma característica da mesa pode dar vantagem nesse teste, e em nenhum outro; o app a aplica ("Manter a concentração: vantagem"), e uma desvantagem a anula.
A linha do teste de concentração no registro diz o nome da magia ao mestre e ao jogador de quem fez o teste; os demais leem que a concentração foi mantida, sem o nome, e não têm linha de um teste que falhou.
Uma magia que causa dois tipos de dano gera um só lembrete por conjuração, a partir da soma do que acertou.
O cartão do mestre diz "Teste de Constituição, 22 de dano, CD 11", com o dano inteiro do golpe; ninguém mais lê a CD.
Num combate, um dano de "Dano/Cura" no personagem de um jogador pede o teste por si. Outros pontos de vida que o mestre tira à mão (de um NPC ou uma criatura, ou por "Valor exato" ou "Ajustar") não pedem teste por si, porque a mesma mão conserta enganos: o mestre lê a CD e pode pedir o teste, que o dono responde como depois de qualquer dano (para um NPC ou uma criatura o app rola, a não ser que ele tenha Resistência Lendária para escolher). Só o mestre lê essa CD.
O dano de uma armadilha que esperava o mestre fora do combate, aplicado com o personagem no combate aberto, dá a ele a CD também da concentração que o combate guarda, e ele pode pedir o teste assim que o combate estiver em andamento.
Fora de um combate não há janela de teste: a correção de pontos de vida do mestre e o dano de armadilha que ele aplica dão a ele a CD, sobre o mesmo golpe inteiro (pontos de vida, pontos de vida temporários e os da fera na Forma Selvagem), e ninguém mais a lê. Uma cura ou uma correção para cima não pede nada, e com 0 pontos de vida a concentração acaba sem teste.
Um druida que fica inconsciente volta à própria forma, seja o que for que deu a condição, num combate e fora dele (SRD 5.1, Forma Selvagem). Uma armadilha fora de um combate só anota a condição para a mesa, então não encerra a forma. Onde o mestre pode desfazer o que deu a condição (num combate: a lista de condições, uma magia, uma armadilha), o "desfazer" tira a condição e não devolve a forma. Um efeito adicionado à mão, e tudo o que acontece fora de um combate, não tem "desfazer". Um druida caído ou incapacitado não pode assumir uma forma, num combate ou fora dele. Um druida paralisado ou atordoado ainda pode permanecer na forma em que está, o que não usa a ação. Fora de um combate, um efeito que o mestre esconde não impede a chamada do jogador.
Conjurar uma segunda magia de concentração encerra a primeira, e o registro diz que ela terminou; qual era a magia é lido pelo mestre e pelo jogador de quem conjurou.
Uma magia que só prende quem falha no teste ou é atingido (Imobilizar Pessoa, Raio do Enfraquecimento) deixa de pedir concentração quando não prende ninguém, na conjuração ou num teste posterior.
O espaço de magia continua gasto, e uma magia que o app só narra mantém a concentração.
Quem lê a linha da conjuração lê a linha que diz que ela terminou, seja o que for que estivesse na área; a linha do fim de um conjurador escondido é só do mestre.
A concentração não acaba com o combate: um personagem ou um NPC único que ainda se concentra numa magia quando o combate termina continua com ela (RN-32).
Uma magia preparada mantém a concentração até ser liberada ou perdida (RN-31): preparar uma magia encerra outra concentração, e o fim da concentração faz perder a magia.
Uma magia, ou o mestre, que encerra a concentração de uma magia de invocação (Conjurar Animais) dispensa as criaturas da conjuração de um personagem de jogador.
A invocação de um NPC só é registrada ([RN-29](#rn-29-monstros-no-combate)), então os monstros que o mestre adicionou por ela ficam.
O acerto que uma delas já fez mantém o dano: as mesmas pessoas o rolam, aplicam ou descartam depois que a criatura saiu, seja de quem for a vez.
Uma reação que o acerto dela já perguntou (Escudo Arcano) ainda é respondida. Uma perguntada na rolagem do dano (Esquiva Sobrenatural, Palavras de Interrupção) se fecha, e o dano cai como foi rolado. Um dano rolado depois que a criatura saiu não pergunta nenhuma.
O "desfazer" do mestre devolve a concentração e as mesmas criaturas.
Um conjurador que fica incapacitado perde a concentração, seja o que for que deu a condição: o mestre, uma magia, uma criatura, uma armadilha ou um efeito (SRD 5.1).
Uma magia, uma criatura ou uma armadilha não dá a condição a uma criatura imune a ela, que continua concentrada; as condições que o mestre marca só levam em conta a imunidade que um efeito dá (Heroísmo, contra Amedrontado), e um efeito que o mestre acrescenta, ou dado fora de um combate, não leva nenhuma em conta.
Uma criatura amedrontada tem desvantagem nos ataques e nos testes de habilidade, as disputas entre eles, só enquanto uma fonte do medo está à vista (SRD 5.1).
Cega, uma fonte que ela não pode ver e uma escondida que ela não notou estão fora de vista, com ou sem mapa.
Nuvens e a Escuridão mágica escondem uma fonte em qualquer mapa; paredes e escuridão a escondem num mapa com névoa de guerra. Uma fonte que caiu ou saiu do combate não conta mais.
Sem fonte registrada (uma condição marcada pelo mestre) a desvantagem continua, e também fora de um combate.
O passo ou o salto de um jogador, ou o passo de uma montaria que o jogador conduz, que terminaria mais perto de uma fonte que a criatura amedrontada vê é recusado, seja a amedrontada quem se move ou quem cavalga: os quadrados continuam oferecidos e o movimento é recusado. O mestre move qualquer um, e um empurrão ou arrasto nunca é recusado.
A rolagem diz o nome da fonte a quem a vê ("Amedrontado por Múmia"); uma fonte que ele não vê aparece como "Outra fonte".
De onde vem uma condição só é lido por quem lê aquela condição, e só enquanto a fonte está no combate e ele a vê.
Num combate, quando a mudança que deu a condição tem "desfazer" (as condições que o mestre marca, uma magia, uma armadilha), desfazê-la traz de volta a concentração com os efeitos, as áreas, as criaturas e a Marca do Caçador; uma mudança sem "desfazer" (um efeito que o mestre acrescenta, o efeito de um golpe de criatura aplicado num acerto) não traz nada de volta.
Fora de um combate, o mestre ou uma magia que incapacita um personagem encerra a magia em que ele se concentra, uma conjuração demorada falha, e tirar a condição não traz nada de volta.

Um ataque que deixa um efeito em quem acerta (Raio de Gelo, Toque Chocante, Toque Arrepiante, Raio Guiador, Flecha Ácida) só o coloca quando nenhuma reação pode mais transformar o acerto em erro.
Uma magia que força um teste de resistência mais tarde (Nevasca, Terremoto) rola os testes e o dano quando é conjurada; o mestre chama os testes seguintes. Espíritos Guardiões, Raio Lunar, Névoa Mortal, Teia, Área Escorregadia, Constrição, Névoa Fétida, Crescer Espinhos, Muralha de Fogo e Esfera Flamejante são a exceção: o app mantém a área delas e chama os testes seguintes sozinho (RN-37).
O Toque Vampírico ataca uma criatura ao alcance quando é conjurado, e cura quem conjura em metade do dano causado.
O registro mostra a cura, e o desfazer do mestre a devolve.
O resultado da conjuração diz o que o mestre aplica nos turnos seguintes, como os ataques da Lâmina Flamejante e do Toque Vampírico, feitos como uma ação, a mordida do Cão Fiel e o novo alvo do Ataque Visual.
O app não os repete.
Portal e Semiplano deixam ao mestre o portal, o plano e a criatura chamada pelo nome (Portal), a porta, a sala e o que fica nela (Semiplano).

As condições são públicas ou da classe do dono.
As públicas são legíveis por todos.
As da classe do dono (enfeitiçado, surdo, exaustão, amedrontado, invisível, envenenado) são legíveis só pelo jogador do personagem e pelo mestre.
Uma exceção: quem ataca uma criatura invisível lê que ela está invisível como o motivo da rolagem, com arma ou com ataque de magia, nas opções antes da rolagem e no resultado dela; ninguém mais lê, e um efeito que o mestre escondeu continua como "Outra fonte".
Fora isso, outro jogador nunca lê a chave nem o nome delas, no combate, num rótulo ou no registro; um efeito que dá Envenenado e Derrubado aparece como "Derrubado" para os demais.
As condições de um combatente escondido não chegam a nenhum jogador (RN-10, RN-20).

Sono e Leque Cromático alcançam as criaturas a partir da que tem menos PV atuais, enquanto durar a soma que rolam.
Sono deixa cada criatura alcançada inconsciente por um minuto, e quem sofre dano acorda, só ele.
Leque Cromático deixa cada uma cega até o começo do próximo turno do conjurador; o dano não encerra a cegueira.
Os dois ignoram a criatura que está inconsciente ou com 0 PV.
Sono ignora também os mortos-vivos, quem é imune a ser enfeitiçado e quem tem Ancestral Feérico.
Leque Cromático ignora também quem não enxerga: quem já está cego ou é imune a ficar cego.
Quem é ignorado não gasta nada da soma.
O efeito de cada criatura é só dela: o mestre encerra um e os outros continuam ([Efeitos que duram](#efeitos-que-duram)).
Quem lê por que uma criatura foi ignorada está na [RN-20](#rn-20-o-que-o-jogador-vê-dos-inimigos-no-combate).

### Efeitos que duram

Uma magia ou o mestre põe um efeito num personagem, num NPC, numa criatura ou num monstro: uma condição com fim, um bônus ou uma penalidade nas jogadas, na classe de armadura ou na velocidade, uma ação extra, um teste de resistência que se repete (SRD 5.1, "Duration", "Conditions", "Combining Magical Effects").
Um efeito é um registro só, que pertence ao alvo, dentro e fora de um combate.
Um personagem que entra num combate ou sai dele leva os efeitos junto, sem cópia e sem perda.
O personagem de um jogador mantém seus efeitos depois de um combate, e também um NPC com nome que está no combate uma vez só.
Os efeitos sobre um monstro do bestiário e sobre cópias de um mesmo NPC terminam com o combate, e um novo combate nunca os começa com o que um anterior deixou.
Quando um combate termina, um efeito sob concentração não fica no personagem se o conjurador caiu ou não guarda efeitos, como um monstro ou uma cópia de um NPC.
Um efeito acrescentado sem conjurador fica.
Um NPC com nome que sai de um combate em andamento leva o que tem, e o mestre encerra esse efeito à mão.
Uma condição que um teste falho dá por mais de um minuto, ou até uma cura, fica no personagem que mantém seus efeitos (RN-39).

- **Um só tempo de jogo.** Uma rodada tem 6 segundos, dentro e fora de um combate: 1 minuto são 10 rodadas, 1 hora são 600. Fora de um combate não há relógio correndo. O tempo de jogo só anda quando o mestre o move ("Passar o tempo"), quando uma conjuração leva tempo, ou num descanso (um descanso curto é 1 hora, um descanso longo 8 horas). O cartão diz "Dura 1 minuto", nunca uma hora do dia. Entrar num combate converte os segundos que restam em rodadas inteiras, arredondando para baixo. Sair dele devolve ao tempo de jogo as rodadas que sobraram. Um efeito preso a um turno que nunca chega termina com o fim do combate. Um descanso longo encerra os efeitos que duram até um.
- **O relógio num combate.** Um efeito termina no início ou no fim do turno que ele nomeia, e o cartão diz "Restam N rodadas". No fim de um turno, os efeitos que pedem um teste de resistência abrem uma janela de reação cada um (RN-31), o turno espera por elas, e então termina o que acaba naquele turno. No início de um turno, termina o que acaba no início, um efeito que causa dano rola esse dano uma vez para cada criatura, e abrem-se os testes de início de turno. Uma janela se fecha sozinha quando o efeito dela termina antes.
  Um efeito preso ao turno de um personagem que espera a iniciativa termina no mais tardar quando a rodada seguinte começa, ou com o primeiro turno desse personagem.
- **Concentração.** Uma magia de concentração guarda seus efeitos como uma só conjuração: quando o conjurador para (incapacitado, com 0 pontos de vida, ou conjurando outra magia de concentração), todos terminam juntos. A mesma magia no mesmo alvo não se acumula: a nova substitui a antiga. O "Desfazer" do mestre sobre o que os encerrou traz todos de volta.
- **Jogadas.** Os efeitos sobre um personagem contam em toda jogada que ele faz: ataques, testes de resistência e testes em combate e, fora dele, os testes de uma cena, a dica de um quebra-cabeça, a busca de armadilha, os testes de resistência que uma cena pede, e os testes e testes de resistência que o mestre pede ("Pedir um teste"), rolados pelo jogador ou pelo mestre. As fontes de uma jogada listam cada efeito ("Bênção +1d4: 3"); o que um efeito escondido pelo mestre soma aparece como "Outra fonte". Um efeito de um só uso termina quando a jogada é gravada, não enquanto ela espera uma resposta, e um teste de resistência que falha sem dado não soma nem gasta nada. Um jogador com dados físicos digita as faces do dado extra.
- **Exemplos que o app aplica.** Bênção e Perdição (um d4 nas jogadas de ataque e nos testes de resistência, também nos de armadilha e de concentração), Velocidade (vantagem nos testes de resistência de Destreza, +2 de classe de armadura, velocidade dobrada, uma ação extra e um turno de letargia no fim), Imobilizar Pessoa e Riso Histérico (paralisia ou derrubado, com teste de resistência repetido), Fogo das Fadas, Teia, Passos sem Pegadas, Passos Longos, Escudo da Fé, Orientação e Resistência (gastas pela primeira jogada a que se somam), Aprimorar Habilidade, Heroísmo e Zombaria Viciosa (um alvo que não ouve é poupado e o jogador lê só que nada aconteceu; desvantagem na próxima jogada de ataque do alvo; a jogada gasta o efeito, e suas fontes dizem "Zombaria Viciosa: desvantagem neste ataque"). Armadura Arcana (classe de armadura base 13 + Destreza) acompanha a armadura equipada, e a armadura que só é carregada conta como nenhuma armadura, também para a Defesa sem Armadura. Ela termina com um descanso longo, com o tempo dela, ou ao vestir uma armadura. Ela não pega numa criatura que veste armadura, qualquer que seja o jeito de conjurá-la: fora de um combate a conjuração é recusada com o motivo, em combate o alvo lê sem efeito para o mestre, e um efeito que o mestre adiciona é recusado quando nenhum alvo pode recebê-lo.
- **Magias que mudam uma jogada ou um número.**
  Depois da conjuração, o mestre, o jogador de quem conjurou e o jogador do alvo leem uma linha para cada alvo dizendo o que a magia fez; a linha da conjuração no registro de combate diz o nome da magia e nenhum número.
  Um NPC fora de um combate não guarda efeito, e a linha dele diz que o mestre o aplica.
  - **Invisibilidade**: os alvos ficam invisíveis, um alvo a mais para cada nível de espaço acima do 2º.
    Ela acaba para o alvo que atacar (qualquer jogada de ataque, acertando ou errando, Agarrar ou Empurrar) ou conjurar uma magia, só para ele, e o ataque que a encerra mantém a vantagem.
    A magia a encerra de qualquer jeito que seja conjurada no app, em combate ou fora dele, inclusive a invocação feita pela ficha; a invocação de uma característica não é magia e não encerra nada.
    Um Revivificar que espera o mestre a encerra quando o mestre confirma, não quando é pedido; uma recusa não encerra nada.
    A concentração acaba com o último alvo.
    Uma ação que só pede um teste de resistência não a encerra.
    A Invisibilidade Maior nunca acaba assim, e a condição invisível que o mestre marcou à mão é o mestre quem encerra.
  - **Nublar**: as jogadas de ataque contra quem conjurou têm desvantagem, menos as de um atacante cego ou cuja percepção às cegas, visão verdadeira ou sentido sísmico o alcance; sem mapa, todos esses sentidos alcançam.
    Todos leem "Nublado".
  - **Reflexos**: três reflexos, sem concentração.
    Antes do d20 de cada ataque com arma ou de magia (cada raio por si), outro d20 manda o ataque para um reflexo: 6, 8 ou 11 ou mais com três, dois ou um restantes.
    A classe de armadura de um reflexo é 10 + o modificador de Destreza; acertá-lo o desfaz e não faz mais nada, e a ação, a munição e a Ajuda são gastas.
    Áreas, testes de resistência, Mísseis Mágicos e armadilhas ignoram os reflexos, assim como um atacante cego ou com um dos sentidos de Nublar.
    A magia acaba com o último reflexo.
    Todos leem quantos restam; o d20 dos reflexos e o número que ele precisa são lidos pelo mestre e pelo jogador do atacante, e ninguém lê a classe de armadura de um reflexo.
    Quem lê os reflexos de um ataque é decidido quando o d20 deles é rolado.
  - **Arma Mágica**: +1 no ataque e no dano com um espaço de 2º nível, +2 com um de 4º, +3 com um de 6º, e o dano conta como mágico.
    Só pega uma arma que ainda não é mágica, nunca um ataque desarmado, uma arma natural, um ataque de forma de fera ou munição solta.
    Ela fica com o personagem em quem foi conjurada; se a arma mudar de mãos, o mestre ajusta.
    Só o mestre a conjura na arma de um NPC.
  - **Pele de Árvore**: a classe de armadura nunca fica abaixo de 16, com a cobertura e os bônus dentro desse número.
    O jogador de quem a tem e o mestre leem "CA mínima 16", e o jogador de quem a conjurou também, no resultado da conjuração; os outros leem só o nome.
  - **Proteção contra o Bem e Mal**: aberrações, celestiais, elementais, fadas, ínferos e mortos-vivos, pela ficha de monstro, atacam o alvo com desvantagem e não podem deixá-lo enfeitiçado nem amedrontado.
    Uma condição que o mestre marca à mão sempre pega.
    Um novo teste de resistência para deixar de estar enfeitiçado ou amedrontado por um deles tem vantagem quando o efeito sabe quem o conjurou.
    A possessão está escrita no cartão e é o mestre quem julga.
  - **Patas de Aranha**: o deslocamento de escalada é o maior entre o da própria criatura e o deslocamento normal dela; um deslocamento normal de 0 não dá nenhum.
    Paredes e tetos ficam com o mestre.
- **Toque Arrepiante e Raio Guiador** (SRD 5.1). Uma criatura atingida por Toque Arrepiante não recupera pontos de vida até o início do próximo turno de quem conjurou: a cura, a poção ou o uso é gasto e dá 0, e um 20 natural num teste contra a morte conta como um sucesso. Pontos de vida temporários, o aumento de Ajuda e a correção do mestre continuam valendo. Uma criatura atingida por Raio Guiador dá vantagem à próxima jogada de ataque contra ela, feita antes do fim do próximo turno de quem conjurou; essa jogada a gasta, acerte ou erre, e o "desfazer" do mestre a devolve. Os dois efeitos são públicos; um que o mestre esconde não diz nada ao jogador, e a vantagem aparece como "Outra fonte".
- **Enfeitiçar Pessoa e Amizade Animal** (SRD 5.1). Uma falha no teste de resistência deixa a criatura Enfeitiçada pelo tempo da magia (1 hora para Enfeitiçar Pessoa, 24 horas para Amizade Animal: rodadas num combate, tempo de jogo depois dele): o encanto acaba com esse tempo, quando o mestre o encerra ou com um dano. Enfeitiçar Pessoa pega humanoides, e um alvo que está lutando contra o conjurador (no outro lado, num combate em andamento) faz o teste com vantagem; o mestre muda uma criatura de lado como sempre. Amizade Animal pega feras de Inteligência 3 ou menos e não dá vantagem. Cada uma pega uma criatura a mais por nível de espaço acima do 1º. Dano acima de 0 de alguém do lado do conjurador (quem ataca, ou quem conjurou a magia ou a zona que causou o dano) encerra o encanto só naquela criatura; uma armadilha, uma queda e a correção do mestre não encerram, e o "desfazer" do dano o devolve. Um conjurador que saiu do combate não tem lado, então nenhum dano encerra o encanto. Uma criatura que a magia não pega aparece sem efeito, e só o mestre lê o motivo. O cartão de Enfeitiçar Pessoa diz que a criatura sabe que foi enfeitiçada quando a magia acaba.
- **Magias que prendem uma criatura** (SRD 5.1). Cegueira/Surdez deixa a criatura Cega ou Surda, uma escolha feita na conjuração para todos os alvos (guardada por uma magia preparada; cego é público, surdo é do jogador da criatura e do mestre), com teste de Constituição no fim de cada turno dela e uma criatura a mais por nível de espaço acima do 2º. Medo deixa Amedrontado com teste de Sabedoria no fim do turno, que o cartão diz ser só de quem não vê quem conjurou (o app não pergunta nada sobre visão). Padrão Hipnótico deixa Enfeitiçado e Incapacitado sem deslocamento, acaba com qualquer dano naquela criatura, ignora quem é imune a ser enfeitiçado (só o mestre lê o motivo). Lentidão pega até seis criaturas: metade do deslocamento, −2 na classe de armadura, −2 só nos testes de resistência de Destreza, sem reações e com teste de Sabedoria no fim do turno; o limite de ações é uma linha. Um acerto do Raio do Enfraquecimento prende o alvo com teste de Constituição no fim do turno; a metade do dano é uma linha e o app não divide nada. Medo, Padrão Hipnótico, Lentidão e o Raio são de concentração. Passos sem Pegadas pega as criaturas que o conjurador escolher a até 9 m (pelo menos uma e até 10; um jogador não escolhe uma atrás de cobertura total), dá +10 em Destreza (Furtividade) e diz que não deixam rastros. Um teste que passa não deixa nada. Um aumento e uma redução do deslocamento valem os dois (Velocidade e Lentidão deixam o deslocamento como era); de dois aumentos só vale o maior, de duas reduções a menor. **Quem lê o quê:** de uma criatura que vê, quem não a joga lê só o rótulo (Lentidão "Lento", Medo "Amedrontado", Raio do Enfraquecimento "Enfraquecido", Cegueira "Cego", Padrão Hipnótico "Incapacitado", nunca Enfeitiçado), nunca os números, quem conjurou, a CD ou o fim, que o mestre e o jogador da própria criatura leem. De uma criatura que não vê, ou de um efeito que o mestre escondeu ou deu só ao dono, não lê nada, e a fonte de uma rolagem diz "Outra fonte". A tela da mesa não mostra efeito de ninguém. O rótulo de Medo é do efeito: a condição Amedrontado, vinda de qualquer outra fonte, continua sendo do jogador da criatura e do mestre. Surdo também.
- **Testes de resistência que um efeito pede de novo.** O dono do alvo recebe uma janela de reação. Um teste de resistência de um NPC ou da criatura de um personagem, ou de um jogador que escolheu "Deixar o mestre rolar por mim", é um cartão do lado do mestre: o mestre rola no app, digita um dado físico ou, como opção da mesa e após uma confirmação, pula o teste. Uma criatura derrotada não deve teste de resistência. Quando o efeito impõe uma condição ao teste (Medo: só repete quem não vê quem conjurou), quem rola pode deixá-lo sem rolar, o jogador para o próprio personagem também ("Vejo quem conjurou: não rolar"; no cartão do mestre, "Vê quem conjurou: não rola", sem confirmação, porque é a regra do efeito): o efeito continua, a pergunta se fecha, e o registro e o desfazer tratam como o pulo do mestre. O app não pergunta nada sobre visão. Um jogador que não pode ler o efeito não recebe essa resposta, nem um cujo d20 desse teste espera uma pergunta.
- **Armadura sem proficiência** (SRD 5.1, "Armor"). Um personagem que veste uma armadura, ou leva um escudo, sem ter proficiência nela tem desvantagem em todo teste de habilidade, teste de resistência e jogada de ataque que usa Força ou Destreza, e não pode conjurar magias. A ficha avisa ("Armadura sem proficiência", "Escudo sem proficiência"); no combate a jogada lista "Armadura sem proficiência" entre os motivos, e as magias e os truques com jogada de ataque mostram "Armadura ou escudo sem proficiência" como o motivo de estarem desligados. Um ataque de magia usa a habilidade de conjuração, então a desvantagem não o atinge, mas a magia é recusada de qualquer jeito. Só atinge o personagem de um jogador: um PdM ou uma criatura com ficha de monstro tem proficiência no que veste, então nada disso vem de uma ficha de monstro (nem de um druida em forma de fera). Só as jogadas de Força e Destreza têm a desvantagem: um teste de resistência de Constituição (a concentração inclusive) e qualquer teste de Sabedoria, Inteligência ou Carisma nunca têm. Um escudo ao lado de uma arma de duas mãos não está em uso e não conta. Tirar a peça desfaz as duas coisas.
- **Exaustão** (SRD 5.1, Conditions), níveis de 1 a 6 em toda criatura: desvantagem em testes de habilidade (1), velocidade pela metade (2), desvantagem em jogadas de ataque e testes de resistência (3), máximo de pontos de vida pela metade (4), velocidade 0 (5), morte (6). Baixar um nível nunca cura. No nível 6, o mestre confirma a morte. Um descanso longo com comida e bebida baixa em 1 o nível de cada personagem que descansou e começou o descanso com pelo menos 1 PV; o mestre desliga isso com "Sem comida ou bebida".
- **O que os jogadores leem (RN-10, RN-20).** O mestre escolhe, por efeito, se os jogadores o veem ("Os jogadores veem este efeito"), quem o lê ("Todos os jogadores" ou "Só o dono do alvo") e um rótulo de até 30 caracteres. Um efeito que o mestre esconde é só dele em todos os canais: o cartão, os rótulos da ordem, o registro, as opções do turno e, numa jogada, a fonte diz "Outra fonte". A CD do efeito de um NPC não chega a nenhum jogador, exceto àquele cuja criatura faz o teste dele quando a mesa mostra a CD dos testes de resistência (RN-24). O efeito de acerto de uma magia que faz um NPC rolar um teste de resistência segue a mesma ideia: o público da magia decide quem lê a magia, nunca se o jogador que fez o golpe fica sabendo o que o golpe fez. Esse jogador lê como o teste terminou (passou ou falhou) e a condição que ele deu, mas nunca o dado do NPC, o modificador nem o total. O nome da magia é dele quando foi ele quem a conjurou ou quando o público é "Todos os jogadores"; quando a magia de outro personagem, com público só do dono, está na arma dele, a linha diz "Outra fonte". O mestre lê tudo, e outro jogador não lê nada de um efeito que é só do dono. A lista de efeitos nos personagens que o jogador lê não traz nenhum de NPC. O registro de uma armadilha num combate diz a condição por trás de uma circunstância da rolagem só quando o mestre não esconde o efeito de onde ela vem.
- **O teste de resistência de um efeito que o jogador não pode ler (RN-10).** O jogador lê o atributo e "Outra fonte", como em "Teste de resistência de Sabedoria.".
  Ele lê o próprio modificador, o modo e os dados.
  Um motivo da rolagem que existe por causa do que o efeito é diz "Outra fonte".
  Ele lê se passou no teste, e nada do que passar ou falhar faz.
  Ele não lê a CD, mesmo quando a mesa mostra a CD dos testes de resistência.
  O que um efeito escondido adiciona com um teste falho é escondido.
  Qualquer outro efeito adicionado tem o público da sua própria entrada no catálogo.
  Se o mestre restringiu à mão o público do primeiro efeito, o que ele adiciona mantém esse público menor.
  O mestre lê tudo.
- **O mestre.** "Adicionar um efeito" (magia, efeito ou condição; alvos; conjurador; duração), "Mudar a duração" e "Encerrar" funcionam num combate ("Encerrar" também fora dele, para um efeito ou para uma concentração inteira). Fora de um combate, um efeito vem de uma magia conjurada ali (RN-32) ou do mestre que o dá a um personagem. Uma magia que pede um teste de resistência (Perdição, Imobilizar Pessoa) não tem efeito fora de um combate.

A ficha ao vivo de um jogador mostra "Seus efeitos" (nome, conjurador, o que faz, "Restam N rodadas" ou "Dura 1 minuto", e o teste de resistência que pede, e a CD dele só quando a mesa mostra a CD dos testes de resistência, RN-24) e um rótulo "Exaustão N", só para os personagens do próprio jogador.
O combate do mestre tem "Efeitos em jogo".
Como é construído: [Arquitetura](../../architecture/play/lasting-effects.md) e [regras e combate](../../architecture/rules-combat.md).

## RN-23: Conteúdo da mesa

O mestre cadastra classes, subclasses, raças, sub-raças, antecedentes, magias, talentos, opções, características de classe, armas e criaturas que valem só na campanha dele, ao lado do SRD 5.1.
Os membros leem o conteúdo da campanha, menos as criaturas; só o mestre escreve.

- **Uma mudança vale na hora, inclusive nas fichas travadas.** A ficha recalcula, e o que ficou fora das regras aparece nela como um aviso ("A classe mudou") com as frases exatas, sem bloquear outras edições. Só o dono e o mestre o leem. Ele some sozinho quando o que diz é corrigido. Só os donos das fichas que usam a entrada alterada são avisados.
- **Nada é apagado.** O mestre arquiva e desarquiva; não existe "Apagar". Uma entrada arquivada continua funcionando nas fichas que já a usam e deixa de ser oferecida como nova escolha. O mestre também nunca recebe uma entrada arquivada como nova escolha: a tela nomeia a recusa.
- **O conteúdo da mesa nunca executa código.** Os efeitos vêm de um menu fechado (modificador, proficiência, recurso, sentido, modo de jogada, ação, ataque extra, ataque à distância, Forma Selvagem, espaços de magia, escolha, nota, magia concedida, dado de manobra, rolar de novo, sinalizador, ataque natural). Uma característica só com texto sempre vale. O servidor devolve de uma vez todas as violações de uma entrada, cada uma apontando o campo do editor a que pertence, e um salvamento recusado não muda nada.
- **O que os jogadores veem.** Toda opção jogável ligada, inteira (números e efeitos). Eles consultam toda magia ligada em "Magias" ([MR-045](historias.md#mr-045-consultar-as-magias)) e escolhem na ficha só da lista da classe deles (a lista de cada classe pelo nível nela, com multiclasse).
- **Os interruptores.** Em "Opções para os jogadores", o mestre liga ou desliga cada classe, subclasse, raça, sub-raça, antecedente, magia, talento, opção, arma e característica de classe, do SRD e da mesa por igual (um interruptor por opção, quantas fichas a usam, "Ligar todas" e "Desligar todas" por tipo, salvo na hora). Tudo vem ligado por padrão. O que está desligado nunca chega a um jogador em nenhuma leitura; as fichas que já o usam continuam funcionando; uma classe desligada esconde suas subclasses, características e opções, e uma raça desligada suas sub-raças e traços, exceto numa ficha que já tem a original (a ficha mantém o que sua própria raça, classe ou subclasse dá). Uma característica de classe que o mestre desliga é a exceção: ela sai de todas as fichas da sua classe, como se a entrada não existisse. Uma nova escolha de um jogador por uma opção desligada é recusada (na criação, na edição e na subida de nível), uma edição sem relação nunca é, e o mestre nunca é recusado. A ficha de um jogador mantém, ao ser editada ou subir de nível, o que o mestre arquivou ou desligou depois.
  O mestre liga e desliga criaturas no grupo "Criaturas" desta tela.
  O editor de criatura tem o mesmo interruptor.
- **Uma magia da mesa pode invocar criaturas.** Elas são da mesa ou do SRD.
  Seguem as regras das magias de invocação do SRD: o espaço de magia, a concentração, a substituição, a dispensa e o desfazer.
  O número de criaturas pode depender de quem conjura e do espaço usado.
  Uma invocação pode dizer que a ação bônus do dono comanda a criatura, dentro de uma distância (5 a 600 pés) ou sem limite.
  Num combate, essa criatura não tem iniciativa nem turno: fica logo depois do dono e age no turno dele, inclusive no turno em que é criada.
  A economia, os efeitos e as áreas sobre ela contam com o turno do dono; com o dono morto, quando a ordem passa pelo lugar dele.
  Ela não tem reação.
  Uma invocação feita num combate não pede rolagem de iniciativa para ela.
  A primeira coisa que ela faz no turno do dono, andar ou agir, gasta a ação bônus do dono.
  Depois disso ela anda o que o deslocamento permitir e faz uma ação até o turno do dono acabar.
  Ela anda, levanta, ataca e usa as ações em texto da entrada (o "Canhão" tem o "Disparo" e, por exemplo, um clarão de luz).
  "Usar" gasta a ação como um ataque e escreve uma linha com o nome da ação; não rola nada.
  O dono e o mestre leem o texto da ação.
  Ela não tem Disparada, Esquiva, Desengajar, Esconder-se, Ajudar, ação preparada, agarrar, empurrar nem ação extra.
  Nenhuma ordem pode ser dada quando a criatura não pode agir, o dono não pode agir ou está caído, a ação bônus já foi usada ou a criatura passou da distância, e cada caso tem o seu motivo.
  A distância é medida quando a ação bônus é gasta e não de novo; sem mapa nada é medido.
  O mestre que usa os controles da própria criatura gasta como o dono, com um aviso para a ação bônus usada e para a distância.
  Colocar a ficha dela em outro lugar é de graça.
  Quando o dono não tem jogador, o arrasto do mestre no turno é um andar pago e é recusado como o de um jogador; "Mover mesmo assim" coloca a ficha lá e não gasta nada.
  Desfazer o que a criatura fez devolve a ação bônus só quando aquilo foi a primeira coisa.
  Outro jogador lê que a criatura está ali, nunca os pontos de vida, o movimento, a distância nem por que uma ordem é recusada.
  Os jogadores leem as criaturas como em qualquer invocação.
  Quem conjura recebe os nomes das criaturas (sem números) ao escolher quais trazer.
- **Uma habilidade da mesa pode invocar criaturas.** Uma habilidade de classe, subclasse, traço de raça ou antecedente, ou uma habilidade que o mestre adiciona a uma classe como entrada própria, pode trazer criaturas da mesa ou do SRD.
  Elas seguem as mesmas regras de uma magia de invocação: concentração, substituição, dispensa e desfazer.
  A habilidade diz quantas criaturas vêm, quantas ao mesmo tempo, o turno e o que uma nova conjuração faz com as antigas.
  Diz também em quanto tempo conjura e quanto dura.
  A criatura de um personagem cuja invocação da mesa diz um tempo mostra até quando fica ("Fica por até 1 hora.") no cartão, na página e no combate, ao mestre e ao jogador do dono.
  Como a invocação de uma magia, ela pode dizer que a ação bônus do dono comanda a criatura, dentro de uma distância (5 a 600 pés) ou sem limite; num combate, ela fica na ordem e age como aquela.
  Cada conjuração gasta um uso de um recurso da habilidade (ou da classe).
  Os usos voltam pela recarga do próprio recurso.
  O uso paga primeiro.
  A entrada pode dizer o menor círculo de espaço de magia que pode pagar quando o uso acabou.
  Então quem conjura escolhe um espaço normal ou de pacto desse círculo ou maior, e o app o gasta.
  Um círculo maior não muda nada, e `slot()` vale 0 na contagem.
  Um espaço pago assim não é uma magia conjurada, então o limite de magias com ação bônus não o conta.
  O desfazer devolve o uso ou o espaço.
  O jogador lê as criaturas como em qualquer invocação.
  O jogador que não tem nenhuma não lê as criaturas da habilidade na lista da mesa nem na página de uma criatura.
  Quem tem a habilidade lê os nomes das criaturas (sem números) ao escolher quais trazer.
- **A ação de uma característica da mesa pode ser usada na ficha "Usar".**
  A característica pode oferecer opções, e a mesa pode escrever a pergunta sobre elas ("Qual forma"); sem ela, a ficha pergunta "Qual opção".
  Um uso gasta a parte do turno que a característica custa e, quando ela tem um, um uso do seu recurso.
  A linha do registro de um uso diz o que ele custou: "gastou a reação", "gastou 1 uso de Forma Selvagem (restam 2 de 2)".
  O mestre e o jogador de quem usou leem o custo; os outros jogadores leem só que a característica foi usada.
  Uma característica cuja parte do turno já foi gasta gera o [aviso do mestre](#o-aviso-do-mestre) quando o mestre a usa, por um NPC ou pelo personagem de um jogador.
  Um uso de uma vez por turno passa para o mestre sem pergunta, e a linha do registro diz "o mestre usou mesmo assim".
  A Rajada de Golpes antes da ação Atacar passa para ele sem pergunta e sem essa nota.
  Continuam impedindo o mestre: a característica sem usos, a falta de criatura para mirar, o turno de outra criatura (para uma ação) e uma pergunta que espera por ele.
- **As telas abertas acompanham.** Quando o mestre muda o conteúdo ou um interruptor, as telas abertas dos jogadores leem as listas de novo, cada uma com o papel de quem a lê.
- **Uma entrada que as regras recusam fica de fora, e o mestre vê qual e por quê.**
  O resto da campanha continua funcionando.
  A lista do mestre abre com "entradas fora da campanha", cada uma com o lugar e o motivo em palavras simples, e a página da campanha diz quantas são.
  "Corrigir" abre a entrada com o campo marcado, e um alvo que saiu do menu de efeitos aparece como "Um alvo que saiu do menu".
  "Remover" arquiva a entrada, e ela sai da lista.
  A página da entrada também diz "Remover", no lugar de "Arquivar", para uma entrada que está fora.
  Uma entrada viva que depende de um pai arquivado sai junto com ele, porque o mestre não vê nada para ela.
  No celular o mestre lê e remove, e a correção fica no notebook.
  O jogador nunca recebe quais entradas estão fora, quantas são nem por quê.
- **Uma ficha que usa conteúdo da mesa não passa para outra campanha.** Essa verificação espera por copiar personagem e reutilizar NPCs ([MR-021](historias.md#mr-021-copiar-personagem), [MR-022](historias.md#mr-022-reutilizar-npcs)). Copiar conteúdo para outra campanha é [MR-026](historias.md#mr-026-propor-uma-raça-ou-classe-nova), depois do MVP.
- **O alvo de uma magia.** Uma criatura, várias (uma a mais por nível acima, se o mestre quiser), uma área (cone, cubo, cilindro, linha ou esfera, em passos de 1,5 m) ou só quem conjura.
  As mecânicas são opcionais: um ataque ou um teste de resistência, dano (mais dados por nível acima ou por faixa do truque) e cura.
  Em combate, uma magia da mesa passa pela mesma conjuração de uma magia do SRD.
  Uma magia também pode invocar criaturas (a mecânica "Invocar"): uma magia de 1º círculo ou mais só em quem conjura, sem ritual e sem ataque, teste de resistência, dano, cura ou área, paga com o seu espaço de magia.
- **Uma área que a magia mantém no mapa.** Uma magia da mesa com nível pode manter a área enquanto dura, como Raio Lunar e Espíritos Guardiões (RN-37): o mestre escolhe quando ela pega uma criatura (no começo do turno, na primeira entrada, ou os dois) e se ela segue quem conjura. A área é o alvo da própria magia (esfera, cilindro ou cubo), o dano e o teste de resistência são os da magia (uma magia sem teste só causa o dano, que se rola), e o tempo é a duração. Pede exatamente um tipo de dano, nenhum ataque e nenhuma cura, duração com tempo ou concentração, um alcance (ou Pessoal se segue quem conjura). Cada campo errado é recusado no próprio campo, uma frase para cada.
- **Um truque pode ser um ataque com arma corpo a corpo.** O mestre escreve o que ele soma ao ataque (dano no acerto, em uma segunda criatura ou quando o alvo se move), por faixa do truque; a ficha e o turno mostram uma linha para cada arma corpo a corpo que pode fazê-lo. Vale para o truque que o personagem tenha de qualquer forma (pela classe, por uma escolha, ou por raça, talento ou característica que o conceda à vontade). O truque escolhido por uma característica de classe (Pacto do Tomo) usa a habilidade dessa classe. Uma escolha cuja fonte não nomeia habilidade, num personagem sem classe conjuradora, não mostra linha, como um truque de ataque. Uma concessão com limite de usos não mostra linha. O dano "quando o alvo se move" fica como uma marca em quem é atingido, até o começo do próximo turno de quem conjurou: a primeira vez que a criatura se mover por conta própria (não empurrada, puxada, caindo, teleportada, arrastada nem carregada, nem por um movimento lendário, que não gasta deslocamento), a marca é gasta e o dano espera ser rolado pelo jogador de quem conjurou, ou só pelo mestre quando esse jogador não vê a criatura. O cartão desse dano, na tela do mestre, nomeia a magia e diz que a criatura se moveu. Sem mapa, qualquer deslocamento gasto conta, menos um salto em altura.
  O bônus da mesa no dano dos truques entra uma vez no que o próprio truque soma no acerto, nunca no dano da arma: um número fixo aparece nas palavras do truque e nessa parte do dano, um dado aparece na hora de rolar o dano, e um bônus de tipo próprio é uma parte à parte. Um truque que não soma nada ao acerto nesse nível não recebe o bônus.
  A linha gasta a ação inteira, é preparada como magia e nunca é um ataque de oportunidade.
  É o ataque da arma, com o menor dos dois alcances; o acerto soma os dados da magia no nível do personagem, do tipo de dano da magia, dobrados no acerto crítico como os da arma.
  Sem arma corpo a corpo a magia não pode ser conjurada. Uma preparada é liberada como o ataque da arma com a parte da magia. Num truque cujo conteúdo dá dano quando o alvo se move, esse dano espera ser rolado quando a marca é gasta.
  Quando a magia fere uma segunda criatura, o acerto pergunta qual, ou ninguém: uma criatura de pé (acima de 0 pontos de vida, um personagem também) perto do alvo, sem parede entre os dois, aliados incluídos, entre as que o jogador do atacante vê (o mestre, para um NPC). O dano dela é rolado junto com o do acerto, é só dela (com as resistências dela, nunca dobrado num acerto crítico) e aparece na linha do ataque. Nada diz que uma criatura escondida ficou de fora, e o jogador que não viu a segunda criatura lê o ataque sem ela.
- **Uma magia pode deixar um efeito duradouro.**
  Uma magia da mesa pode pôr um efeito nos alvos enquanto dura.
  O efeito é um conjunto de condições e mudanças: um bônus na classe de armadura, nas jogadas de ataque, nos testes de resistência ou nos testes de habilidade (fixo ou um dado), pontos de vida temporários, resistência, imunidade ou vulnerabilidade a um tipo de dano, uma mudança de deslocamento, vantagem ou desvantagem numa jogada.
  Ele dura o que a magia dura: com concentração, acaba quando quem conjura para; sem ela, quando o tempo acaba.
  Ele alcança os alvos da magia: todos, só os que falham no teste de resistência dela, ou só os que o ataque dela acerta.
  Uma magia só em quem conjura afeta quem conjura.
  Um efeito mal formado é recusado no próprio campo.
  O mestre e o jogador do alvo leem o efeito inteiro.
  Os outros jogadores leem só o que a criatura mostra, a condição e não o número por trás.
  Um efeito de quem os jogadores não veem não nomeia ninguém.
  Uma magia só em quem conjura pode fazer do efeito uma aura: ela alcança, a cada jogada, as criaturas dentro do raio no lado escolhido (“aliados” inclui quem conjura, como nas auras aliadas do SRD), dá só o que uma jogada lê, e o jogador lê o bônus dela como o nome da fonte ou "Outra fonte", nunca o raio de uma aura que não é dele.
  O efeito duradouro de uma classe ou característica é um estado do dono.
  Uma magia também pode escrever um efeito no próximo golpe de quem conjura: dano extra no próximo golpe com arma, no próximo golpe corpo a corpo, em cada golpe enquanto concentra, ou em cada golpe no alvo marcado pela magia.
  O mestre escolhe o dado, a quantidade (mais por nível de espaço acima, até um teto, que o mestre pode deixar sem) e o tipo de dano (o do ataque, de arma ou de magia, se não escolher nenhum).
  Pode somar um teste de resistência do alvo do golpe, com as condições de uma falha, até o fim do próximo turno dele ou enquanto a magia durar.
  Assim uma magia da mesa escreve um efeito duradouro nos alvos, um efeito no próximo golpe de quem conjura, ou os dois, e nunca código.
  O dano é oferecido sozinho depois do golpe, dobra num golpe crítico, e um erro mantém o efeito.
  Só no alvo marcado, o mestre pode dizer que vale também em ataque de magia: todo ataque de magia de quem conjura que rola para acertar e acerta essa criatura também leva o dano, e uma magia com teste de resistência nunca leva.
  Sem isso, um ataque de magia não o usa.
  Ele vale só em combate.
  O jogador de quem conjura e o mestre leem o efeito inteiro; os outros jogadores leem o dano como um valor, e um nome só quando o efeito é visível.
- **Classes.** Uma classe da mesa traz a tabela de 20 níveis (bônus de proficiência, características, truques e magias conhecidos, espaços ou espaços de pacto), dado de vida, testes de resistência, perícias, proficiências, os níveis de aumento de habilidade (4, 8, 12, 16 e 19 por padrão) e conjuração (nenhuma, completa, metade ou pacto). O conjurador de um terço é uma subclasse que conjura. O editor de classe começa dos números do servidor. A multiclasse na criação e na subida de nível funciona com classes da mesa, com os pré-requisitos do SRD como aviso na ficha.
- **Raças e sub-raças.** Uma sub-raça da mesa soma os bônus de habilidade e os traços dela aos da raça. Ela pode, em vez disso, substituir alguns traços da raça, ou todos os bônus de habilidade da raça, inclusive os que o jogador distribui. O personagem dessa sub-raça não tem um traço substituído, e o catálogo e a prévia do editor mostram o que ela substitui. Um traço pode oferecer uma escolha única de "um entre", pedida em "Escolhas" (RN-33). O editor de sub-raça lista os traços da raça numa lista para marcar os que ela substitui, e o editor de traço tem as opções de uma escolha "um entre". Um pacote traz os mesmos campos.
- **Talentos.** Um talento da mesa pode pedir valores de habilidade, uma proficiência, conjuração, um nível, uma entre várias raças (uma sub-raça conta como a raça dela), um tamanho ou uma característica que o personagem não pode ter. O jogador que não cumpre é recusado na subida de nível e numa escolha de talento, e uma raça, um talento a não ter ou uma característica que o mestre escondeu nunca é nomeado a um jogador, na cópia do talento, nas opções da subida de nível nem nos cartões de talento, exceto o que a própria ficha dele tem (a raça, ou um talento ou característica que ela possui). Um talento que pede só raças escondidas não é oferecido a eles. O editor de talento tem campos para as raças, o tamanho e a característica ausente, e um pacote também os traz.
- **Pré-requisito perdido** (um talento ou uma opção da mesa que a ficha tem e que o personagem deixou de cumprir). Continua na ficha, listado com "Não vale agora", não aplica nenhum efeito e levanta a pendência "Pré-requisito perdido.", que diz cada condição que falta e o que o personagem tem, com o nome do personagem ("Asa Partida pede Guerreiro 7, e Tor está no 5: a opção só vale de novo quando Tor cumprir."). O que se perde é julgado de novo sobre a ficha que sobra, então uma entrada que precisa de uma entrada perdida também se perde (um talento que pede a Força que outro talento perdido dava, uma opção que pede uma opção que um talento perdido oferecia), até nada mais se perder, e a frase diz o que a ficha mostra então. Um pacto ou uma opção que a ficha ainda lista e não aplica é "que Tor não aplica agora" nessa frase, e "que Tor não tem mais" quando a ficha já não o lista. Uma opção escolhida para a escolha própria de um talento perdido (um estilo de luta que o talento oferecia) também aparece como perdida: continua listada, não aplica nada e diz "pede o talento X, que Tor não aplica agora", em vez de "não vale para este personagem". Não impede gravação nem subida de nível que não a piore, e uma troca que move a escolha deixa a pendência a mesma. Uma condição sobre uma entrada que os jogadores não podem ler é "uma condição que a mesa não mostra" para o jogador (uma vez, por último, sem nome, chave nem número) e aparece com o nome para o mestre, em toda resposta que a diz (a ficha, as prévias, o aviso "O talento mudou."). A ficha guarda só quais pendências tinha, por identidade, nunca uma frase; por isso uma edição do mestre, um renomear ou esconder a entrada nunca mostra aviso de uma pendência que a ficha já tinha.
- **Armas.** Uma arma da mesa é uma linha de equipamento: nome, texto, simples ou marcial, dado e tipo de dano, peso, preço, as propriedades do SRD (no máximo 10) e, para uma arma à distância ou de arremesso, o alcance normal e o longo. Uma arma versátil também traz o dano com as duas mãos. A arma nunca combina o que as do SRD não combinam: Recarga exige Munição, Munição é de arma à distância (a arma corpo a corpo arremessada usa Arremesso), Alcance é de arma corpo a corpo, e Duas mãos recusa Versátil e Leve. A ficha ataca com ela como com uma arma do SRD: Acuidade usa o maior entre FOR e DES, a arma à distância usa DES, o Alcance vale 10 pés e a proficiência segue a categoria. A arma que o mestre arquiva ou desliga continua nas fichas que a carregam, marcada, e sai do catálogo dos demais jogadores; o dono é avisado quando ela muda. Quando o mestre põe "Duas mãos" numa arma que uma ficha tem equipada ao lado de um escudo, o dono da ficha e o mestre leem um aviso ("A arma mudou.", com "Ver o que mudou") de que a arma ocupa as duas mãos, então o escudo não conta na classe de armadura ("A arma Machado de Lenhador passou a exigir as duas mãos. Com ela em uso, o escudo de Tor não conta na CA (CA 18 → 16)."), com a classe de armadura com essa arma guardada e a classe de armadura como a ficha está; nenhum aviso aparece quando a mudança dessa arma não move número algum (guardá-la sozinha não faria o escudo contar, porque outra arma de duas mãos continua equipada ou um efeito define a classe de armadura). É um aviso, não uma linha de pendência de regra, e uma mudança só de dano ou de alcance não levanta nenhum. O dono o encerra guardando o escudo ou a arma, com a ficha travada ou não, e ele acaba então e não antes; depois de acabar ele não volta quando o dono pega o escudo ou a arma de novo, pois contou uma mudança que o dono já viu. O editor de armas tem esses campos, e um pacote também os traz.
- **Opções e escolhas de um talento.** Um talento da mesa pode ter uma lista de até 60 opções para o jogador escolher, ou oferecer um conjunto inteiro de opções do SRD (os estilos de luta, por exemplo). Pode também pedir ao jogador uma habilidade ou um tipo de dano, dar um nome a ela e usá-la nos outros efeitos do talento: a proficiência no teste de resistência daquela habilidade, a resistência àquele tipo de dano, a CD calculada com aquela habilidade. Enquanto a escolha não é feita, os efeitos que a usam não valem e a ficha a pede. Um modificador do valor de uma habilidade leva um limite de 20 a 30, e um valor que já passa dele fica como está.
- **Proficiências até o descanso e escolha diária.** Um efeito da mesa que dá uma proficiência pode durar até o próximo descanso curto (um descanso longo a devolve), e uma escolha de perícia ou de ferramenta pode ser refeita todo dia: o jogador a escolhe, e ela dura até o próximo descanso curto ou longo que o efeito diz. O dono e o mestre escolhem numa ficha trancada, como ao equipar; os descansos limpam a escolha, e a ficha mostra a perícia com "até o descanso" enquanto ela vale. A escolha nunca conta entre as perícias que o jogador guarda.
  As opções próprias de um talento se escondem só com o talento.
  Só as opções de um conjunto de opções se escondem uma a uma.
  O jogador continua vendo as opções que a ficha dele já tem.
- **Manobras.** Uma manobra é um dado de um recurso. Depois de um golpe de arma, a etapa de dano oferece cada manobra de dano que o personagem conhece, uma por ataque; ela soma o dado ao dano (dobrado num acerto crítico), gasta um uso, e o mestre lê o efeito adicional dela na jogada. O dado também pode iniciar uma agarrada ou reduzir o dano de um golpe corpo a corpo como reação. O jogador soma o dado de uma manobra de jogada de ataque a um ataque de arma do próprio personagem, inclusive o de oportunidade.
  A lista de armas e a pergunta do ataque de oportunidade dizem que o dado pode entrar.
  Elas dizem quantos usos restam.
  Com dados físicos, o jogador digita a face dele ao lado do d20.
  O registro nomeia cada dado extra pela fonte, como em "12 + 6 + Bênção 1d4 (3)"; uma fonte que o mestre esconde aparece como "Outra fonte".
  Uma manobra sem dado é uma ação em "Habilidades" que gasta um uso dos mesmos dados e a ação que ela declara.
- **Forma Selvagem.** Uma subclasse ou característica da mesa muda a Forma Selvagem do druida (MR-037): o maior nível de desafio das feras (um fixo, ou tirado do nível, como o nível dividido por 3), quantos usos da Forma Selvagem cada mudança de forma gasta (nenhum, para uma mudança grátis) e se os ataques da fera contam como mágicos. O personagem vale-se do mais permissivo do que tem: o maior nível de desafio, o menor custo e ataques mágicos se alguma característica der. A lista de formas e a escolha concordam.
- **A margem de acerto crítico.**
  Um modificador da mesa "Margem de acerto crítico" define o menor d20 natural que é acerto crítico, de 15 a 20.
  Só o modo "Definir" é aceito: o editor o trava e o servidor recusa os outros, e uma fórmula fica entre 15 e 20.
  O campo "Vale para" diz quais ataques: os ataques com arma (o padrão, como o Crítico Aprimorado), as jogadas de ataque de magia, ou os dois.
  Uma jogada de ataque de magia é crítica num 20, a menos que um modificador do escopo de magia o baixe; o Crítico Aprimorado e o Crítico Superior nunca o baixam.
  Para ataques com arma, vale o menor entre o valor da mesa e a margem das características de classe (Crítico Aprimorado, Crítico Superior).
  O ataque acerta nessa rolagem e o dano segue a regra de crítico da mesa (RN-24).
- **O mínimo de uma jogada.**
  O efeito "Valor mínimo no dado" faz um dado que mostra menos que o valor escolhido contar como esse valor, de 2 a 20.
  O mestre escolhe as jogadas que ele cobre (ataque, teste de habilidade, teste de resistência, dano; cada uma uma vez) e, só quando ele cobre apenas dano, um tipo de dano.
  Vale o maior mínimo que o personagem tem, e um empate com o Talento Confiável fica com o Talento Confiável.
  Um dado rolado de novo ("Rolar de novo", RN-23) é rolado primeiro, e o mínimo conta o dado que fica.
  - **O d20.** A jogada guarda a face que saiu e diz que ela conta como o mínimo, e qual característica fez isso.
    O número vale para tudo que lê o dado: o total, um acerto crítico ou um erro num 20 ou 1 natural, e o 1 ou o 20 de um teste contra a morte.
    O Sortudo do halfling olha a face que saiu: um 1 que conta como 12 ainda oferece o Sortudo, e o novo dado recebe o mínimo de novo.
    Vale nas jogadas de ataque, nos testes de cena e em grupo, na busca por armadilhas, na dica de quebra-cabeça, nos dois lados de uma disputa, no Esconder-se, no teste da Contramágica, na iniciativa e nos testes de resistência que o app rola, o teste contra a morte incluído.
  - **Dano.** Um dado de dano menor que o valor conta como o seu maior valor (um d4 sob um mínimo de 6 conta como 4).
    Conta todo dado que o app rolou para um personagem de jogador no dano de arma ou de magia, e o fogo da Repreensão Infernal, quer a parte conte no total, quer não.
    Com um tipo de dano, só os dados desse tipo o contam.
    O dano digitado de dados físicos nunca recebe o mínimo, enquanto um d20 digitado recebe.
    Não são cobertos uma soma sem dados, uma cura, o dano de uma zona, de um efeito duradouro ou de uma armadilha, e o dano de uma criatura ou de um NPC.
    A linha de dano mostra a face que saiu e como ela conta.
  - **Quem lê.** O jogador que rola e o mestre, que já leem a face; outro jogador não lê a face nem o número.
- **Rolar de novo.**
  O efeito "Rolar de novo" deixa um dado ser rolado outra vez, e a nova rolagem vale, mesmo se for pior (SRD 5.1).
  O mestre escolhe as jogadas que ele cobre (ataque, teste de habilidade, teste de resistência, dano; cada uma uma vez), a maior face que pode ser rolada de novo (de 1 a 20) e, se quiser, um recurso que a entrada ou a classe define e os usos que cada nova rolagem gasta (1 por padrão).
  Sem recurso, é de graça.
  Um custo abaixo de 1, um custo que o máximo do recurso no nível do personagem nunca paga, ou um recurso que o personagem não tem naquele nível deixam o efeito fora da ficha.
  Quando vários efeitos cobrem a jogada, vale o primeiro que o personagem consegue pagar.
  - **O d20.** O jogador recebe "rolar de novo?" depois do d20 e antes de o app dizer se a jogada tem sucesso, quando o dado mostra a face escolhida ou menos e o personagem consegue pagar.
    Com vantagem ou desvantagem, o dado perguntado é o que vale.
    Responder sim gasta os usos e rola um novo d20 que vale, mesmo se for outra face baixa; responder não não gasta nada.
    Vale para jogadas de ataque com arma e com magia, para o teste de cena, o teste em grupo, o teste de resistência de um efeito e o teste de concentração.
    Nunca vale para uma disputa (agarrar, empurrar, escapar), Esconder-se, o teste do Contramágica, um teste contra a morte, a iniciativa, uma busca por armadilha ou uma dica de enigma.
    O app pergunta nessas jogadas, e a jogada espera a resposta.
    O jogador lê "Tirou 2: rolar de novo?" com o nome da característica, "Rolar de novo" e "Ficar com o 2"; o mestre a lê na linha de quem rolou e pode responder por essa pessoa depois de dez segundos.
    A pergunta é do jogador da rolagem e do mestre, como a do Sortudo (RN-35).
  - **Sortudo.** Uma jogada que faz a pergunta do Sortudo do halfling não recebe a de rolar de novo, então as duas nunca se encontram numa jogada.
  - **Dano.** O app rola os dados de dano de novo sozinho e nunca pergunta.
    Um uso cobre uma jogada de dano, e cada dado que mostra a face escolhida ou menos é rolado de novo uma vez.
    Um dado que o Combate com Armas Grandes já rolou de novo fica como está.
    Dano que o jogador digitou de dados físicos e dano retido por uma janela de reação não são rolados de novo.
    No dano com partes (um golpe de arma e os extras dele) a parte lista os dados rolados de novo com a característica que deu o efeito; os outros danos mostram só os dados novos.
    O uso é gasto junto com o dano, e desfazer o dano o devolve.
  - **Dados físicos.** O app rola o novo d20 e os novos dados de dano sozinho, mesmo numa mesa de dados físicos, então esse dado não é digitado pelo jogador (a RN-18 não vale para ele).
  - **O nome da característica.** O jogador que rola e o mestre leem, junto da jogada, o nome da entrada que a mudou (um "Rolar de novo" ou um mínimo).
    Outro jogador nunca o lê, e ninguém lê o nome de uma entrada que o mestre aposentou ou desligou.
- **Espaços de magia.** Uma característica da mesa pode transformar usos do seu recurso num espaço de magia livre de um nível, até o próximo descanso longo; gastar um espaço de magia do nível que o jogador escolhe para curar mais dados a cada nível; ou, depois de um descanso curto, recuperar espaços gastos até um nível e um nível combinado, uma vez por uso do seu recurso (o formato da Recuperação Arcana). Cada gasto passa pelos números do personagem como qualquer outro, aparece no registro do combate com o nível do espaço, e o desfazer do mestre o devolve; a recuperação, como a Recuperação Arcana, não se desfaz, o mestre ajusta os espaços à mão.
- **O antecedente "Outro"** segue a regra do SRD 5.1 "Customizing a Background".
- **Criaturas.**
  Uma criatura da mesa é uma criatura do SRD com outros pontos de vida (1 a 9.999), classe de armadura (1 a 40), um bônus de dano em cada um dos seus ataques (-10 a 30), até 10 traços e até 8 ataques próprios.
  Um traço é um nome e um texto, e o app não lê o texto. Ele só tem efeito pelo nome: "Angelic Weapons", "Hellish Weapons", "Devil's Sight" (numa base com visão no escuro), "Echolocation" e "Blind Senses" (numa base com visão às cegas), escritos exatamente assim, e "Pack Tactics", "Magic Resistance", "Sunlight Sensitivity", "Sunlight Weakness", "Evasion" e "Flyby", sem distinguir maiúsculas nem a pontuação entre as palavras. Qualquer outro traço é só texto, um "Legendary Resistance" acrescentado também.
  Ela pode somar resistências, imunidades e vulnerabilidades às da sua base, até 12 entradas.
  Só uma resistência ou uma imunidade a dano contundente, perfurante ou cortante pode ter qualificador.
  O qualificador é não mágico, ou não mágico exceto prateado, ou não mágico exceto adamantino.
  Uma entrada é somada às da base e nunca as substitui nem as reduz.
  A entrada também pode definir os valores de habilidade (1 a 30), os deslocamentos (0 a 600 pés), o tamanho, até 8 ações que são um nome e um texto, e os dados que Consertar devolve. Cada um deixado vazio mantém o da base.
  Os valores de habilidade contam para os testes, as salvaguardas e a iniciativa que a base não lista, e para os saltos; não mudam acerto, dano, salvaguarda listada nem perícia listada.
  Uma edição disso vale para as criaturas já dadas; uma que já está num combate mantém os deslocamentos, o tamanho, os saltos, o bônus de iniciativa e os pontos de vida com que entrou, enquanto as salvaguardas, os testes, a Percepção passiva, o bloco de estatísticas e as ações em texto seguem a entrada, como as resistências. O editor de criatura não tem campo para eles: vêm com um pacote de conteúdo, e editar a criatura os mantém.
  Se a base já resiste a um tipo, uma entrada com qualificador para esse tipo não tira a resistência da base.
  Editar essas entradas vale para as criaturas já dadas: a entrada as guarda, e a criatura as lê dela.
  Os números dela podem ser fórmulas do dono: pontos de vida, classe de armadura, o bônus de dano, o bônus de ataque, e o acerto e o bônus de dano de cada ataque próprio.
  Uma fórmula lê o nível, o nível de classe, o bônus de proficiência, os valores e modificadores de habilidade, a categoria de armadura, o escudo e o deslocamento de caminhada do dono, e o círculo do espaço de magia com que uma magia foi conjurada.
  Uma criatura dada a um personagem não foi feita por um espaço, então esse círculo é 0 nas fórmulas dela.
  Um resultado é arredondado para baixo e fica dentro da faixa do campo; um resultado acima de 10.000 ou abaixo de -10.000 é uma fórmula que falhou, e o campo mantém o valor fixo ou o da criatura base.
  Os números são calculados para o personagem que recebe a criatura, e guardados: um nível novo do dono ou uma edição das fórmulas não muda uma criatura já dada.
  "Pôr no combate" e "Criar NPC" não têm dono, então usam os números fixos da entrada e não rodam fórmula.
  A criatura do SRD de que ela parte nunca muda.
  Uma criatura da mesa nunca é a base de outra.
  A lista e a ficha de criaturas, dá-la a um personagem, o combate e "Criar NPC" a leem pela chave.
  O mestre a dá a um personagem, ela entra nos combates com os seus números, e dá para criar um NPC a partir dela.
  Os pontos de vida são copiados quando a criatura é dada, então editar a entrada não muda uma criatura já dada.
  Numa criatura sem fórmula, a classe de armadura e os ataques acompanham a entrada.
  Uma entrada de criatura é do mestre: um jogador a lê, na lista de criaturas e na ficha dela, só enquanto um personagem dele a tem.
  Quem a tem a lê com a entrada ativa, arquivada ou desligada.
  Um jogador que não tem nenhuma não a encontra.
  As criaturas já dadas continuam funcionando para os donos.
  O mestre pode dar uma criatura arquivada.
  Todos no combate leem o nome e a chave de uma criatura, como numa invocação do SRD ou num NPC.
  Uma criatura sem fórmula que um personagem tem acompanha a entrada na luta: editar muda a classe de armadura e os ataques dela na hora.
  Um monstro posto no combate mantém os números com que entrou: editar muda os monstros postos depois, não os que já estão na luta.
  Uma edição que não muda nenhum dos números, como trocar o nome, acha o mesmo NPC.
  A ficha de estatísticas, os pontos de vida e a classe de armadura ficam com o mestre e, no caso dos pontos de vida, com o dono.
  As magias de invocação, a Forma Selvagem e o gerador, o avaliador e as trocas de encontro oferecem só criaturas do SRD.
  Um encontro de pacote que cita uma criatura da mesa é recusado como conteúdo desconhecido.
  O mestre cria e edita criaturas da mesa no app web, no editor de criaturas do "Conteúdo da mesa" no notebook; um pacote de conteúdo também as traz.
  O mesmo editor tem até 12 linhas de resistência, imunidade ou vulnerabilidade.
  Elas se somam às da base e nunca tiram nenhuma.
  Cada uma tem os tipos de dano e um "Vale contra".
  Ele é todo dano ou, para concussão, perfurante e cortante, só ataque não mágico.
  O ataque não mágico também pode ser o que não é prateado, ou o que não é adamantino.
  Só o mestre as edita; quem tem a criatura as lê na ficha dela.
- **Limites:** 1.000 entradas por campanha, 64 KiB por entrada, 60 características por classe, 60 traços por raça e sub-raça, 10 traços por criatura, 6.000 efeitos e 500 fórmulas distintas (100 KiB de texto) no total, cada fórmula com até 1.024 bytes.

Na tela: "Conteúdo da mesa" (a lista por tipo com contagens e o estado de cada entrada, editores para cada tipo, "Esta entrada mudou enquanto você editava" com "Recarregar", "N fichas ficaram com aviso" depois de uma edição). No celular, o mestre só lê e arquiva. Detalhes: [Design](../../design/sheet.md#editors), [Arquitetura](../../architecture/rules-table-content.md), [personagens](../../architecture/characters-table-content.md) e [web](../../architecture/characters-web.md#table-content-screens). Histórias: [MR-025](historias.md#mr-025-cadastrar-conteúdo-da-mesa), [MR-045](historias.md#mr-045-consultar-as-magias).

### Magias de área na grade

Num mapa com grade, quem conjura não lista quem a magia atinge: coloca a área, e o servidor calcula quem está dentro (SRD 5.1, "Areas of Effect", "Spell Range", "Targets", "Cover").

- **Posicionamento.** Uma esfera ou um cilindro é centrado num ponto dentro do alcance (uma magia Pessoal, como Espíritos Guardiões, em quem conjura). Um cone, uma linha e um cubo que saem de quem conjura tomam uma de oito direções, a cada 45 graus, começam na borda do espaço de quem conjura (o meio daquele lado, ou o canto numa diagonal) e deixam esse espaço de fora; com uma parede nesse quadrado, a forma começa no quadrado sem parede mais próximo daquele lado (de qualquer um dos dois numa diagonal). Um quadrado está dentro quando o centro dele está. O SRD não diz como uma forma se deita sobre os quadrados: as oito direções e a regra do centro são da mesa. Uma magia de um só cubo à distância (Fogo das Fadas, Padrão Hipnótico, uma da mesa) é posta num ponto dentro do alcance e pega todos os que estão dentro, como uma esfera. Tempestade de Fogo, com até dez cubos, mantém a lista de alvos. Também a mantêm Teletransporte, Criação, Conjurar Elemental e Antipatia/Simpatia, cujo cubo não é um só cubo no chão. Controlar a Água também: a resistência e o dano são só do redemoinho. Magias com outro alcance (uma parede a distância, Toque, visão) também mantêm a lista.
- **Paredes.** Um local fica fora da área quando nenhuma linha reta livre vai do ponto de origem até ele. Só a cobertura total bloqueia (uma parede, uma porta fechada; caixotes, uma coluna ou outras criaturas, não). Uma magia que "se espalha pelos cantos" (Bola de Fogo e as outras esferas) alcança a parte da forma ligada à origem, mas nunca entre duas paredes que se tocam num canto. Se um jogador põe o ponto atrás de uma parede, ele cai do lado de cá. O ponto do mestre fica onde está, e além do alcance o mestre é [avisado](#o-aviso-do-mestre).
- **Quem é atingido.** Todos lá dentro: aliados, quem conjura quando está dentro, criaturas escondidas. O dano é uma só rolagem para todos. A cobertura é medida a partir do ponto de origem e soma +2 (metade) ou +5 (três quartos) apenas a um teste de resistência de Destreza. Uma criatura alcançada só por um canto não ganha cobertura automática; o mestre a marca à mão.
- **Uma área vazia** ainda é conjurada e gasta o espaço de magia e a ação. O app pergunta antes: "Ninguém que você vê está na área".
- **Várias criaturas com limite de proximidade.** Algumas magias pedem várias criaturas que fiquem perto umas das outras.
  O app nunca recusa uma conjuração legal; onde não consegue conferir a forma exata, confere só o que toda conjuração legal cumpre.
  Espirro Ácido pede duas criaturas dentro do alcance e a até 1,5 m uma da outra.
  Corrente de Relâmpagos pede uma primeira criatura dentro do alcance e outras a até 9 m da primeira; o alcance de quem conjura não vale para as outras.
  Curar Ferimentos em Massa pede até seis criaturas, cada uma a até 27 m de quem conjura (os 18 m de alcance mais os 9 m de raio da esfera) e a até 18 m de todas as outras.
  Num mapa, as escolhas de um jogador que passam desses limites são recusadas.
  Sem mapa o app não confere.
  O mestre não é limitado pela proximidade; além do número de criaturas que a magia leva, o mestre é [avisado](#o-aviso-do-mestre).
- **Sem grade** (combate sem mapa, RN-25) nada disso existe: quem conjura lista quem é atingido, e o mestre julga quem está dentro e a cobertura.

### Magias de teletransporte na grade

Passo Nebuloso é uma ação bônus que leva quem conjura até 9 m para um espaço livre que essa pessoa enxergue (SRD 5.1, Misty Step).
Num mapa com grade o jogador precisa escolher o espaço na própria conjuração (o botão de conjurar fica desligado até haver um espaço, com o ponteiro ou pelo teclado), e o servidor confere na conjuração. Uma conjuração do personagem de um jogador sem espaço é recusada.

- **Alcance.** Até 6 quadrados pela regra de alcance da mesa (quadrados entre os centros, arredondado para baixo). Um espaço mais longe é recusado ao jogador com "Longe demais", e o mestre é [avisado](#o-aviso-do-mestre).
- **Livre e visto.** A conjuração do jogador é recusada, sem gastar nada e com "Esse espaço não está disponível", quando algum quadrado do espaço que quem conjura ocuparia é um que ele não vê, passa da borda do mapa, tem uma parede que o jogador conhece ou uma criatura que ele enxerga.
- **Magia que falha.** Qualquer outra coisa no espaço faz a magia falhar: ela é conjurada, o espaço de magia e a ação bônus são gastos, uma magia com componente verbal encerra o esconderijo, e ninguém sai do lugar. A resposta e o registro dizem "A magia falhou"; só o mestre lê o motivo. O mestre que conjura não é preso à visão, é recusado com o motivo sem gastar nada, e pode escolher por um NPC ou por um jogador.
- **Depois de uma janela de reação.** Uma conjuração que esperou uma janela é julgada de novo quando acontece: o que impedir quem conjura de chegar ao espaço nesse momento faz a magia falhar. O alcance não prende uma conjuração do mestre.
- **Armadilhas.** Uma armadilha no espaço de chegada dispara para quem conjurou, como uma entrada na sua área. Desfazer anda um passo de cada vez: primeiro o disparo, depois a conjuração, que devolve quem conjurou ao lugar.
- **Sem andar.** O teletransporte não gasta movimento e não provoca ataque de oportunidade. Ele limpa a marca de cobertura do mestre, mostra o novo espaço a quem o enxerga, e desfazer a conjuração devolve quem conjurou ao lugar.
- **Montado.** Quem está montado pode conjurá-la: chega desmontado e a montaria fica onde está, sem gastar movimento e sem usar o montar ou desmontar do turno. O registro diz que desmontou, só para o mestre quando quem monta ou a montaria está escondido, e desfazer a conjuração devolve quem conjurou à montaria.
- **Sem espaço** o mestre pode deixá-lo de fora (e, para um NPC, costuma deixar): a conjuração só gasta o espaço de magia e a ação bônus, e o mestre move a ficha. Quem está montado continua montado nesse caso: desmonta primeiro, e só então o mestre pode mover a ficha. Um combate sem mapa (RN-25) não tem espaço para escolher, e a conjuração funciona do mesmo jeito.

### Criaturas escondidas atingidas por uma área

O SRD dá o efeito a "each creature" da área e não diz nada sobre o esconder, então a mesa decide com a regra "Criaturas escondidas atingidas por uma área" (RN-10, RN-24).
O efeito sempre se aplica.
Até que sejam reveladas, nada que um jogador recebe nomeia ou conta a criatura: a prévia, a resposta da conjuração, o combate, o registro e o stream.

| Escolha | O que acontece |
| --- | --- |
| Revelar (padrão) | A criatura aparece para os jogadores, com a linha "foi revelado". |
| Manter escondidas | Ela sofre o efeito e continua escondida. |
| Perguntar a cada vez | Toda magia de área que um jogador conjura abre uma pergunta para o mestre. |

Com "Perguntar a cada vez", a pergunta aparece haja ou não uma criatura escondida na área, de modo que uma espera nunca diz ao jogador que havia uma; se não há nenhuma, o mestre responde com um toque, "Sem escondidas".
A pergunta segura o turno: mover, atacar, agir, conjurar e encerrar o turno são recusados até o mestre responder; reações e as outras mudanças do mestre não ficam presas.
As perguntas são respondidas da mais antiga para a mais nova e sobrevivem a um recarregamento.
Desfazer a conjuração leva embora a pergunta e a revelação; encerrar o combate as descarta.
Os jogadores leem só "Esperando o mestre", a mesma espera de um ataque de oportunidade.
A conjuração do próprio mestre não lhe pergunta nada e leva a escolha dele.
Um dano numa criatura que o jogador não vê é do mestre rolar e não segura o turno do jogador.

## RN-24: Regras da mesa

O mestre define as regras da mesa por campanha na página "Regras da mesa".
Só o mestre as escreve; todo membro as lê, inclusive um membro pendente, para escolher o jeito de montar uma ficha (RN-15).
Uma mudança vale a partir da próxima jogada, sem nunca reescrever o que já foi rolado.

- **Estilo da mesa.** No alto: "Tudo no app" (dados no app, combate com mapa, névoa ligada nos mapas novos), "Mesa física" (dados físicos, combate sem mapa por padrão, névoa desligada) ou "Teatro da mente" (cada jogador escolhe os dados, combate sem mapa, sem névoa), e "Personalizado" quando as escolhas não batem com nenhum. Um estilo só preenche esses padrões, que continuam editáveis um a um. Mais ideias: [MR-046](historias.md#mr-046-o-estilo-da-mesa-recurso-por-recurso).
- **Pontos de vida na subida de nível:** rolar, a média, ou o jogador escolhe entre os dois. O servidor recusa o método que a regra não permite, e a ficha de um jogador acima do nível 1 deve segui-lo na criação ("rolar": todo nível depois do primeiro é uma rolagem; "média": nenhum).
- **Habilidades de uma ficha nova.** O mestre marca os jeitos que valem: o conjunto padrão (15, 14, 13, 12, 10, 8), a compra de pontos com 27 pontos, 4d6 descartando o menor, ou digitar de 3 a 18 antes do bônus de raça. Os 4d6 são rolados e guardados pelo servidor, uma vez (um jogador de dados físicos os digita, uma vez). A ficha de um jogador é conferida com o jeito que ele usou, enquanto for rascunho; as edições do mestre são livres. Bônus manuais de habilidade e valores de itens não contornam o jeito: para um jogador, os bônus manuais positivos mais o quanto o valor de cada item eleva a habilidade acima do valor do próprio personagem não podem passar do que a raça deixa distribuir mais 2 para cada Aumento de Habilidade alcançado. O que um item eleva conta para esse limite, mas não paga um aumento: a escolha dele continua aberta até os pontos serem colocados ou um talento ocupar o lugar. Na edição de um rascunho pelo jogador, esse limite só recusa quando a ficha passa dele mais do que a ficha salva já passa, contado tanto nessa soma quanto só nos bônus manuais positivos, e colocar na mesma edição um aumento que faltava não conta como passar mais. Os três jeitos vêm do SRD 5.2.1 (as regras de 2024, CC BY 4.0), creditado em "Créditos" e rotulado "SRD 5.2.1 (regras de 2024)".
- **O acerto crítico:** dados dobrados (o do SRD) ou o máximo dos dados mais uma rolagem. Vale em todo acerto crítico em combate (arma, ataque de magia, criatura, NPC, monstro, armadilha), com mapa ou no teatro. A etapa de dano o declara ("role os dados duas vezes" ou "o máximo mais uma rolagem") e um jogador de dados físicos digita só os dados rolados. Um ataque com arma é crítico num 20 natural; um guerreiro Campeão também no 19 a partir do nível 3 e no 18 a partir do nível 15; uma margem de acerto crítico da mesa pode ampliá-la ainda mais, para ataques com arma, jogadas de ataque de magia ou os dois (abaixo); um ataque de magia precisa do 20, a menos que a margem da mesa o baixe. Um acerto crítico corpo a corpo de um bárbaro rola dados de arma extras nos níveis 9, 13 e 17 (Crítico Brutal), sempre rolados, nomeados na linha de dano ("Crítico Brutal"). O dano de características que o app não rola (Ataque Furtivo, Destruição Divina) é somado à mão.
- **Tirar um extra do dano.** O mestre pode tirar um extra (o Ataque Furtivo, por exemplo) do dano de um acerto, com um motivo, mesmo quando ele divide o tipo de dano com outra parte e uma soma só cobre as duas. O app desfaz o dano como "Desfazer" faz (os pontos de vida do alvo e um teste voltam) e quem rolou digita a nova soma só desse tipo de dano; o que os outros tipos rolaram fica. O mestre só pode fazer isso enquanto "Desfazer" poderia desfazer o dano: depois de outra ação na sessão é recusado ("nada a desfazer"), e se os pontos de vida do alvo mudaram nesse meio-tempo também é recusado ("o alvo mudou"), e nada é escrito. O que as outras partes gastaram fica gasto: o espaço de magia do Golpe Divino foi gasto uma vez, quando o golpe foi declarado, e a nova soma não gasta nada (nem falha por falta de espaço); só o uso do extra que saiu volta (o Ataque Furtivo do turno, a Matança de Colosso). Se o mestre descartar o dano que espera a soma, o espaço também não volta: só uma correção do mestre devolve. O mestre e quem rolou leem o motivo; os outros jogadores leem "O mestre tirou" e o nome que a linha da rolagem deu à parte ("Outra fonte" se ela estava escondida deles), e nunca o motivo (RN-10). Tirar o extra não pode ser desfeito. A exceção é um dano já rolado que também atingiu outra criatura (a segunda criatura de um truque): nenhum extra sai dele, e no lugar de "Tirar" o mestre lê "Este dano também atingiu outra criatura. Para tirar um extra, desfaça o dano e role de novo."; o "Desfazer" desfaz os dois danos, e o dano é rolado de novo sem o extra. Antes da rolagem, ou sem segunda criatura escolhida, o extra sai como sempre. Para o mestre poder tirar o extra de um dano que o app já aplicou a um PdM ou a uma criatura, a tela dele lista esse dano (aplicado) enquanto o acerto for a última ação da sessão; o jogador nunca recebe essa lista.
- **Talento Confiável** (ladino 11): num teste de habilidade que soma o bônus de proficiência, um d20 de 9 ou menos conta como 10. Não vale para ataques, testes de resistência, iniciativa nem testes sem proficiência. A jogada guarda a face que saiu e diz que foi tratada como 10. Vale nos testes de cena, nas buscas por armadilhas, nas dicas de quebra-cabeça, nos testes em grupo, nos dois lados de uma disputa e no Esconder-se. Um mínimo da mesa para testes (RN-23) concorre com ele: vale o maior, e um empate fica com o Talento Confiável.
- **Testes contra a morte:** vistos por todos, ou só pelo dono e pelo mestre. Quando escondidos, todo outro jogador lê só "Caído" no combatente, na ordem, no registro, no stream, no resumo e nos destaques. Todos mantêm o resultado: "Estável" e "Morto". Uma cura ou uma estabilização dirigida a um personagem com três falhas nos testes contra a morte (uma magia de cura, Ajuda, uma poção ou um pergaminho, uma cura pelas Mãos, Preservar a Vida, uma característica da mesa que cura, Estabilizar, um dado de vida) é recusada como morto ("TARGET_DEAD") para qualquer leitor, com os testes escondidos ou não, e não gasta nada. Cada jogada guarda se estava escondida, então mudar a regra nunca revela nem esconde o que já foi escrito.
- **Magias de área e criaturas escondidas** (RN-23): revelar, manter escondidas ou perguntar a cada vez.
- **Reações dos inimigos** (RN-31): "Só quando um inimigo pode reagir" ou "Sempre". Com "Sempre", uma janela de um bardo do mesmo lado do autor não vale pela conferência do mestre: a conferência do mestre continua sendo acrescentada, a menos que tenha aberto uma janela de um reator do outro lado do autor.
- **CD dos testes de resistência** ("Os jogadores veem a CD dos testes de resistência", desligada por padrão): por padrão só o mestre lê a CD de um teste de resistência, e o jogador do conjurador a CD da própria magia, que está na ficha dele. Com a regra ligada, o jogador cuja criatura faz um teste de resistência que o app pede a ele lê a CD também: a de uma zona, a de um efeito que dura no início ou no fim de um turno, a de uma magia conjurada por um NPC ou por outro personagem, a de uma armadilha, a de um golpe adicional (Golpe Atordoante, Mão Aberta), a do teste de Constituição para manter a concentração (a CD também vai no dano que a ameaça) e a do teste de Destreza contra uma Repreensão Infernal que um NPC lança no personagem dele (na linha do registro). Só o Expulsar Mortos-Vivos, que apenas criaturas mortas-vivas rolam, não tem teste de jogador a mostrar. Quem não faz o teste não ganha nada, e aquilo a que a CD pertence (um conjurador escondido, uma armadilha escondida) continua escondido (RN-10, RN-20).
- **Combate com mapa ou sem** (RN-25): "Combate com mapa" é o padrão do diálogo "Iniciar combate", a menos que a mesa comece sem mapa.
- **Névoa nos mapas novos** liga com a primeira grade do mapa, não na criação.
- **Talentos.** "Talentos" é "permitidos" ou "não usados" (padrão "não usados"). Só quando permitidos a etapa de Aumento de Habilidade da subida de nível oferece "Aumentar habilidades" ou "Um talento", com os talentos para os quais o personagem se qualifica. O servidor confere o pré-requisito no nível novo, aplica o aumento de habilidade do próprio talento (nenhum valor do próprio personagem acima de 20, ou acima do limite de uma característica que o aumenta) e recusa um talento que o mestre aposentou ou desligou.
- **Trocar uma escolha.** "Trocar uma escolha no aumento de atributo" é "ligada" ou "desligada" (padrão "desligada"). Só quando ligada a etapa de Aumento de Habilidade da subida de nível também oferece abrir mão de uma escolha anterior de um grupo (um truque da classe, um estilo de luta, uma opção de Metamagia, uma invocação, uma Dádiva do Pacto; as invocações de um Bruxo ficam com a troca da própria classe) por outra do mesmo conjunto, uma troca por nível desses. O conjunto são as opções do SRD e as da mesa, menos as escolhas que o personagem já tem, e a escolha nova tem os pré-requisitos de qualquer escolha (os das invocações, os de uma opção da mesa); o servidor recusa uma troca com a regra desligada, num nível sem aumento ou por uma escolha ou opção que o nível não oferece. As trocas de uma invocação e de uma magia conhecida num nível da classe ([RN-01](#rn-01-trava-da-ficha)) são outras regras e não dependem desta.
- **Trocar uma opção de uma característica da mesa.** Uma característica de classe ou de subclasse da mesa que tem opções (as manobras da mesa, por exemplo) pode listar os níveis de classe em que quem sobe de nível pode abrir mão de uma opção escolhida por outra da mesma lista ("todo nível" é uma escolha, a partir do nível da própria característica). A lista são as opções da característica mais as das outras características da mesma classe ou subclasse que dividem uma opção, menos as opções que o personagem já tem e as arquivadas ou desligadas, e a opção nova tem os pré-requisitos de qualquer escolha. Isso não depende da regra de troca acima nem de um aumento no nível: valem os níveis da própria característica, e só quando a classe que ganha o nível é a da característica (a de uma subclasse exige essa subclasse escolhida). Uma troca por característica em cada nível, junto com a troca acima e a de um truque. O texto da característica na ficha diz em quais níveis uma opção pode ser trocada. As subidas anteriores mantêm seus registros, e o registro deste nível nomeia a troca. O servidor recusa uma troca num nível que a característica não lista ou por uma opção que o nível não oferece, e recusa uma escolha que sumiu sem uma troca enviada para ela (o campo próprio do Bruxo para abrir mão de uma invocação só tira uma invocação dessa classe). Uma troca que deixa outra escolha sem o pré-requisito (a opção deixada é uma que essa escolha pede) também é recusada. O que a opção deixada tinha guardado vai com ela, na mesma transação do nível: os usos gastos dos recursos que a opção define são zerados (um recurso que a ficha nova ainda tem por outra característica mantém a contagem) e um estado que a opção iniciou termina, então uma opção tomada de novo mais tarde começa do zero; o que outros módulos guardam para a opção é deles, e eles ouvem a troca pelo gancho da subida de nível, que pode ser chamado mais de uma vez para um mesmo nível (a transação pode rodar de novo) e não grava nada fora dessa transação.
- **Um talento que uma característica concede para escolher** (uma raça, antecedente, classe ou outro talento com uma escolha de talento) é uma escolha como as outras (RN-33), pedida em "Escolhas": os talentos da mesa, ou só a lista que a concessão nomeia. Um talento que o personagem já tem, um aposentado e um desligado não são oferecidos; um para o qual o personagem ainda não se qualifica aparece com o que pede e não pode ser escolhido. A regra "Talentos" não o restringe. Ele aparece como "Talento · <origem>" e nunca duas vezes numa ficha.
- **Modo de XP** (RN-09) pode mudar depois que a campanha é criada, com uma confirmação se alguém já ganhou XP.
- **Regras da casa** são só um lembrete na página (por exemplo, beber uma poção é uma ação bônus); o app não as impõe. Flanquear está fora do escopo.

Como é construído: [Arquitetura](../../architecture/play/table-rules.md#table-rules-in-combat). O bestiário e os monstros em combate estão em [MR-042](historias.md#mr-042-bestiário).

## RN-25: A grade e o combate sem grade

As regras contam em quadrados de 1,5 m em todo mapa (RN-21).
Um mapa desenhado com quadrados maiores é calibrado: "cada quadrado deste desenho vale 3 m" faz o app contar quatro quadrados de 1,5 m em cada um, e um alcance de 1,5 m continua sendo o vizinho.
O mestre calibra no editor de mapas, em "Grade", com "Calibrar o quadrado" (de 1 a 20 quadrados de 1,5 m por quadrado desenhado).
Um quadrado de 1 m não existe.

- **Limite.** A grade das regras tem no máximo 200 × 400 quadrados. Uma calibração que passaria disso é recusada com o limite no texto, e também a troca da imagem de um mapa calibrado quando a nova proporção passaria dele.
- **Guardar o que foi pintado.** Quando as colunas do desenho ficam e o número novo é múltiplo do antigo, tudo o que foi pintado (paredes, terreno difícil, cobertura, luz, portas) e tudo o que um jogador lembra ter visto é ampliado, e nada se perde. Uma porta vira uma passagem tão larga quanto o quadrado do desenho: pintá-la ou abri-la afeta o bloco inteiro. Quando as colunas e as linhas das regras não mudam (24 quadrados de 1,5 m para 12 de 3 m), nada é apagado.
- **Qualquer outro caso apaga.** Outro número de colunas, um número menor ou um que não é múltiplo apaga as camadas e a memória, e o app pergunta antes: "Mudar a grade?".
- **Não durante um combate no mapa,** a menos que a calibração dê a mesma grade das regras.
- Os jogadores que veem o mapa recebem a grade nova com a névoa recalculada, e continuam recebendo só o que veem ou lembram (RN-10). Pontos e tokens não se movem. O tamanho de uma armadilha continua em quadrados de 1,5 m.

**Combate sem grade** é "teatro da mente".
O mestre começa o combate "Com mapa" ou "Sem mapa (teatro da mente)"; o padrão vem da regra da mesa (RN-24), e um mapa sem grade conta como sem mapa.
Nele não há posição nem mapa.
O app não mede distância nenhuma: ele guarda [quem está junto de quem](#rn-25-junto), um ataque diz [a que distância está o alvo](#rn-25-distancia), e o mestre julga o resto.
A magia à distância ou de toque de um jogador, sem jogada de ataque e sem área, pergunta se um alvo que não seja o conjurador está além do alcance da magia, para o alvo único, cada um dos vários, cada criatura que recebe um dardo de Mísseis Mágicos e o segundo alvo da Magia Duplicada; um alvo marcado além do alcance recusa a conjuração.
Uma magia cujos outros alvos são medidos a partir do primeiro, como Relâmpago em Cadeia, só é contida pelo alcance no primeiro alvo.
Assim, só a marca do primeiro alvo recusa a conjuração, e as marcas dos outros são ignoradas.
Um ataque de magia nunca é perguntado: ele tem regra própria.
Uma magia com área nunca é contida pela marca: o alcance dela é medido até o ponto onde ela começa, não até cada criatura nela.
A marca só vale onde nenhum mapa dá a distância; onde dá, a distância medida decide.
As listas de alvos trazem todo combatente que as regras permitem (um NPC escondido nunca entra, RN-10).
O jogador gasta o movimento por número ("Gastar movimento"), nunca mais do que o turno tem, e lê o que resta ("Restam 6 m"); o mestre gasta por qualquer um.
Uma criatura derrubada no chão rasteja, então cada metro gasto custa dois.
Um salto é gasto pelo comprimento (em distância) ou pela altura (em altura): o jogador fica no limite do salto e diz se correu antes, e a criatura derrubada não salta antes de se levantar.
O mestre fica limitado apenas ao movimento que resta.
Num salto em distância o jogador pode dizer que cai em terreno difícil, e o registro do mestre então lembra o teste de Acrobacia.
O ataque de oportunidade é uma oferta do mestre, que vê quem saiu do alcance de quem e pode retirá-la ou seguir sem esperar.
A cobertura é a que o mestre marca, e mover-se não a apaga; a cobertura total deixa o alvo fora de alcance para o jogador, e o mestre é [avisado](#o-aviso-do-mestre).
A economia do turno, o número de alvos e o limite de tamanho da agarrada valem também sem mapa.
Uma magia que mantém uma área guarda quem está nela no lugar dos quadrados ([RN-37](#rn-37-áreas-que-as-magias-mantêm-no-mapa)).
**Os alvos de uma magia** seguem o número de criaturas do SRD também nesse modo.
Similaridade e Muralha de Gelo pedem até 10 criaturas, e o mestre aplica as demais.
Lentidão pede até 6 e Respirar na Água até 10.
Uma magia sem criatura para escolher (um ponto, um objeto, um lugar) não pede alvo.
Escudo de Fogo e Porta Dimensional pedem só quem conjura.
Além desse número o mestre é [avisado](#o-aviso-do-mestre).
Quem conjura pode ser o alvo do próprio ataque de magia, com mapa ou sem ele.
Raio de Fogo ou Raio Guiador podem ser mirados em quem conjura, e a jogada é feita contra a Classe de Armadura de quem conjura.
Um ataque com arma contra si mesmo continua recusado.
Uma conjuração sem alvo nunca mira quem conjura por conta própria.
Mover por quadrados, pôr no mapa, a prévia de alcance, armadilhas, névoa, portas, os lugares das criaturas invocadas e os olhos do familiar não existem nesse modo, e pedem um mapa.
Tudo o mais (iniciativa, turnos, ações, ataques, magias, dano, reações, condições, testes contra a morte, destaques, registro, desfazer, XP) é igual.

<a id="rn-25-junto"></a>
**Quem está junto de quem.**
O combate guarda quais criaturas de lados opostos estão a até 1,5 m uma da outra ("junto").
- **O que marca um par,** acertando ou errando:
  - um ataque corpo a corpo com alcance de 1,5 m, contando a arma de arremesso e o ataque de magia de toque;
  - qualquer ataque que quem rola diz ser feito de "Junto" ([a distância](#rn-25-distancia));
  - a lista do próprio mestre.

  Um ataque preparado e um ataque lendário também marcam.
  Um ataque de oportunidade, um ataque que o mestre faz como reação à mão e um projétil arremessado de volta não marcam; o ataque que o bruxo cede ao familiar (Pacto da Corrente) marca.
- **O que desmarca:**
  - um dos dois gasta movimento (andando, rastejando ou num salto em distância; levantar-se e um salto em altura mantêm o par);
  - um dos dois conjura uma magia que o teleporta (Passo Nebuloso), o que leva só os pares de quem conjura;
  - um personagem cai a 0 pontos de vida (a cura não traz o par de volta; desfazer o que o derrubou traz);
  - um dos dois sai do combate (uma criatura a 0 pontos de vida fica fora da conta enquanto está caída e, se voltar a ficar de pé, está onde estava);
  - o mestre o tira da lista;
  - o mestre diz que um ataque entre os dois é feito de mais longe.

  Um empurrão e uma forma animal, assumida ou deixada, mantêm os pares.
- **O que ele dá,** como 1,5 m dá num mapa:
  - um alvo derrubado dá vantagem (de mais longe, desvantagem);
  - um acerto num alvo paralisado ou inconsciente é um acerto crítico;
  - um ataque à distância com um inimigo junto do atacante, que o vê e não está incapacitado, tem desvantagem;
  - um aliado do atacante junto do alvo, não incapacitado, dá a vantagem das Táticas de Matilha a um atacante que as tem.
- **Quem lê.**
  O mestre lê todos os pares.
  O jogador lê só quem está junto do próprio personagem e das criaturas que controla, entre os que ele vê, em "Combate sem mapa" ("Junto de você: Goblin.").
  A tela da mesa não lê nada disso.
  Uma criatura que o jogador não vê conta na rolagem do mesmo jeito, e o motivo aparece como "Outra fonte", sem nome.
- **Depois de um ataque** que juntou os dois, quem rolou lê "Lira e Goblin agora estão juntos.".
  Depois de um movimento que os separou, quem o gastou lê "Goblin saiu de perto de Lira.".
- **A lista do mestre.**
  Em "Onde cada um está", o mestre define para um combatente a cobertura e a lista inteira de quem, do outro lado, está junto dele, do começo do combate (a iniciativa inclusive) até ele acabar.
  Ela não escreve linha no registro, e "Desfazer" não a desfaz.
- **Desfazer.** Desfazer um ataque, uma conjuração, um movimento ou um dano devolve os pares que ele pôs ou tirou.
  A lista do mestre fica como ele a deixou.

<a id="rn-25-distancia"></a>
**A que distância está o alvo.**
Cada jogada de ataque diz a que distância está o alvo, e a escolha vale só para aquele ataque.

| Ataque | O jogador escolhe | O mestre escolhe |
| --- | --- | --- |
| Corpo a corpo com alcance de 1,5 m, sem arremesso | nada: é feito de junto | nada |
| Corpo a corpo com alcance maior, sem arremesso | "Ao alcance" ou "Além do alcance" | "Junto (1,5 m)", "Ao alcance" ou "Além do alcance" |
| Arma corpo a corpo de arremesso | "Junto (1,5 m)" (só com alcance de 1,5 m), "Ao alcance", "Longe" ou "Além do alcance" | as quatro |
| Arma ou magia à distância | "Ao alcance", "Longe" ou "Além do alcance" | as quatro |

- "Longe" só é oferecido a um ataque com alcance longo.
- **Quando nada é dito,** o ataque é feito de junto se os dois já estão juntos, ou se é um ataque corpo a corpo ou uma arma de arremesso com alcance de 1,5 m; senão é "Ao alcance".
- **Um jogador já junto do alvo** não é perguntado: a tela diz "Vocês estão juntos" e o ataque é feito de junto.
  Para se afastar, o jogador gasta movimento.
- **"Ao alcance" é mais longe que 1,5 m:** um alvo derrubado dá desvantagem.
- **"Longe"** dá desvantagem, como o alcance longo num mapa.
- **"Além do alcance":** o jogador é recusado, e nada é rolado nem gasto.
  O mestre é [avisado](#o-aviso-do-mestre) e pode seguir, e o ataque rola como além do alcance longo num mapa.
- **Só a escolha do mestre separa um par:** um jogador que diz "Ao alcance" ou "Longe" de um alvo junto dele ataca de junto.
- **Que jogadas perguntam.**
  Um ataque com arma, de criatura ou lendário, um truque de ataque, cada alvo de uma magia que rola para acertar (para todos os raios), e um ataque ou uma magia preparada na hora do uso.
  Um modo melhor pedido com "Pedir ao mestre" é pedido para uma distância, e a aprovação do mestre vale só para uma jogada feita dela.
  Uma jogada que espera um dado ou uma reação guarda a distância de onde foi feita.
  O ataque que o bruxo cede ao familiar pergunta como qualquer outro. Um ataque de oportunidade, um ataque como reação à mão e um projétil arremessado de volta não perguntam nada, e o segundo alvo da Magia Duplicada não tem escolha: vale o que vale quando nada é dito.

**O que cada lado vê.** Uma criatura que a outra não vê a ataca com vantagem e é atacada por ela com desvantagem, para os dois lados. Sem grade uma área é só a lista de quem está nela, então nenhuma nuvem nem Escuridão é lida num ataque: o mestre escolhe o modo, e o modo que o mestre escolhe vale sobre qualquer fonte. Num mapa sem névoa as áreas contam no ataque e a luz não, e o seletor de modo do mestre diz isso ([RN-37](#rn-37-áreas-que-as-magias-mantêm-no-mapa)).

Veja a ADR-0017, a [Arquitetura](../../architecture/play/theatre.md) e o [Design](../../design/README.md).

## RN-26: Portas

Uma porta fechada bloqueia movimento, visão e luz, como uma parede, e conta como parede para a cobertura.
Um personagem que anda até ela a abre, a menos que esteja trancada.
O mestre abre, fecha e tranca qualquer porta, no editor e na sessão, e destranca pintando.
Uma grade levadiça bloqueia a passagem, não a visão nem a luz.
Uma porta secreta é uma parede para os jogadores até o mestre revelá-la; depois disso é uma porta fechada.

- **Andar abre.** Todo combatente abre as portas fechadas que o caminho dele cruza, inclusive os NPCs que o mestre move. O registro diz "Toren abriu a porta" a quem viu ou lembra da porta, e ao jogador de quem andou. Um movimento forçado, como um teletransporte, não anda.
- **Só a porta no caminho.** Para uma criatura de mais de um quadrado, uma porta está no caminho quando não dá para fazer o passo sem o quadrado dela. Se um bloco um tamanho menor passa com a porta fechada, espremendo-se, a porta continua fechada, a criatura não ocupa o quadrado dela e a tranca não para ninguém: um urso que segue por uma passagem não abre nenhuma das portas das paredes laterais. Quando todo jeito de passar precisa da porta, como a que fecha a passagem de lado a lado, ela abre, ou para o movimento. Quando qualquer uma de várias portas serviria, como numa porta dupla, todas abrem. Os quadrados oferecidos antes do movimento seguem a mesma regra, assim como o andar de um NPC, o arrasto livre do mestre e o arrasto de uma criatura agarrada.
- **Parar.** Um movimento para antes de uma porta trancada, de uma grade levadiça ou de uma porta secreta, e cobra só o que foi andado. Só a porta trancada o diz: "A porta está trancada." Uma grade levadiça ou uma porta secreta para o jogador com "Você parou antes: algo bloqueou o caminho.", e, depois de o mestre arrastar um token, "Uma grade levadiça ou uma porta secreta parou o movimento. Abra a porta (toque nela no mapa) e mova de novo."
- **Desfazer** um movimento põe o personagem de volta e deixa a porta aberta.
- **O que o jogador sabe.** Uma porta trancada parece fechada ("Porta fechada"; a legenda nunca diz "trancada" nem "secreta"): o jogador descobre tentando, e o app não lembra. Uma porta secreta é uma parede em tudo que o jogador recebe, nunca uma porta (RN-10). Pintar uma mudança que nenhum jogador vê não muda nada para eles.
- **A masmorra gerada** (MR-010) preenche as portas. Uma porta com armadilha continua sendo a mesma porta e ganha um aviso para o mestre na lista de salas; o mapa não ganha ponto de armadilha.
- **Uma porta pintada sobre uma criatura** é permitida. Num mapa com névoa a criatura continua escondida até a porta abrir, e o editor avisa o mestre antes de pintar uma porta num quadrado ocupado ou de pôr uma porta fechada, trancada ou secreta num quadrado com token.

Na tela: a ferramenta "Porta" do editor (um toque por quadrado do desenho: abre uma passagem numa parede com piso dos dois lados, troca o tipo, "Tirar a porta" devolve a parede); o mestre abre, fecha e tranca na sessão pela ficha da porta e revela a secreta depois de uma pergunta.
Testes: `e2e/tests/doors.spec.ts` (`@RN-26 @RN-10`).
Como é construído: [Arquitetura](../../architecture/maps/doors.md).

## RN-27: Quebra-cabeças

O jogador nunca recebe a resposta de um quebra-cabeça.
Ele recebe só o estado (as luzes, as rodas, os símbolos, a mensagem cifrada), a pista do mestre, as dicas soltas, quem fez a última jogada (o nome do personagem) e, depois de resolvido, o que aconteceu.
Nos símbolos giratórios ele também lê o mural a copiar e a regra de como os pilares giram juntos: o desafio são os movimentos, não adivinhar o alvo.
A solução da fechadura nunca é enviada, e o objetivo das luzes (todas apagadas) é implícito.
Todo movimento vai para o servidor, que confere se resolveu o quebra-cabeça.
Depois de resolvido, o quebra-cabeça para, o mestre é avisado, e acontece o que o mestre escolheu em "Ao resolver": só o aviso, abrir uma porta, revelar um ponto do mapa ou revelar uma pista a quem resolveu.

| Tipo | O que os jogadores fazem |
| --- | --- |
| "Apagar as luzes" | Uma grade de 3 a 7 de lado; cada toque alterna a luz tocada e suas quatro vizinhas. |
| Fechadura de combinação | De 2 a 6 rodas de dígitos, letras ou runas nossas, com a pista do mestre. O mestre escolhe o começo. |
| Símbolos giratórios | De 3 a 6 pilares com 3 a 6 símbolos nossos, que podem girar junto com os vizinhos. |
| Charada | Digitar a resposta. O mestre escreve até 500 caracteres e de 1 a 10 respostas aceitas. |
| Sequência | O mestre toca de 3 a 8 sinos em 3 a 12 passos (pelo menos dois sinos diferentes); os jogadores a repetem. |
| Cifra | Uma mensagem cifrada por um deslocamento de 1 a 25 letras ou por uma palavra-chave; os jogadores digitam o texto claro. A chave é uma pista da aventura. |

- **Começos.** O começo de "Apagar as luzes" e o dos símbolos é gerado e nunca já está resolvido. "Recomeçar" volta ao mesmo começo; "Gerar outro começo" é uma ação à parte. A fechadura não tem começo gerado.
- **As respostas digitadas** são comparadas sem maiúsculas, acentos, pontuação nem espaços extras ("  A Sombra! " é "a sombra"). Um jogador nunca recebe as respostas aceitas, nem o que outro jogador digitou; só o mestre lê.
- **A sequência** é mostrada por "Tocar a sequência" (só o mestre), passo a passo, e nunca é enviada de novo depois que termina; para vê-la outra vez o mestre a toca outra vez. Os jogadores só jogam depois que ela foi tocada. Um sino errado zera a tentativa, e qualquer jogador pode tocar com o próprio personagem.
- **A chave da cifra** é uma pista de cena que o mestre liga ao quebra-cabeça. O jogador lê só que a chave existe e, depois que o personagem dele achou a pista, pode lê-la nas notas.
- **Dicas.** O mestre as escreve e as libera uma a uma ("Mostrar a próxima dica"), ou um jogador ganha a próxima passando num teste de perícia contra a CD do mestre (de 1 a 30, nunca mostrada ao jogador), no app ou com o dado físico (RN-18). Passando, só aquele jogador recebe a dica. Falhando, ele não pode tentar a mesma dica de novo até o mestre liberá-la. O mestre lê toda tentativa.
- **Informação dividida.** Até 8 partes de 300 caracteres, cada uma para um personagem de jogador vivo e ativo. Cada jogador lê só a sua parte e o nome de quem tem as outras. O mestre vê a parte de um personagem morto marcada "Parte de um personagem morto".
- **Os movimentos são seguros de repetir.** Toques e giros são relativos, então dois ao mesmo tempo contam os dois. Um toque repetido, ou um cuja resposta se perdeu, não libera uma segunda dica nem apaga os movimentos feitos desde então.
- **"Ao resolver":** o texto do mestre (até 200 caracteres) ou uma linha genérica: "Uma porta se abriu.", "<nome do ponto> apareceu no mapa." ("Algo apareceu no mapa." quando os jogadores não veem aquele mapa) ou "Você ganhou uma pista." A pista vai só a quem resolveu. Abrir uma porta a abre em qualquer estado.
- **Consequências ("Ao errar"), opcionais e combináveis.** Um movimento errado pode disparar um ponto de armadilha do mapa uma vez (ninguém é pego; o mestre decide o efeito e o arma de novo para repetir), gastar uma das tentativas do jogador (de 1 a 10 por rodada) e contar para um limite de movimentos (de 1 a 200) e um limite de tempo (de 10 s a 4 h; na sequência, a partir do primeiro toque da rodada). Chegar a um limite para o quebra-cabeça sem resolvê-lo; o mestre lê o motivo e o jogador lê uma linha neutra. Uma rodada começa quando o quebra-cabeça é mostrado e a cada "Recomeçar". O jogador lê a armadilha só pelo nome do ponto, depois que dispara e só se vê o ponto. Num combate sem mapa (RN-25) nada dispara, e o movimento errado conta do mesmo jeito. Num combate no mapa da armadilha, o disparo pertence ao combate e ao registro dele.
- O registro da sessão guarda só quando um quebra-cabeça foi mostrado, resolvido, reiniciado e fechado.

Mais ideias: [MR-047](historias.md#mr-047-mais-quebra-cabeças). Como é construído: [Arquitetura](../../architecture/play/puzzles.md).

## RN-28: Imagens geradas por IA

Só o mestre gera e edita imagens, com um limite de imagens por campanha por mês (padrão 20).
As imagens vão para a galeria da campanha, escondidas dos jogadores como qualquer imagem (RN-10).
Uma recusa do serviço aparece em português.

- **O que vai para o serviço de IA.** O desenho do mapa, a lista de salas de uma masmorra gerada (no mapa texturizado), o texto que o mestre escreve e as imagens de referência que o mestre escolhe na galeria. Nunca dados pessoais: o nome, o e-mail de uma pessoa ou a ficha de um jogador.
- **Três modos.** Arte de cena, a vista isométrica de um mapa e o mapa texturizado, que acompanha a grade.
- **Só o que os jogadores veem.** A arte de cena e a vista isométrica mostram só o que os jogadores veem agora: os quadrados que algum personagem vê, as criaturas que os jogadores veem e uma porta secreta não revelada como parede. O mestre escolhe quais NPCs e inimigos aparecem, entre os que os jogadores veem agora; um NPC com um token que os jogadores não veem não entra, nem pelo retrato. Num mapa sem névoa, o mapa inteiro vai, exceto o que está escondido dos jogadores. As outras salas e os inimigos escondidos ficam de fora, de modo que a imagem soma imersão em vez de estragar a descoberta.
- **O mapa texturizado** parte do mapa inteiro, porque a névoa já o esconde de cada jogador. Ele não leva criatura nenhuma, porque pode virar o mapa que os jogadores leem. "Usar como imagem do mapa" o troca sem apagar as camadas nem o que os jogadores viram. É recusado, com um motivo, se o mapa mudou desde então (a imagem, a grade, a calibração ou as paredes que o desenho mostrava). Num mapa com névoa a imagem do mapa continua sendo só a do mapa. Uma imagem de mapa com mais de 16 megapixels não vira um mapa texturizado.
- **Durante um combate no mapa** nenhum NPC é oferecido como imagem de personagem.
- **Cancelar.** "Cancelar" antes de o pedido sair do servidor devolve a vaga. Depois, só interrompe a espera: a vaga continua gasta e a imagem, se chegar, vai para a galeria. Uma recusa, uma resposta vazia ou uma chave que o serviço rejeitou devolvem a vaga; um tempo esgotado ou uma conexão cortada a mantêm gasta. Repetir um pedido nunca gasta duas vezes.
- **Editar** uma imagem gerada envia a imagem anterior, o pedido original e o novo, e o serviço não guarda nada.

Os números (limites mensal e diário, o custo) estão em [Operação](../../operations/reference.md#generated-images-the-gemini-api).
Os limites que protegem o servidor estão na RN-30.
Veja a ADR-0019, [MR-039](historias.md#mr-039-imagens-geradas-para-masmorras-e-cenas) e a [Arquitetura](../../architecture/maps/image-generation.md).

## RN-29: Monstros no combate

Um monstro do bestiário ([MR-042](historias.md#mr-042-bestiário)) entra no combate como NPC.
O mestre o põe com "Pôr no combate", com os pontos de vida médios ou rolados, e a iniciativa de cada um.
O jogador lê só a palavra de estado (RN-20), nunca pontos de vida, classe de armadura nem iniciativa, e um monstro escondido não chega a ele.
O mestre lê a ficha da criatura do SRD ("Ficha da criatura"), o nível de desafio (ND) e os pontos de vida rolados; a linha do registro sobre eles é só do mestre.
Uma criatura com Sensibilidade à Luz do Sol (drider, drow, duergar, kobold, espectro, wight, aparição) ou Fraqueza à Luz do Sol (sombra) rola com desvantagem enquanto está na luz do sol que o mestre ligou: a Sensibilidade nos ataques e nos testes de Percepção que dependem da visão, a Fraqueza nos ataques, nos testes de atributo e nas salvaguardas. A Escuridão vence o sol. Uma criatura maior que um quadrado está na luz do sol quando algum quadrado do espaço dela tem sol e não tem escuridão mágica, um quadrado numa parede incluído. O app trata todo teste de Sabedoria (Percepção) como dependente da visão para a Sensibilidade à Luz do Sol; quando um teste depende da audição ou do olfato, o mestre concede ou tira a desvantagem à mão. A frase da rolagem nomeia o traço e é só do mestre (RN-20).
Os ataques da criatura seguem a regra de crítico da mesa (RN-24), e o Ataque Múltiplo segue o SRD 5.1: o mestre joga a rotina da criatura, um ataque depois do outro, cada um com o próprio alvo; o servidor conta os ataques, e a ação conta como usada quando a rotina termina ou o mestre a encerra.
O cartão do mestre passa ao próximo ataque da rotina: o primeiro que ainda tem ataques, e com 2 × Garras ele oferece as Garras duas vezes.
Um ataque que o mestre escolhe à mão continua escolhido até ser rolado.
Um monstro tem uma ação, uma ação bônus e uma reação por turno, como um personagem; o Ataque Múltiplo, as ações lendárias e as características da ficha dão o resto.
Algumas características dão um ataque à ação bônus: Rampage (gnoll, hiena gigante: mordida), Pounce (leão, pantera, tigre, tigre-dentes-de-sabre, homem-tigre nas formas híbrida e de tigre: mordida) e Trampling Charge (elefante, mamute, tricerátops: pisão; górgona, cavalo de guerra: cascos).
Enquanto a ação ou um ataque do Ataque Múltiplo está livre, esse ataque a gasta.
Quando nenhum sobra, ele gasta a ação bônus, sem aviso.
Com a ação bônus também usada, o mestre recebe um aviso e o jogador é recusado.
O app não verifica o que a característica pede antes (um abate, um alvo caído): o mestre julga.
Um druida na forma de uma criatura dessas tem o mesmo ataque.
As ações do turno cabem numa rotina do Ataque Múltiplo: um passo que não é ataque (o Olhar Pavoroso de uma múmia, a Presença Aterradora de um dragão) faz parte dessa única ação, antes, entre ou depois dos ataques, tantas vezes quanto a rotina diz.
Um ataque depois do último, um passo feito uma vez a mais e um passo que o app não consegue ler da ficha geram o [aviso do mestre](#o-aviso-do-mestre).
Um NPC feito a partir de uma ficha do Bestiário também tem os ataques que a ficha dele não guarda: os de dano fixo, os sem dano e os que vêm depois do terceiro.
Um que o mestre tirou da ficha continua fora, e um que o mestre escreveu com o mesmo nome fica no lugar dele.
O XP por inimigos soma o ND de cada monstro: 3 Bandidos, ND 1/8, dão 3 × 25 = 75 XP, 18 para cada um de quatro jogadores e 3 de sobra.
"Criar NPC" no bestiário faz uma ficha de NPC com nome a partir de uma criatura.
O construtor de encontros ([MR-043](historias.md#mr-043-gerar-encontros)) põe seus monstros salvos pelo mesmo caminho com "Começar este combate", e um jogador nunca recebe o encontro salvo.
No teatro da mente (RN-25) os monstros não têm quadrado.
Um monstro com Resistência Lendária (3/dia, SRD 5.1) pode ter sucesso num teste de resistência que falha, por escolha do mestre.
Nos testes de resistência que o mestre rola por ele (o de um efeito e o de concentração) ele pede a característica junto com a rolagem.
Uma rolagem que falha vira sucesso e gasta um uso.
Uma rolagem que tem sucesso não gasta nada, uma criatura sem a característica ou sem usos é recusada sem nada mudar, e os usos de um monstro são do combate (um combate novo começa com todos).
A linha do registro do mestre diz a rolagem e a escolha; a do jogador diz que o teste de resistência teve sucesso (RN-20).
Quando a magia de um jogador com teste de resistência alcança o monstro (num alvo ou em vários) e o jogador de quem conjura vê a criatura, o lançamento espera o mestre (RN-31), quer o teste de resistência tenha passado, quer tenha falhado. Um d20 rolado para um lançamento ou um efeito de acerto que espera vale: o alvo que passe a falhar sozinho no teste nesse meio tempo é contado com os dados como foram rolados.
A espera não revela nada sobre a rolagem: o jogador lê a mesma espera e o mesmo resultado nos dois casos.
Ele vê as rolagens que falharam e transforma as falhas que escolher, um uso cada, ou deixa como estão.
Quando todos esses testes de resistência passaram, não há nada a oferecer e ele deixa o lançamento seguir.
Os mesmos dados resolvem o lançamento.
O teste de resistência de um efeito de acerto (Golpe Atordoante, uma técnica da Mão Aberta, o efeito do ataque de uma criatura) funciona do mesmo modo.
O jogador do monge responde à oferta e lê "Esperando o mestre", seja qual for a rolagem.
O mestre vê o teste falhado, se houver, e o transforma em sucesso ou o deixa como está, um uso cada.
O efeito então vale como o teste terminou: o ki é gasto e o efeito se aplica só a um alvo que falhou.
Enquanto um efeito espera, nenhuma oferta de efeito de acerto do combate é respondida.
O jogador lê só a espera e depois um teste que passou ou falhou, nunca a rolagem, os usos nem a característica (RN-20).
O teste de resistência que a área de uma magia (por exemplo Raio Lunar ou Espíritos Guardiões) pede a essa criatura é pedido só ao mestre, como é pedido ao personagem de um jogador: ele rola e, numa falha, pode usar a característica.
Quando o jogador de quem conjurou a área vê a criatura, ou a área é de uma criatura do mestre, todo jogador lê a espera e depois um teste que passou ou falhou, nunca a rolagem, os usos nem a característica (RN-20).
Quando esse jogador não a vê, a pergunta não segura nada e o combate continua.
Uma criatura sem a característica ou sem uso sobrando é rolada na hora.
A característica não é oferecida em nenhum outro teste de resistência: o de uma armadilha, Expulsar Mortos-Vivos, Repreensão Infernal ou uma manobra de provocação.
Um monstro com a reação Aparar (Capitão Bandido, Erínia, Gladiador, Cavaleiro, Marilith, Nobre) pode somar 2 a 5 à sua classe de armadura contra um ataque corpo a corpo com arma que o acertaria (RN-31).
O servidor decide o Aparar sozinho, sem janela, para que uma espera nunca diga aos jogadores quais NPCs têm a reação (RN-10).
Quando o bônus transforma um acerto em erro, é um erro, e os jogadores leem um erro mais a linha "<nome> aparou o ataque.", sem número, quando o mestre não escondeu deles nem a criatura nem o atacante.
Quando não transformaria, nada muda e nada espera.
O mestre lê os números no registro e pode pôr uma criatura em "Perguntar" para responder por ela numa janela; o jogador nunca lê o modo, o bônus nem a classe de armadura (RN-20).
As outras reações dele (Dividir, Grito, Pegar Pedra, Máscara Inquietante...) são texto na ficha da criatura que o app não resolve.
Uma criatura com ações lendárias (SRD 5.1) tem 3 por rodada, como o SRD dá a toda criatura lendária.
Elas são só do mestre e voltam no começo do turno da própria criatura.
O mestre as gasta no fim do turno de outra criatura, nunca no turno da própria criatura e nunca enquanto ela está incapacitada ou derrotada.
Cada opção custa o que a ficha diz (1 a 3) do total da rodada, e um gasto além do que resta é recusado.
Um ataque ou um movimento passa pelo fluxo comum de ataque ou de movimento.
Uma opção que o motor não resolve é oferecida como texto e conta do mesmo jeito.
Nenhum gasto é permitido enquanto uma janela de reação ou uma espera aguarda resposta.
Os jogadores não leem nenhum gasto, só a linha comum de ataque ou de movimento (RN-20).
O mestre conjura qualquer magia do NPC da vez pelo cartão dele: com os espaços dele, o espaço que escolher também numa magia de área, e a CD e o bônus de ataque de magia dele.
As reações vêm pela janela delas (RN-31), e uma magia com tempo de conjuração longo demais para um combate não é conjurada nele.
A magia de invocação de um NPC só é registrada quando o app criaria as criaturas dela, o NPC conhece a magia (não é de uma característica da mesa) e ela gasta uma ação ou uma ação bônus: do SRD, Conjurar Animais (as outras três para as quais ele cria criaturas, Animar Mortos, Encontrar Familiar e Encontrar Montaria, demoram demais para um combate), e uma magia de invocação própria da mesa. O espaço ou o uso, a ação ou ação bônus e a concentração são gastos, nenhum alvo é pedido, nenhuma criatura é criada e o mestre as adiciona ao combate. As outras magias de conjuração do SRD, como Conjurar Seres da Floresta, continuam a nomear um alvo.
Um NPC feito à mão que conjura guarda os espaços de magia e os usos por dia que gastou, de um combate para o outro, até o descanso longo da mesa.
Um monstro em combate começa cada luta com todos os seus espaços e usos, porque cada luta traz um indivíduo novo.
Várias cópias de um NPC feito à mão começam com a contagem que o NPC guardou, e ele guarda a maior contagem que uma cópia atingiu, não a soma.
Um descanso curto devolve a um NPC persistente as ações que recarregam depois de um descanso curto ou longo, e nada mais.
Uma ação de monstro com limite é imposta pelo servidor: "Recarga 5–6" (SRD 5.1: Recharge 5-6), "3/dia" (3/Day) e a que volta depois de um descanso.
Um uso a gasta, na mesma mudança do ataque ou da ação, e uma ação gasta é recusada sem mudar nada.
A recusa diz que a ação não recarregou ou não tem mais usos, ao mestre e ao jogador que controla o monstro.
No começo do turno do monstro o servidor rola um d6 para cada ação de Recarga gasta, na ordem da ficha, e uma face dentro do intervalo a deixa disponível de novo.
Um monstro derrotado não rola, e uma ação com usos por dia ou depois de um descanso não volta num combate.
O mestre e o jogador que controla o monstro leem o que resta de cada ação com limite e uma linha do registro com o d6.
Os outros jogadores não leem nenhum dos dois, e o turno parece o mesmo para eles com ou sem a rolagem (RN-20).
"Desfazer última ação" devolve o uso; a rolagem não se desfaz.
Um NPC persistente com ficha de criatura (feito a partir de uma criatura) guarda o que gastou das ações N/dia e da Resistência Lendária até o descanso longo da mesa.
Ele guarda uma ação que recarrega depois de um descanso curto ou longo até o próximo descanso curto ou longo.
O descanso longo devolve as três, e o descanso curto devolve só a última.
Várias cópias dele começam com a contagem que o NPC guardou, e ele guarda a maior contagem que uma cópia atingiu, não a soma.
Uma ação de Recarga e as ações lendárias de uma rodada não são guardadas: um combate novo começa com toda ação de Recarga disponível.
Um monstro começa todo combate com todas as ações e usos, e um NPC sem ficha de criatura não tem limites.
Como é construído: [Arquitetura](../../architecture/play/creatures.md) e [encontros](../../architecture/play/encounters.md).

### O aviso do mestre

Uma criatura do mestre, a conjuração do próprio mestre e um personagem de jogador por quem o mestre age são presos às regras que um jogador segue.
Quando uma chamada do mestre quebra uma delas, nada é escrito, gasto nem rolado, e o mestre lê um aviso só, "Isso quebra uma regra", que lista toda regra quebrada com o alvo e os números.
"Fazer mesmo assim" manda a mesma chamada de novo e ela passa; "Cancelar" deixa tudo como estava.
A confirmação cobre só as regras que o aviso nomeia: uma chamada que quebra outra é avisada de novo.
A chamada de um jogador que quebra uma regra é recusada.
Uma jogada dentro das regras não avisa, salvo o passo de um Ataque Múltiplo ou a ação bônus ou a reação extra de uma ficha que o app não consegue ler.

| Regra | O que a quebra |
| --- | --- |
| Alcance da magia | Um alvo listado, o ponto de uma área, uma magia rolada como ataque, o quadrado de um teletransporte ou um toque (Revivificar incluído) além do alcance, num combate ou fora dele |
| Alcance | Um ataque além do alcance da arma ou do alcance longo de um ataque à distância; agarrar ou empurrar além do alcance natural da criatura; Ajudar além de 1,5 m |
| A distância de uma ação da ficha | Uma criatura que a ação escolhe, mais longe que a distância que o texto da ação dá, em pés (RN-38) |
| A distância do comando | Andar, levantar, atacar ou agir com uma criatura que a ação bônus do dono comanda, mais longe do dono do que a entrada diz |
| Cobertura total | Um ataque ou uma magia contra um alvo em cobertura total |
| A ação, a ação bônus, a reação | Uma parte do turno que já foi usada |
| Os ataques | Um ataque depois do último que a ação Atacar ou o Ataque Múltiplo dá |
| Uma arma com recarga | Um segundo tiro da mesma arma na mesma ação (RN-02) |
| Magia de ação bônus | Uma segunda magia no turno que não é um truque de 1 ação |
| O tamanho na agarrada | Agarrar ou empurrar uma criatura mais de um tamanho acima |
| O número de alvos | Mais alvos, ou raios, do que a magia leva com o espaço |
| O porte no agarrão de um ataque | O agarrão do acerto de uma criatura num alvo maior do que o texto do ataque permite, no "Aplicar" (RN-40) |
| Um ataque que já segura | Uma rolagem de ataque contra outra criatura enquanto o atacante segura tantas quantas aquele ataque permite, e o "Aplicar" do agarrão dele quando outra agarrada desse ataque veio depois da rolagem (RN-40) |

- **Sem mapa (RN-25)** nenhuma parede é medida, nem distância: o ataque leva [a distância dita](#rn-25-distancia), e "Além do alcance" avisa o mestre; a marca de cobertura total do mestre, a economia do turno, o número de alvos e o tamanho na agarrada avisam do mesmo jeito.
- **Uma criatura sem quadrado** no mapa fica a critério do mestre quanto a alcance e distância.
- **Continuam do mestre, sem aviso:** a proximidade entre os alvos de uma magia e as ferramentas à mão (mover um token, condições, efeitos, pontos de vida e o desfazer).
  Uma poção recusa o mestre como recusa o jogador, e Cura pelas Mãos, pontos de feitiçaria e Inspiração de Bardo usados pelo mestre não geram aviso.
  Também não geram aviso o mestre assumir uma Forma Selvagem ou ver pelos olhos de um familiar com essa parte do turno já gasta.
- **Continuam recusados:** uma ação fora do turno da criatura, um alvo derrotado ou morto, uma pergunta que espera resposta, falta de espaço de magia ou de uso, e mais alvos do que qualquer conjuração leva.
- **Uma agarrada confirmada de além do alcance**, ou a dada pelo acerto de um ataque confirmado de além do alcance, vale à distância em que foi feita ou mais perto, e termina quando os dois se afastam mais (RN-34).
- **Perguntado uma vez.** O mestre que confirma um ataque com a ação já gasta (depois de uma Disparada, por exemplo) dá à criatura aquela ação Atacar inteira, e o resto dos ataques dela não pergunta nada.
  O ataque que responde a uma oferta de ataque de oportunidade feita à mão, e uma ação preparada que é solta, não são perguntados de novo por uma regra já confirmada.
  Uma conjuração que leva tempo é perguntada quando começa.
  Uma chamada que ficou esperando uma reação ou um dado passa quando roda de novo, e uma regra que ela não quebrava quando foi feita é dita no registro como qualquer outra, aos mesmos leitores.
- **O que o registro guarda.** A linha de uma chamada que passou por cima de uma regra diz "O mestre seguiu mesmo assim" e as regras, e o registro de uma conjuração fora de combate também.
  O mestre lê, e o jogador dono do combatente que quebrou a regra também.
  O dono do alvo, outro jogador e a tela da mesa não leem (RN-10).
  Esse dono não lê uma cobertura total que o jogador dele não conhece.

## RN-30: Limites do que uma conta cria

Esses limites impedem que uma conta encha o servidor. Os números são padrões escolhidos pela engenharia e configuráveis ([Operação](../../operations/reference.md#abuse-limits)).

| Limite | Valor |
| --- | --- |
| Campanhas de que uma conta é mestre | 10 |
| Convites que ainda funcionam numa campanha (não revogados, não expirados, com usos sobrando) | 50 |
| Personagens e NPCs numa campanha, vivos ou mortos, pendentes incluídos. Os NPCs feitos para uma criatura num combate não contam para esse limite; eles têm um limite próprio | 1.000 |
| NPCs feitos para as criaturas de um combate numa campanha | 1.000 |
| Imagens de IA por campanha por mês (RN-28) | 20 |
| Imagens de IA para o servidor inteiro por dia de Brasília | 100 |
| Pedidos de imagem de IA vivos ao mesmo tempo no servidor | 5 (um sendo feito, quatro esperando) |

Opcionalmente, só uma lista de e-mails verificados pode criar campanhas; quem entra por convite joga sem estar nela. Vazia, qualquer um cria.
Duas criações ao mesmo tempo nunca passam de um limite: a última vaga fica com uma delas.
Revogar um convite, deixá-lo expirar ou usar o último uso dele libera uma vaga.
Repetir uma criação que já passou é respondido mesmo numa campanha cheia.
A tela diz o motivo no lugar, onde a pessoa tentou, sem erro genérico.
Limites de taxa por IP e por usuário barram scripts ([Arquitetura](../../architecture/api.md#abuse-limits)).

## RN-31: Reações e a janela de reação

Uma criatura tem uma reação por rodada, que volta no início do turno dela.
Uma criatura incapacitada, inconsciente ou com 0 PV não reage (SRD 5.1, "Reactions").
Quando acontece algo que uma reação pode mudar, o jogo espera por quem pode reagir.
Ninguém fica sabendo mais do que as regras deixam.
Uma reação que exige ver pergunta aos olhos e aos sentidos do próprio reator, a partir dos quadrados do espaço dele, como o ataque de oportunidade (RN-21).
Para o personagem de um jogador, o jogador também precisa ver a criatura.
Uma reação só exige ver quando a regra dela exige.
Esquiva Sobrenatural, Repreensão Infernal, Contramágica, Palavras de Interrupção, Proteção, o Aparar de um monstro, uma característica com reação e o ataque de oportunidade exigem.
Escudo Arcano, Defletir Projéteis, Queda Suave, Queda Lenta e a manobra da mesa que reduz o dano de um acerto corpo a corpo não.
A Queda Suave pede só a distância: o personagem de um jogador é perguntado sobre um companheiro do grupo que cai a até 18 m, com luz ou sem, cego ou não.
A queda de uma criatura do mestre que o jogador não vê (escondida, ou em uma casa da névoa que o jogador não vê) não abre janela de Queda Suave, e a criatura não é citada em nenhuma (RN-10).
Uma oferta de ataque de oportunidade que espera continua quando o reator está cego e ainda percebe quem se move.
O jogador da reação de um NPC lê "Esperando o mestre".
Uma magia que alguém pode responder antes fica à espera, e nada é gasto enquanto isso: quem a conjura lê "Esperando o mestre", seja quem for que a segura, e depois "A resposta veio", sem nada sobre quem pode responder, sobre ser uma reação ou sobre o que aconteceu com a magia (uma magia preparada solta no mapa já gastou o espaço ao ser preparada, então quem a conjura não lê nada sobre gasto).
O mestre que conjura por alguém lê quem se espera.
Um jogador que está lendo uma ficha é avisado ali de uma reação, um teste de resistência, um ataque de oportunidade, a resposta a um agarrar ou empurrar ou a escolha de um empurrão vencido que espera por ele, e de mais ninguém, com "Responder" para a sessão ao vivo.
O teste de concentração, ou o teste que um efeito pede ao sofrer dano, que uma rolagem de dano pede a uma criatura do mestre que o jogador de quem atacou não vê não segura nada: o jogo segue, e o mestre responde quando quiser.
Um teste que segura o combate ainda deixa o dano de uma conjuração entrar nos outros (PM-04): enquanto toda janela aberta que segura for um teste que o dano dessa conjuração pediu (o de concentração, ou o que um efeito pede ao sofrer dano), o mestre aplica o dano rolado da conjuração, de qualquer dos tipos de dano, em todas as outras criaturas.
Ao lado de um teste que um efeito pede, o segundo tipo em quem o deve espera. O teste de concentração só abre depois que os dois tipos entraram em quem concentra, então nada dessa criatura fica esperando.
Os dardos de Mísseis Mágicos não são de nenhuma conjuração e esperam como qualquer outro dano.
Todo o resto também espera: rolar, mover, atacar, conjurar, o turno, o dano de outra conjuração ou de nenhuma, e todo dano enquanto houver aberta uma janela de outro tipo.
O que a magia segurada dá continua enquanto o teste espera, um dano já aplicado continua quando a concentração acaba, e cada dano aplicado se desfaz como qualquer outro.
"Aplicar" fica desligado onde o servidor recusaria e diz por quem espera.
Fica desligado também ao lado do teste que um efeito pede de uma criatura no próprio turno, que pode ser o do fim do turno.
Ao lado de um teste de concentração, a tela lê quem causou o dano e com o quê, não a conjuração; ao lado do teste que um efeito pede ao sofrer dano, não lê nenhum dos dois.
Onde isso não distingue dois danos, o botão fica ligado e o servidor decide.
O teste de resistência de um efeito ou de concentração que uma criatura do mestre faz só entra na espera de um jogador que vê essa criatura.
O mestre responde por todo NPC, e pode responder por um jogador (o aviso diz isso).
Não existe "Pular": toda janela é respondida com "Usar" ou "Deixar passar", ou se fecha sozinha e diz por quê, só para o próprio reator (o reator gastou a reação, não pode mais agir, ou aquilo a que reagiria sumiu).
O que uma reação paga comprou fica quando o reator não pode mais agir: a Repreensão Infernal ainda pede o teste de resistência, e Defletir Projéteis mantém a redução; só o arremesso de volta se perde.
O jogador tem uma pergunta na tela por vez: uma janela de reação, uma oferta de ataque de oportunidade (com o ataque que a responde) ou uma disputa.
Uma pergunta nova espera enquanto a folha na tela ainda pergunta algo: um número digitado, uma escolha, uma chamada a caminho, o arremesso de volta do monge, uma rolagem que espera uma pergunta ou um dano ainda por rolar.
Essa folha guarda o que foi digitado nela, e a pergunta nova abre quando ela se fecha.
A folha de uma pergunta já respondida, ou que sumiu, se fecha quando outra pergunta espera, e essa abre; sem nenhuma, ela fica até "Fechar".
Enquanto um ataque com arma do personagem do jogador espera uma pergunta sobre o seu dado (Sortudo, Inspiração de Bardo), essa pergunta vem primeiro.
As perguntas que pedem um d20 do personagem esperam por ela: o teste de resistência de concentração ou de efeito, a arma ou a magia preparada, a oferta de ataque de oportunidade.
Elas abrem uma por vez quando a pergunta do dado é respondida ou some.
Uma folha na tela que ainda pede uma dessas rolagens se fecha, e a pergunta volta a ser feita depois do dado.
Uma pergunta sem d20 do personagem (Escudo Arcano, um movimento preparado) abre como qualquer outra, e a pergunta do dado nunca abre por cima dela.
A pergunta do dado abre sozinha uma vez; fechada sem resposta, é alcançada pelo botão da página.
O dado que espera em qualquer outra rolagem não faz pergunta nenhuma esperar.

| Reação | O que faz (SRD 5.1) |
| --- | --- |
| Escudo Arcano | Um acerto em quem conjura, ou Mísseis Mágicos: +5 de CA até o início do próximo turno dele; os mísseis não causam dano. |
| Esquiva Sobrenatural (ladino 5) | Reduz à metade o dano de um ataque que o ladino vê, arredondando para baixo. Também vem da escolha Defesa de Caçador Superior. Uma ficha com as duas tem uma só janela. |
| Defletir Projéteis (monge 3) | Reduz um acerto de arma à distância em 1d10 + Destreza + nível de monge; em 0 o monge pega o projétil e, por 1 ki, o arremessa de volta. |
| Repreensão Infernal | 2d10 de fogo (+1d10 por nível do espaço acima do 1º), teste de resistência de Destreza para metade; o Legado Infernal do tiefling a conjura a partir do nível 3, como magia de 2º nível, uma vez por descanso longo com um uso próprio (RN-35). O teste do agressor é do mestre e não pode ser passado. Onde a mesa obriga dados físicos (RN-18), o personagem de um jogador digita o fogo, ou o mestre digita por ele, como em qualquer dano de magia; o de um NPC é rolado no app. |
| Contramágica | Uma magia do nível do espaço ou menor falha; uma maior pede um teste de habilidade de conjuração contra 10 + o nível da magia. O teste soma o bônus de teste de habilidade da ficha para essa habilidade, com Versatilidade incluída. O espaço é gasto. O aviso a um jogador nunca nomeia a magia nem o nível dela. |
| Palavras de Interrupção (bardo do Conhecimento 3) | Gasta uma Inspiração de Bardo e tira o dado de uma jogada de ataque (de arma ou de magia), teste de habilidade ou jogada de dano de uma criatura do outro lado que o bardo vê a até 18 m. No combate, os testes que ela pergunta são a rolagem de uma disputa (agarrar, empurrar, escapar), a resposta a uma disputa e um Esconder-se; a rolagem espera o bardo antes de ser feita. Um teste que uma criatura do lado do mestre faz fora do combate também é perguntado: o mestre o rola ("Teste de um NPC") e cada bardo que pode cortá-lo é perguntado na vez, um de cada vez, só na tela (nenhuma reação é gasta, só o uso da Inspiração de Bardo); o mestre pode "Continuar sem esperar". As Palavras de Interrupção pedem que o bardo veja a criatura e que a criatura o ouça: fora do combate, sem token de ambos no mapa, o mestre diz isso na caixa "Os bardos veem a criatura e ela os ouve". Uma criatura que não ouve o bardo ou é imune a ser enfeitiçada não abre janela, nem uma que o mestre escondeu no mapa (o token) ou que o jogador do bardo não vê no mapa a até 18 m; um bardo cujo jogador a cena aberta não alcança não é perguntado, nem pelo mapa nem pela caixa. Uma criatura que o mestre escondeu só no palco abre janela quando a caixa está marcada, e a pergunta a chama de "uma criatura". O que se julga e quando: o alcance e a visão quando o teste é rolado; fora do combate, a resposta do bardo lê de novo a característica, a configuração "Perguntar", os pontos de vida e os usos da Inspiração de Bardo; no combate, uma janela aberta guarda as configurações com que abriu, e a resposta lê de novo se a reação foi gasta, se o bardo está com 0 pontos de vida, surpreso ou sob uma condição ou efeito que tira a reação, a característica e os usos; se a criatura está escondida a cada vez que a pergunta é lida (um token que o mestre esconde depois da rolagem fecha a pergunta como "Continuar sem esperar", e uma criatura escondida no palco aparece como "uma criatura"), e um bardo cujo personagem saiu do grupo (reserva, morto, apagado) ou cujo jogador está fora da cena aberta deixa a pergunta passar e o próximo bardo é perguntado. Quando ninguém é perguntado, o mestre lê o motivo. A configuração da ficha "Perguntar: todos / só em ataques (padrão) / nunca" escolhe o que ela pergunta: os testes só em "todos". Na jogada de um aliado do bardo, que só a chave abaixo abre, os tipos são os ataques em "só em ataques" e em "todos", o dano e os testes só em "todos", e nada em "nunca". A chave "Também nas jogadas de aliados" (desligada por padrão) faz o bardo ser perguntado também na jogada de uma criatura do seu próprio lado, que não seja ele, com os mesmos testes de alcance, visão, audição, encanto, reação e usos; desligada, só as jogadas do outro lado são perguntadas. A chave vale só no combate: a pergunta na jogada de um aliado fora do combate não é coberta. O bardo nunca corta a própria jogada. O dono do bardo e o mestre mudam "Perguntar" e a chave com SetCuttingWords, na ficha travada e em um combate em andamento. A mudança vale a partir da próxima jogada que abre uma janela, e uma janela já aberta guarda o que abriu. O "Perguntar" fica depois do combate. A chave desliga no fim de cada combate, quando o mestre o encerra ou a sessão de jogo termina, e quando o bardo sai dele. No combate o controle é a linha do bardo na tela de combate do jogador e a linha do bardo em "Ordem" para o mestre; o passo "Básico" do editor mostra as duas configurações também. |
| Proteção (Estilo de Luta) | Uma criatura que o reator vê ataca alguém do lado do reator a até 1,5 m dele (não o próprio reator): a jogada de ataque tem desvantagem. Só enquanto o reator empunha um escudo, tem a reação livre e vê o atacante. Um combate sem mapa não a oferece. |
| Queda Suave | Até cinco criaturas em queda a 18 m não sofrem dano de queda. Não exige vê-las. |
| Queda Lenta (monge 4) | O monge em queda tira 5 vezes o nível dele do próprio dano de queda. |
| Ataque de oportunidade | Veja a RN-21. |
| Ação preparada | O mestre diz que o gatilho de uma ação preparada aconteceu: quem a preparou pode usar a reação para tomar a ação guardada (um ataque, um movimento até a velocidade, uma magia, outra ação) ou deixá-la passar. Só o jogador de quem preparou e o mestre leem o gatilho e a ação; os outros leem "Esperando a reação de <nome>" ou "Esperando o mestre". |
| Característica com reação | Uma característica da mesa cuja ação é uma reação e que tem um gatilho: um inimigo começa o turno a até certa distância de quem a tem, ou se move para dentro dessa distância. O jogador pode usar a característica sobre essa criatura ou deixar passar; deixar passar não gasta nada. |
| Teste de concentração | O dano a uma criatura concentrada pede Constituição contra CD 10 ou metade do dano, e o mestre também pode pedir o teste pelos pontos de vida que tirou à mão num combate; 0 PV encerra a concentração sem teste (RN-22). |
| Aparar (monstro) | Um ataque corpo a corpo com arma acerta uma criatura cuja ficha tem a reação: +2 a +5 de CA contra esse ataque, decidido pelo servidor sem janela (uma janela só para o mestre em "Perguntar"). |
| Resistência Lendária | A magia de um jogador com teste de resistência, ou um efeito de acerto que rola um teste, alcança uma criatura com a característica e um uso sobrando, quer o teste de resistência dela tenha passado, quer tenha falhado: o lançamento ou a resposta ao efeito espera só o mestre (RN-29), o lançamento só quando o jogador de quem conjura vê a criatura. A área de uma magia que pega essa criatura pede o teste dela só ao mestre. Para uma criatura, numa conjuração de jogador, que o jogador de quem conjura não vê, a conjuração não espera: a falha fica guardada e se aplica com a resposta do mestre, e o dano dela é a rolagem única da área. |

O Aparar de um monstro é um por rodada, e a rolagem é comparada com a nova classe de armadura.
Um acerto que não a alcança mais vira erro.
O servidor só apara quando isso muda o resultado; não faz nada quando a criatura não pode reagir, não vê o atacante ou já reagiu na rodada, nem para um ataque à distância ou de magia ou um acerto crítico.
Em "Perguntar" abre uma janela para o mestre a cada acerto corpo a corpo que não é crítico, também quando o bônus não muda nada.
O reator rola no app, digita um dado físico ou deixa a jogada para o mestre.
A ação em espera aguarda até a janela ser respondida, e é descartada se não puder mais acontecer; só o mestre lê isso.
O turno espera pelas janelas abertas.
Um jogador lê só as próprias janelas, e os números do gatilho (um total de ataque, uma classe de armadura, um dano) são do mestre.

- **Uma reação opcional que o jogador não responde passa depois de 30 segundos** (Escudo Arcano, Esquiva Sobrenatural, a conjuração da Repreensão Infernal, Contramágica, Palavras de Interrupção, Defletir Projéteis, uma manobra que reduz o dano, Proteção, Queda Suave, Queda Lenta, uma ação preparada que o mestre disparou, uma característica com reação cujo gatilho aconteceu e um ataque de oportunidade oferecido a um jogador). A tela do mestre a conta ("Passa sozinho em N s"), o aviso do jogador diz "Se você não responder, passa sozinho em N s.". Nunca um teste de resistência, uma disputa nem o teste do mestre.
  Os 30 segundos contam a partir de quando chegou a vez da janela, no relógio do servidor: recarregar, outra aba ou ler o combate de novo não os recomeça.
  Depois de 10 segundos a pergunta também é do mestre (MR-053), e a contagem segue.
  Uma janela perguntada de novo, depois de um desfazer, espera os seus 30 segundos outra vez.
  O servidor a passa enquanto pelo menos uma pessoa tem uma página da sessão aberta e conectada, o mestre ou um jogador (uma página escondida por 2 minutos se desconecta); a tela da mesa sozinha não passa nada.
  As telas podem mostrar 0 s por cerca de 2 segundos antes de ela passar.
  Sem ninguém conectado, a janela espera.
  Se o tempo dela acabou sem ninguém conectado, ela espera um tempo inteiro outra vez a partir de quando alguém volta, e as telas mostram 0 s até essa nova espera acabar.
- **Um jogador que está rolando ganha mais tempo.** Enquanto o jogador rola um dado físico, a janela espera até 2 minutos: "Você está rolando: a mesa espera 2 min", e o mestre lê "Rolando… passa sozinho em N s". O mestre pode passá-la antes.
  O mestre que responde pela janela de uma ação preparada do jogador também rola ali, no app ou digitando as faces, seja qual for o modo de dados da mesa; enquanto esse passo está aberto na tela do mestre e espera os dados, a janela não passa sozinha, e as outras telas podem mostrar 0 s.
  Depois de "Voltar", a janela espera pelo menos mais 30 segundos.
  Se a página do mestre fecha com o passo aberto, o passo deixa de segurar a janela em cerca de meio minuto, e ela passa como qualquer outra.
  A mesma espera vale para o jogador que escolhe os alvos ou os dardos de uma magia preparada.
  A mesma espera vale para o jogador que leva um movimento ou uma magia preparada ao mapa ("Mover agora", "Soltar no mapa").
  A mesma espera vale para o jogador no segundo passo de uma ação preparada, digitando ou rolando os dados dela.
  Os 2 minutos correm uma vez por janela, desde a primeira vez que o jogador está no mapa: voltar à janela e ir ao mapa de novo não os reinicia.
  Enquanto o jogador está no mapa, a tela do mestre diz isso ("No mapa"), e a janela só passa sozinha quando os 2 minutos acabam.
  O jogador que só escolhe os alvos ou os dardos não está no mapa, e a tela do mestre diz isso, não "No mapa".
- **Preparar** (SRD 5.1, "Ready").
  No próprio turno, uma criatura gasta a ação para guardar outra até um gatilho que o jogador dela escreve.
  A ação guardada é um ataque, um movimento, uma magia ou outra ação padrão.
  Uma magia guardada precisa levar 1 ação para ser conjurada.
  Ela é conjurada ao preparar, com o espaço de magia, e o poder dela fica guardado até o gatilho.
  Guardá-la exige concentração, que encerra qualquer outra concentração da criatura.
  Um truque com jogada de ataque é guardado do mesmo jeito.
  Liberada, a magia tem efeito como reação e não gasta espaço de novo; a Contramágica ainda pode barrá-la.
  Os alvos e a divisão dos dardos são escolhidos ao liberar a magia, não ao preparar.
  Numa mesa com dados físicos, uma ação preparada liberada pela janela usa as faces digitadas, como no turno do jogador: o d20 (o par, com vantagem ou desvantagem) de um ataque e a soma dos dados de uma magia que rola um conjunto (Sono, Leque Cromático); uma magia com vários raios (Raio Ardente) pede um d20, ou um par, para cada raio.
  O dado que um efeito soma ao ataque (Bênção, Perdição) é digitado junto do d20 de uma arma ou de um truque; numa magia de 1º nível ou maior o app o rola, também com dados físicos.
  Digitar é um segundo passo da janela, e nada é enviado antes do último botão dele; um acerto pede o dano na mesma folha, sem relógio.
  A criatura nomeada ao preparar é só uma sugestão para a liberação.
  Uma magia que pede uma habilidade, um tipo de dano, as criaturas de uma invocação ou a volta de uma criatura morta à vida não pode ser liberada, e o Preparar a recusa.
  Uma magia colocada no mapa (um ponto, uma direção, uma parede) ou que deixa uma zona nele é liberada no mapa enquanto a janela está aberta ("Soltar no mapa"), e não pelo "Usar" da janela.
  A magia se perde, com o espaço gasto, se a concentração acabar antes, se a criatura a deixar passar ou quando a ação preparada se perde.
  Esconder-se e Ajudar não podem ser guardados: têm chamadas próprias, que uma reação não executa.
  Correr e Desengajar também não: valem só para o turno da própria criatura.
  Um movimento não pode ser guardado num combate sem mapa.
  Um movimento preparado vai até a velocidade que a criatura tem, e não até o deslocamento que o turno dela ainda tinha (SRD 5.1, Ready: o movimento da reação é de até a velocidade da criatura).
  Um movimento preparado que não vai a lugar nenhum, parado antes do primeiro quadrado (uma criatura que o jogador não vê está no caminho), não é usado: a reação continua livre, a ação continua esperando e a janela dela continua aberta, e a página Mover continua aberta, com "Algo bloqueia o caminho: nada foi gasto. Escolha outro quadrado.", para escolher outro quadrado ou deixar passar.
  Um que para depois de pelo menos um quadrado ainda é o uso.
  A caminhada do mestre com a ficha não é a liberação: é livre como sempre e deixa a janela como estava, a não ser que o mestre escolha liberar o movimento pelo jogador.
  Uma ação preparada não dispara durante o turno de quem a preparou.
  Num turno compartilhado, esse turno dura até quem preparou encerrar a própria parte.
  O SRD é omisso aqui: as criaturas empatadas agem uma depois da outra, e ele não tem turnos compartilhados.
  A reação só é gasta quando a ação guardada é tomada; até lá as outras reações da criatura continuam oferecidas.
  Um ataque guardado ainda espera as reações que vêm antes de qualquer jogada de ataque (Palavras de Interrupção, Proteção, a conferência do mestre).
  Nesse meio-tempo a janela dele não aceita outra resposta e não passa sozinha.
  Um movimento guardado provoca ataques de oportunidade como qualquer movimento, mesmo depois de um Desengajar no turno da própria criatura.
  Esses ataques seguram o fim do turno em andamento até serem respondidos.
  Uma criatura sem reação, ou que não pode reagir, não é perguntada, e a ação preparada espera até se perder.
  Ela se perde no início do próximo turno da criatura, ou quando a criatura é derrotada ou sai da luta.
  A ação gasta não volta.
  Os jogadores que não são o de quem preparou leem só que ela preparou uma ação, nunca qual magia, o nível dela nem que é uma magia.
  A linha do Preparar deles não nomeia nenhuma concentração que acabou.
  Eles ainda veem o que qualquer concentração encerrada faz: o indicador de concentração da criatura fica em branco e os efeitos da magia de concentração anterior terminam.
  O teste de concentração de uma magia guardada é do jogador de quem preparou e do mestre: os outros jogadores não leem pergunta nem linha dele, e uma espera por ele diz só que a mesa espera o mestre, quando um teste de resistência entra na espera deles.
  A ação preparada de uma criatura escondida é só do mestre.
- **Uma característica com reação e gatilho** (a janela da característica).
  A mesa escreve o gatilho na característica: os momentos (um inimigo começa o turno a até certa distância, um inimigo se move para dentro dela) e a distância.
  O app abre a janela para o jogador de quem tem a característica quando uma criatura do outro lado começa o turno dentro da distância, ou sai de fora e entra nela, e quem a tem pode reagir.
  Uma criatura que já estava dentro da distância e se move dentro dela não dispara o gatilho de novo.
  O movimento conta da casa de onde a criatura saiu até a casa onde chegou: uma criatura que atravessa a distância e para fora dela não dispara nada.
  Sem mapa (RN-25) o app pergunta no começo de um turno, sobre quem está [junto](#rn-25-junto), e um movimento não pergunta nada.
  Ali não há distância: a janela abre para a característica que espera o começo de um turno, para todo gatilho de 1,5 m ou mais, e nenhuma distância é dita.
  Uma janela aberta continua quando os dois deixam de estar junto: quem tem a característica ainda responde.
  Sem ninguém junto, não há janela; um movimento para dentro da distância quem diz é a mesa.
  A linha da característica no painel do turno avisa: "Sem mapa, o app só pergunta por quem está junto de você; além disso, a mesa decide."
  A linha da característica que espera só um movimento, que ali nunca é perguntada, diz: "Sem mapa, o app não pergunta por este gatilho: a mesa decide."
  Quem tem a característica é perguntado uma vez sobre cada criatura em cada turno, seja qual for a resposta: uma criatura que sai da distância e volta no mesmo turno não pergunta de novo, e o começo do turno dela e o movimento são uma pergunta só.
  O turno seguinte da criatura pergunta de novo.
  A pergunta não aparece se a reação já foi gasta, se quem a tem não pode reagir, se não enxerga a criatura, se a característica não tem mais usos ou se não dá para mirá-la nessa criatura.
  "Usar" executa a característica como reação sobre essa criatura: gasta a reação, um uso e o recurso da característica, e a linha do uso diz isso.
  "Deixar passar" não gasta nada.
  O turno espera pela janela, e o movimento que a abriu pode ser desfeito até a janela ser respondida.
  Uma característica com gatilho não oferece escolha, porque a janela só pergunta se usa ou não.
  Uma criatura que o mestre escondeu nunca abre a janela para o jogador: ela é só do mestre, que a lê e responde pelo jogador, e nenhum jogador a lê, ouve falar dela ou a responde.
- **Regra da mesa "Reações dos inimigos"** (RN-24): "Só quando um inimigo pode reagir" (padrão) abre uma janela só quando um inimigo pode reagir; "Sempre" abre a conferência de um toque do mestre em todo ataque, conjuração e dano de um jogador contra um inimigo, de modo que a pausa não diz nada aos jogadores; uma janela de um bardo do mesmo lado do autor (com a chave ligada) nunca vale por ela: a conferência do mestre continua sendo acrescentada, a menos que tenha aberto uma janela de um reator do outro lado do autor.

Como é construído: [Arquitetura](../../architecture/play/reactions.md).

## RN-32: Conjurar fora do combate

Um personagem conjura uma magia fora de um combate sem turno e sem economia de ações.
Uma magia conjurada numa ação tem efeito na hora.
Uma que leva minutos ou horas é concluída pelo mestre quando o tempo de jogo passou ("Concluir conjuração").
Uma conjuração interrompida falha e não gasta espaço de magia.
Num combate as magias são conjuradas lá.

- **Ritual.** Uma magia ritual pode ser conjurada como ritual sem espaço de magia.
  Ela leva o tempo de conjuração mais 10 minutos e não é conjurada num nível acima (SRD 5.1, "Rituals").
  Uma classe com Conjuração Ritual faz isso: o bardo a partir das magias conhecidas, o clérigo e o druida das preparadas, o mago do grimório.
  Duas características do bruxo são as exceções.
  O Pacto da Corrente conjura Convocar Familiar como ritual sem conhecê-la.
  O familiar dele só ataca no lugar de um ataque que o bruxo cede (SRD 5.1, "Pacto da Corrente").
  O bruxo está na vez dele, pode agir e tem a ação livre ou ainda um ataque da ação Atacar; um truque ou outra ação não deixa nenhum.
  O ataque gasta a reação do familiar e aquele ataque do bruxo, também para o mestre.
  Esse familiar não tem ataque de oportunidade, outro ataque com a reação nem ataque preparado.
  A invocação Livro de Segredos Antigos guarda duas magias rituais de 1º nível de qualquer classe no Livro das Sombras do bruxo.
  Elas são conhecidas e não preparadas, não contam nas magias conhecidas e só se conjuram como ritual, nunca com espaço de magia.
  A invocação também deixa o bruxo conjurar como ritual uma magia que ele conheça, tenha a etiqueta de ritual e esteja na lista de bruxo do personagem, a lista expandida do patrono incluída.
  O livro "em mãos" é um lembrete no texto: o app não controla nenhum item.
  As chaves da mesa valem para toda escolha de magia, a do livro incluída: uma magia que o mestre desligou não é oferecida a um jogador, e uma ficha que já a tem a mantém.
  Lacuna conhecida: a ficha não diz qual classe conhece uma magia, então numa ficha com outra classe uma magia da lista de bruxo é conjurada como ritual por quem quer que a conheça.
- **Uma conjuração que leva tempo tem dois passos.** Começá-la não gasta nada, e quem conjura se concentra na conjuração desde o início. Quando o mestre a conclui, o espaço é gasto e a magia tem efeito. Se a concentração se quebra, a conjuração falha. Um combate que começa não a cancela: quem conjura gasta a ação a cada turno, e a conjuração só pode ser concluída fora do combate. O app não guarda relógio.
- **Duração** é tempo de jogo, nunca o relógio da parede. Uma magia duradoura termina quando o mestre a encerra, quando quem conjura deixa de se concentrar ou conjura outra magia de concentração, ou quando um descanso cobre a duração inteira (um descanso curto é 1 hora, um longo 8). Uma magia duradoura em que quem conjura se concentra também termina quando o tempo de jogo que passa fora de um combate esgota o tempo dela. Depois de dano fora de um combate, a correção de pontos de vida do mestre e o dano de armadilha que ele aplica devolvem a ele a CD de concentração (RN-22), e 0 pontos de vida encerra a concentração.
- **Uma magia em que se concentra num combate continua depois dele.** Ela aparece na lista das magias em andamento com o tempo que resta (6 segundos para cada rodada que o efeito ou a área ainda tinha; sem nenhum, o tempo da magia menos as rodadas desde a conjuração ou, para uma magia conjurada antes do combate, menos as rodadas do combate, ou, para quem entrou num combate já em andamento, menos as rodadas desde que entrou), pede os testes de concentração e termina como qualquer outra. Conjurar outra magia de concentração a encerra, com o que ela deixou, criaturas invocadas inclusive. Sem tempo restante, ela acaba com o combate. Uma área sai do mapa com o combate e um combate posterior não a traz de volta: a lista não mostra área. Uma magia preparada, a concentração de uma criatura e a de um monstro do bestiário não deixam nada. Uma cópia de um NPC não mantém concentração: o que ela mantinha acaba com o combate. Uma magia conjurada antes do combate volta para a lista. Um alvo só é nomeado quando o combate não o escondeu de nenhum jogador. A magia conjurada no combate é lida, quando ele termina, por quem podia ler o conjurador ali, e por ninguém que entre na mesa depois; o mestre e o jogador do próprio conjurador sempre a leem. A de um conjurador oculto é só do mestre, e um jogador que não via o conjurador num mapa com névoa de guerra não a lê. Um jogador só é avisado de que as magias mudaram quando lê a conjuração, joga com o conjurador ou podia ler um efeito que acaba com ela. As regras do palco e da cena privada acima continuam valendo.
- **O que o app aplica:** a cura com uma só rolagem para a conjuração inteira (dados do app ou a soma digitada, RN-18), mais as características do Domínio da Vida; os pontos de vida temporários de Vitalidade Falsa, que não se acumulam; Armadura Arcana; Ajuda, que aumenta o máximo e os pontos de vida atuais de cada personagem de jogador que alcança e tira o bônus quando termina; e invocações, como num combate. Todo outro efeito é registrado e o mestre o narra.
- **Consertar em criaturas.** Um personagem que conjura Consertar pode mirar uma das próprias criaturas vivas cuja entrada diz os dados que ela recupera, ou nenhuma (a conjuração de sempre).
  Uma criatura com todos os pontos de vida aparece com esse motivo e não pode ser escolhida.
  Quando o mestre conclui a conjuração, são rolados os dados da entrada como ela está então, sem modificador, no app ou digitados (RN-18), e a criatura recupera esses pontos de vida até o máximo.
  Nenhuma característica de classe soma nada e nenhum espaço de magia é gasto.
  Uma criatura cheia ou que já se foi não recebe nada, nenhum dado é pedido e a conjuração termina assim mesmo, lida por todos como um Consertar sem criatura; uma conjuração interrompida não dá nada.
  Só as criaturas de quem conjura: a de outro personagem o mestre cura à mão ("Corrigir PV").
  O mestre e o jogador de quem conjura leem a criatura, os dados e o quanto ela recuperou; os demais leem exatamente o que um Consertar sem criatura mostra.
  Uma conjuração fora de combate não tem desfazer.
- **NPCs** não têm pontos de vida nem espaços fora de um combate, então uma conjuração sobre um NPC não cura nada nele e um NPC que conjura não gasta espaço; Cura Completa ainda encerra o que cega ou ensurdece um NPC com ficha.
- **Alcance** é medido no mapa atual da sessão: toque é 1,5 m, à distância é o alcance da magia. Onde o mapa não dá a distância (sem mapa, sem grade ou token fora do mapa), o jogador marca cada alvo de uma magia à distância ou de toque, sem jogada de ataque, como "ao alcance" (o padrão) ou "além do alcance", e uma conjuração com um alvo marcado além é recusada. Uma magia de área não é contida pela marca (o alcance de uma área é medido até a origem): fora de um combate a ficha ainda oferece a marca para uma área e o servidor a ignora. Uma magia cujos outros alvos são medidos a partir do primeiro, como Relâmpago em Cadeia, só é contida pela marca do primeiro alvo. A marca só vale onde a distância é desconhecida. Uma magia que rola para acertar não tem marca: num combate sem mapa ela diz [a que distância está cada alvo](#rn-25-distancia). Além do alcance que o mapa dá, o mestre é [avisado](#o-aviso-do-mestre).
- **Cobertura.** Um jogador não pode mirar numa criatura atrás de cobertura total com uma magia que não é de área, como num combate (SRD 5.1, "Um caminho livre até o alvo"); a conjuração é recusada e a ficha de conjuração marca o alvo como fora de alcance. Só contam as paredes que o jogador conhece do mapa (RN-10). A conjuração do mestre atrás de cobertura total, medida pelas paredes do mapa, gera o [aviso do mestre](#o-aviso-do-mestre).
- **O que cada pessoa vê (RN-10, RN-20).** Um jogador nomeia um NPC no palco pelo lugar dele no palco. Uma conjuração de um NPC que não está no palco, e qualquer alvo que não é mostrado, nunca chega a um jogador. O que uma conjuração fez a um alvo (o efeito, a cura, pontos de vida, classe de armadura) vai só ao mestre e ao jogador do alvo; todos os outros leem a magia, quem a conjurou, sobre quem, e os dados. Consertar numa criatura é a exceção acima.
- **Recusas** dizem por quê: em combate, uma conjuração já em andamento, sem espaço, um alvo de armadura (Armadura Arcana), fora de alcance (quantos metros faltam, onde o mapa mediu), um alvo de jogador atrás de cobertura total ("O alvo está atrás de cobertura total.", as palavras do combate), uma classe que não conjura rituais.

Veja [MR-048](historias.md#mr-048-conjurar-magias-fora-do-combate) e a [Arquitetura](../../architecture/play/casting.md#casting-outside-combat).

## RN-33: Escolhas de classe e raça

Toda escolha que uma classe, subclasse ou raça pede é uma escolha do motor de regras, com suas opções, quantas escolhas leva e o que cada opção pede (um nível, uma magia, uma característica).
A tela desenha o que o servidor lista; nada na tela sabe o que é um Estilo de Luta.
As escolhas cobrem as seções do SRD 5.1 Fighting Style, Draconic Ancestry e Breath Weapon, Dragon Ancestor, Elemental Affinity, Metamagic, Pact Boon, Eldritch Invocations (o Livro de Segredos Antigos pede seus dois rituais), Mystic Arcanum, Favored Enemy, Natural Explorer, Hunter, Circle of the Land, Ability Score Increase (Meio-elfo), o truque do Alto Elfo, a Lista de Magias Expandida do Corruptor, Magical Secrets, o Colégio do Conhecimento, Spell Mastery e Signature Spells.

- **Avisos.** A ficha também avisa, no campo que o jogador preenche e na lista de escolhas abertas do mestre, quando uma escolha de Especialização ainda está aberta. São avisos; eles não impedem a ficha.
- **Idiomas e ferramentas.** Os idiomas que uma raça, um traço ou um antecedente deixa o jogador escolher (o idioma extra do Meio-elfo, os dois do Acólito) e as ferramentas que um traço, antecedente ou característica deixa escolher (as ferramentas de artesão do Anão, "um tipo de ferramenta de artesão" de um antecedente da mesa) são escolhas do passo "Escolhas", entre os idiomas e as ferramentas do catálogo: uma de cada, sem repetir, nenhuma que o personagem já tenha (ela fica na lista, pontilhada, "Você já fala este idioma." ou "Você já tem esta proficiência."). Nenhum dos dois pode ser escolhido duas vezes na mesma rodada: o que uma escolha pegou (o idioma da raça, o do antecedente) não é oferecido à outra no instante em que é marcado, pelo estado da própria tela e antes de o servidor responder, com "Você já escolheu esta opção."; uma opção marcada nunca fica desabilitada, então sempre dá para desmarcar; um repetido que exista mesmo assim aparece no grupo ("Abissal já foi escolhido em Idioma (raça).") e não conta nem no grupo nem em "Escolhas feitas", que o servidor também deixa de fora. As escolhas aparecem nos idiomas e nas proficiências da ficha. Os campos livres "Idiomas" e "Proficiências em ferramentas" ficam para o que o mestre acrescenta; o que está escrito ali também aparece na ficha e ainda responde às escolhas devidas, então uma ficha de antes das escolhas continua completa. Enquanto uma dessas escolhas está aberta, o passo fica marcado e a ficha diz "Falta escolher N idiomas: faça a escolha no passo “Escolhas”"; é um aviso: não impede salvar, subir de nível nem a sessão.
- **O idioma do inimigo favorito.** O idioma que o patrulheiro escolhe com cada inimigo favorito (SRD 5.1, "Inimigo Favorito") está na ficha; é um idioma a mais e não conta para as escolhas da raça e do antecedente nem as responde. Essas escolhas não o oferecem, e uma escolha nova dele ali é recusada como a de qualquer idioma que o personagem já fala, ao salvar e ao subir de nível; uma escolha que a ficha já tinha fica, e ficam as duas quando são feitas ao mesmo tempo.
- **Os instrumentos do bardo, e o que uma escolha de ferramenta oferece.** Um personagem que começou como bardo escolhe três instrumentos musicais (SRD 5.1, "Bard", "Tools"); um bardo pego como segunda classe escolhe só o da multiclasse.
  A escolha avisa enquanto está aberta e não impede nada, como toda escolha de ferramenta. A subida de nível nunca pede os três do bardo inicial: uma ficha travada os completa em "Completar escolhas pendentes". O único instrumento de uma classe pega depois é pedido na subida de nível.
  Uma escolha de ferramenta sem lista, e um grupo de ferramentas de um antecedente, oferecem as ferramentas, os veículos e os kits do SRD, nunca uma arma.
  Uma ferramenta escolhida de novo a cada descanso, sem lista, oferece só ferramentas: nenhum veículo nem kit.
- **O truque do alto elfo.** O truque de mago que o alto elfo escolhe é conjurado à vontade com Inteligência, seja qual for a habilidade da classe (SRD 5.1, "Elf", "High Elf").
  Ele está na lista da ficha sem contar nos truques da classe, e o turno e a conjuração fora de combate o oferecem pelo traço: uma vez, ou também como truque da classe quando a ficha o tem entre os da classe.
- **O "isso ou aquilo" de um antecedente.** Um antecedente da mesa pode oferecer até 4 grupos, cada um uma escolha de algumas entre poucas perícias, ferramentas ou peças de equipamento (SRD 5.1, "Backgrounds": um antecedente dá duas perícias, ferramentas, idiomas e equipamento; um grupo deixa parte disso para o jogador). Um grupo pede pelo menos uma escolha e sempre menos que suas opções, que são no mínimo 2 e no máximo 12, nenhuma repetida. Um grupo de perícias oferece perícias do SRD que o antecedente ainda não dá, e o antecedente continua dando 2 perícias no total: as que ele nomeia e as escolhas dos seus grupos de perícias juntas. Um grupo de ferramentas oferece ferramentas, veículos e kits do SRD, entre elas o conjunto de dados e o baralho de cartas do SRD, e conjuntos de jogo nomeados que o mestre digita (de 1 a 40 caracteres, nenhum repetido no grupo); um conjunto nomeado aparece na ficha como "Conjunto de jogo: Trilha". Um grupo de equipamento oferece peças de 1 a 80 caracteres cada, e as escolhas entram no equipamento do antecedente da ficha. As escolhas são feitas em "Escolhas" e avisam enquanto abertas, como as de ferramentas. Uma escolha pertence ao seu grupo pelo que o grupo é (o tipo, as escolhas e as opções, em qualquer ordem): se o mestre reordena os grupos, as escolhas ficam; se edita um grupo, as escolhas antigas dele não contam, a ficha ainda é salva, e numa ficha travada o grupo vira uma escolha pendente ("Completar escolhas pendentes").
- **Um traço com opções.** Um traço de raça ou sub-raça que o mestre cadastra pode oferecer uma escolha única de uma opção. Ela é pedida no passo "Escolhas" como as outras, guardada na ficha e recusada quando não é uma das opções. Um traço que a sub-raça substitui não pede nada.
- **Ferramentas por tipo e as opções de outra característica.** Uma escolha de ferramentas da mesa pode oferecer todas as proficiências dos tipos que o mestre marca (arma, ferramenta, outra) em vez de uma lista; o grupo é o das proficiências do catálogo desses tipos, lido quando a ficha é lida, e nunca tem uma entrada que a mesa desligou, ocultou ou arquivou. Uma escolha de ferramentas que lista as próprias opções também pode citar proficiências dos tipos arma e outra. O SRD não nomeia nenhum conjunto de jogo, então um conjunto é escolhido pela proficiência, como qualquer outra. Uma escolha de características da mesa pode, em vez disso, oferecer as opções de outra característica que tenha opções (a do SRD ou a de outra entrada da mesa): as escolhas que oferecem as mesmas opções dividem um só grupo. O grupo de um jogador nunca tem uma opção de uma entrada que o mestre desligou, ocultou ou arquivou, a menos que a ficha tenha essa entrada; a escolha de um jogador por uma opção fora do grupo é recusada como uma chave que não existe. O mestre pode escolher uma opção que está só desligada, não uma arquivada. Uma escolha que a ficha já tem é mantida. Uma escolha está completa com tantas opções quantas um jogador pode escolher hoje, contando as que a ficha já tem, então nunca pede mais do que o grupo lista. Uma característica que oferece as opções de outra, uma sem opções e uma escolha que também cita lista, conjunto ou filtro são recusadas quando o mestre salva. Uma característica que oferece as opções de outra não pode também permitir trocas (os níveis de troca do item sobre trocas, acima): o salvamento do mestre é recusado, e o mestre tira as trocas ou dá à característica opções próprias.
- **Uma escolha sob uma entrada que o mestre fechou.** A escolha nova de um jogador guardada sob a chave de uma entrada que o mestre desligou, ocultou ou arquivou, e que a ficha nem tem nem ganha, é recusada como uma chave que não existe. Uma escolha que a ficha já tem continua.
- **De onde vêm perícias, especializações e ferramentas.** As fontes das escolhas são as das entradas que a ficha tem ou ganha depois da mudança, para qualquer leitor e em todo caminho: criação, salvamento, as duas prévias, completar escolhas e subida de nível.
  Cada escolha de perícia, especialização ou ferramenta escolhe da sua própria lista, e as escolhas da ficha são combinadas com as listas de onde podem vir.
  Uma escolha que só cabe quando outra passa para uma lista diferente é aceita.
  Uma lista que cita uma perícia que o personagem já tem pelo antecedente pede a quantidade inteira quando as outras perícias dela bastam.
  Quando são poucas, ela aceita qualquer outra perícia para cada uma que lhe falta (SRD 5.1).
  O que o mestre fechou muda o que um jogador pode escolher, nunca o que uma entrada que a ficha tem ou ganha dá.
  Uma característica de classe da mesa que o mestre arquivou dá a sua lista a um personagem da classe, e a lista é mostrada.
  Uma desligada não é fonte.
  Uma escolha nova que nenhuma lista acomoda é recusada para um jogador, qualquer que seja a ordem das escolhas na ficha, e a frase nomeia só essa escolha.
  Nas perícias, o que a prévia e a subida de nível oferecem é o que o salvamento aceita: o mesmo conjunto; num nível que acrescenta uma classe por multiclasse é a lista da linha da classe, sem as perícias que a ficha já tem, e as escolhas dos níveis anteriores ficam onde estão.
  Nas especializações, estar na lista oferecida é necessário e a proficiência decide.
  Uma especialização guardada numa perícia sem a proficiência não soma nada até a proficiência voltar: a perícia fica no nível que tem, e a ficha mantém o aviso.
  Uma perícia que a ficha guardada tinha pelo antecedente é uma escolha nova quando o antecedente muda.
  O mestre nunca é recusado por uma escolha que nenhuma lista acomoda: a ficha é salva, e só o mestre lê o aviso sobre isso.
  Uma ficha guardada cujas escolhas não cabem salva, sobe de nível e joga, e as escolhas dela contam e dão o que dão.
  O mestre é recusado numa escolha de ferramenta que não é ferramenta quando a ficha tem o dono dela ou a mesa fechou o dono; uma escolha sob um dono que a ficha não tem e que a mesa mantém aberto é salva.
  Uma escolha de ferramenta sob um dono arquivado que a ficha não tem nem ganha é respondida, para um jogador e para o mestre, como um dono que não existe.
  Sob um dono desligado ela é salva para o mestre.
  A prévia das escolhas responde as listas do rascunho como ele está: depois de trocar a classe, as escolhas que as listas da nova classe não acomodam mais ficam marcadas, podem ser desmarcadas, e só o salvar as recusa, no próprio campo.
  A prévia de um rascunho ou de uma ficha trancada recusa uma chave que não é ferramenta, uma escolha de uma entrada que o mestre fechou ou que a visão do jogador deixa de fora, e uma escolha sob um dono que um jogador não pode ler; ela não recusa uma escolha que nenhuma lista acomoda.
  A frase de uma escolha recusada fica no campo dela até mudar uma escolha, a classe, a raça, a sub-raça ou o antecedente.
  A subida de nível pede tantas perícias novas quanto a ficha depois do nível pode escolher, contando as que já tem, e recusa uma perícia nova de um jogador para a qual nenhuma lista da ficha depois do nível tem vaga.
  As fontes de perícia dela listam as fontes que o nível acrescenta à ficha depois do nível.
- **Criação.** A ficha de um jogador com uma escolha em aberto é recusada ("Criar personagem" explica o que falta), e o editor tem uma etapa "Escolhas". Os NPCs do mestre e as fichas da mesa não são obrigados a isso.
- **Opções que ainda não podem ser tomadas** (uma invocação que pede nível 5, ou uma magia que a ficha não tem) são listadas, pontilhadas, com o motivo. Duas opções que dão a mesma coisa (a mesma resistência duas vezes) são recusadas.
- **Uma ficha travada** cuja classe ganhou uma escolha continua jogável. O dono e o mestre leem "N escolhas pendentes", e o jogador completa só as escolhas que faltam, sem mudar mais nada na ficha (RN-01). O mestre também lê "N escolhas em aberto" na página da campanha; um jogador nunca vê as de outro.
- **Um Incremento no Valor de Habilidade que falta** também é uma escolha, uma para cada nível de classe que o dá e que nenhum talento tomou, contada em pontos (2 cada): os bônus manuais positivos o pagam. Uma habilidade com bônus manual negativo não recebe o incremento ("Tem bônus manual negativo. Tire-o antes de aumentar."), na criação, ao completar escolhas e na subida de nível; um talento pode aumentá-la. Uma penalidade vai no valor da habilidade, não no bônus manual: uma penalidade escrita depois sobre um incremento faz a ficha ler o incremento como devido.
  A ficha nova de um jogador não é salva com um em aberto, como qualquer outra escolha; a criação pelo mestre a mostra e nunca é recusada por ela, um NPC nunca é cobrado, e uma ficha que já o tem em aberto continua salvando e sobe de nível. A lista de escolhas abertas do mestre conta os pontos dele, e só o mestre e o jogador do personagem o leem.
  Quando uma raça da mesa deixa o jogador distribuir bônus, eles são escolhidos antes, ou na mesma vez que o incremento ("Escolha antes os bônus da raça.").
  Um talento pego no lugar dele é lido como tendo escrito nos bônus manuais pelo menos o que precisa ter escrito: o aumento dele, menos as habilidades da sua lista no limite ou com bônus negativo, só da própria lista. Uma penalidade que o talento levou de volta a 0 não se distingue na ficha; o bônus manual é a saída.
- **A subida de nível** também pede as escolhas deixadas para trás ("Escolhas que ficaram para trás", nunca uma escolha que só avisa, como uma ferramenta ou um idioma, nem um Incremento no Valor de Habilidade de um nível anterior, que fica em "Completar escolhas pendentes") e as novas do nível, e recusa uma invocação cujo pré-requisito não foi cumprido.
- **Quando uma escolha abre outra.** Uma Dádiva do Pacto ou uma invocação pode abrir uma escolha própria: os três truques do Pacto do Tomo e os dois rituais do Livro de Segredos Antigos.
  O nível que a toma pode deixar a escolha aberta.
  O nível seguinte a pede primeiro, em "Escolhas que ficaram para trás", e recusa o nível sem ela.
  Uma ficha nova não é criada com ela aberta.
  Abrir mão da escolha, por troca de invocação ou pela troca da Dádiva do Pacto da mesa, leva junto as escolhas dela.
- **Um escudo e uma arma de duas mãos.** Um escudo soma +2 à classe de armadura só enquanto há uma mão livre para ele. A ficha lista as armas carregadas e não tem mãos, então uma arma de duas mãos equipada tira o bônus do escudo, na ficha e no combate, e uma carregada não tira; a ficha diz por quê junto da classe de armadura ("O escudo não conta na CA: há uma arma de duas mãos equipada. Guarde o escudo ou a arma de duas mãos.") e o jogador recupera o bônus guardando uma das duas. Uma arma versátil não tira a mão do escudo: a empunhadura dela segue o equipamento e o estilo de luta Duelismo. Uma arma ou um escudo marcado como equipado conta como na mão; um carregado não conta. A arma versátil é empunhada com as duas mãos só enquanto nenhum escudo e nenhuma outra arma estão equipados e o personagem não tem o estilo Duelismo, e com uma mão nos outros casos, então quem quer uma mão equipa o escudo (ou outra arma). Um personagem com o estilo Duelismo empunha a arma versátil sozinha com uma mão: o dano é o de uma mão com o +2 do estilo, e a segunda linha dá o dano de duas mãos sem ele. O ataque rola o dano dessa empunhadura, o Combate com Armas Grandes rola de novo os 1 e 2 dela só enquanto ela está nas duas mãos, e a linha do ataque no combate e a lista de ataques da ficha dizem isso ("Com duas mãos, sem o escudo: 1d8 + 3" com escudo equipado; "Com duas mãos, sem o Duelismo: 1d10 + 3" para a arma sozinha de um personagem com Duelismo; "Com duas mãos; com uma: 1d6 + 3" com as duas mãos livres, e os números de cima são os de duas mãos). A nota do Duelismo ("Inclui +2 de … (sem outra arma na mão)") fica só embaixo do dano de uma mão, e uma mesma rolagem nunca tem o bônus do Duelismo e a rolagem de novo do Combate com Armas Grandes. O estilo de luta Proteção (RN-31) precisa que o escudo conte.
- **O que uma escolha dá** (sopro, resistência, magias do Corruptor, os +1) aparece na ficha.

Como é construído: [Arquitetura](../../architecture/rules-level-up.md) e [personagens](../../architecture/characters.md).

## RN-34: Testes de disputa e ações especiais

São as ações de um combate decididas por uma disputa ou por um estado que só algumas criaturas conhecem (SRD 5.1, "Contests", "Grappling", "Shoving a Creature", "Moving a Grappled Creature", "Hide", "Help", "Group Checks", "Surprise", "Unseen Attackers and Targets").
O jogador do defensor, ou o mestre, responde a uma disputa; todos os outros leem "Esperando o mestre" ou o nome de quem se espera.
Um jogador nunca lê o total, a perícia nem o modificador de um NPC, a CD de fuga, quem poderia ver quem se escondeu, nem o total de outro jogador.

- **Agarrar e empurrar** são ataques corpo a corpo especiais da ação Atacar: cada um substitui um ataque, então o Ataque Extra dá mais de um. O alvo tem no máximo um tamanho acima e está dentro do alcance natural da criatura (além de qualquer dos dois, o jogador é recusado e o mestre é [avisado](#o-aviso-do-mestre)): 1,5 m para um personagem e, para uma criatura ou um druida em forma de fera, o maior alcance dos ataques corpo a corpo dela, fora as armas de alcance (glaive, alabarda, lança de montaria, lança longa ou chicote). Uma criatura com bloco de estatísticas conhecido alcança o que o bloco diz, não importa o que a ficha dela guarde nem como os ataques foram renomeados; uma feita à mão alcança o que a ficha dela diz. Agarrar exige uma mão livre (um lembrete; o app não controla as mãos, exceto que um personagem em forma de fera não tem nenhuma: o turno dele não lista Agarrar, só Empurrar, e um pedido de Agarrar é recusado para o jogador e para o mestre, a menos que a fera tenha um ataque próprio que agarra; empurrar não exige mão). Quem ataca rola Força (Atletismo) contra a Força (Atletismo) ou a Destreza (Acrobacia) do alvo, à escolha do alvo. O total maior vence; um empate não muda nada. Uma agarrada vencida deixa o alvo Agarrado (velocidade 0). Um empurrão vencido deixa o vencedor derrubar o alvo ou empurrá-lo 1,5 m para longe (sem quadrado livre, sem empurrão). Agarrar ou empurrar conta como a ação Atacar para o que vem depois: um monge pode gastar ki em Rajada de Golpes logo em seguida, mas o golpe bônus das Artes Marciais não segue uma agarrada sozinha. Contra uma criatura hostil conta como ataque: mantém uma fúria e entrega a posição de quem se esconde.
- **Escapar** é a ação da criatura agarrada: Força (Atletismo) ou Destreza (Acrobacia) contra a Força (Atletismo) de quem agarra, ou contra uma CD fixa quando a agarrada vem do ataque de um monstro (a da ficha, num efeito que o mestre aplica, ou a que o mestre define; um jogador nunca a lê). Uma agarrada termina quando quem agarra fica incapacitado ou fora da luta, quando a criatura agarrada sai do alcance dele, ou quando o mestre a solta. Uma agarrada que o mestre confirmou de além do alcance, ou a dada pelo acerto de um ataque confirmado de além do alcance, vale à distância em que foi feita ou mais perto, e termina quando os dois se afastam mais que isso; qualquer outra agarrada, a que o mestre faz por uma CD de fuga inclusive, tem só o alcance da criatura. A agarrada de outra criatura passa a valer no lugar da primeira, a menos que essa criatura não possa mais segurar o alvo quando o mestre aplica o efeito.
- **Arrastar.** Quem agarra e anda ou salta em distância arrasta a criatura, à metade da velocidade, a menos que a criatura agarrada seja dois ou mais tamanhos menor.
  A criatura arrastada termina no quadrado atrás de quem agarra, seja qual for a distância em que era segurada. Uma caminhada é recusada se esse quadrado está ocupado.
  Quando um dos dois é Grande ou maior, ela termina ao lado do novo espaço de quem agarra, onde o espaço inteiro dela cabe, ou espremida quando não há lugar inteiro livre: depois de andar, do lado de onde quem agarra veio, no lugar mais próximo assim, e depois de um salto, em qualquer lado da chegada; sem nenhum dos dois, o movimento é recusado.
  Depois de um salto em distância, se esse quadrado é água, está ocupado ou não a admite, ela termina em outro quadrado livre que toca o da aterrissagem e que um passo a partir dele alcança: seco antes de água, depois o mais perto de onde o salto começou, depois em ordem de leitura. Sem nenhum, o salto é recusado.
  O limite do salto não muda. Um salto em altura não move ninguém. O salto em distância do mestre também arrasta, de graça. Sem mapa não há arrasto a cobrar.
  Ela não ganha ataque de oportunidade contra quem a agarra.
- **Esconder-se** é um teste de Destreza (Furtividade) como ação. O mestre diz se há onde se esconder. O total de Furtividade é comparado com a Percepção passiva de cada criatura (10 mais o bônus, +5 com vantagem, -5 com desvantagem); um empate mantém quem se esconde notado. O mestre pode dizer que uma criatura vê claramente quem se esconde. Um atacante escondido tem vantagem contra uma criatura que não o notou ("Atacante não visto"), e o ataque entrega a posição dele, acertando ou errando, para toda criatura. Uma magia com componente verbal também encerra o esconder; uma só com componentes somáticos ou materiais, não. Uma armadura que dá desvantagem em Furtividade a dá na jogada de Esconder-se e nos testes de grupo de Furtividade. Um jogador lê só "Escondida", nunca de quem nem quem notou. De um NPC que os jogadores veem, o registro lhes diz que ele tentou se esconder, sem total e com as mesmas palavras, quer o mestre tenha aplicado, quer recusado: eles não leem a decisão, o motivo nem quem notou. De um que não veem, não leem nada. O Esconder-se de um personagem não tem linha para nenhum jogador.
- **Uma criatura que o mestre escondeu** (não pela ação Esconder-se) também tem vantagem nos ataques contra um personagem ou uma criatura de jogador, com um só motivo, "… não vê …, que você escondeu", que só o mestre lê; nenhum sentido ou contorno a tira, o Esquivar não vale contra ela, e a criatura escondida que atira ao lado de um desses inimigos não tem desvantagem por ele. Onde a névoa, um esconder-se ou a invisibilidade já dão a vantagem, esse continua o único motivo. O mestre rola como se a criatura fosse vista com um toque, sem motivo a digitar.
- **O mestre revela quem se esconde** com "Revelar", encerrando o esconder para toda criatura. A linha do registro ("Brisa não está mais escondida") é do mestre e do jogador de quem se escondia. O mestre pode desfazer.
- **Derrubado.** Levantar-se custa metade da velocidade, sem o Correr, da superfície em que a criatura está (SRD 5.1, "Being Prone"): "Levantar-se" a gasta do movimento do turno e tira a condição, num mapa ou no teatro por igual. É recusado quando a velocidade é 0, enquanto um efeito dá a condição Derrubado, ou quando o movimento que resta nessa superfície é menor que o custo. Uma criatura derrubada que se move rasteja: cada metro custa 1 metro a mais, com ou sem mapa. A velocidade de voo não rasteja. A criatura derrubada de um jogador não salta até se levantar. A linha do registro ("Brisa se levantou") é para todos que veem o combatente, e o mestre pode desfazer.
- **Ajudar** vale para um teste de habilidade (o aliado tem vantagem no próximo teste daquela tarefa) ou um ataque (a próxima jogada de ataque do aliado contra uma criatura a até 1,5 m de quem ajuda tem vantagem; no mapa, o mestre que ajuda além disso é [avisado](#o-aviso-do-mestre)). Dura até ser usada ou até o início do próximo turno de quem ajuda. Vale para todo teste de habilidade do aliado naquela tarefa: testes de cena, testes de grupo, busca de armadilha e dicas de quebra-cabeça. A criatura de um jogador se esconde, ajuda e é ajudada como um personagem, mas um familiar não pode atacar (SRD 5.1, Find Familiar). Um Ajudar nomeia os combatentes que ajuda e que é ajudado, então um Ajudar para Pensantus nunca é um para o familiar dele. Um jogador não lê linha nenhuma de um Ajudar cujo aliado, ou a criatura visada, ele não vê.
- **As ações padrão de um NPC.** O mestre faz um NPC ou monstro usar Disparada, Desengajar, Esquivar, Esconder-se ou Ajudar. Cada uma gasta a ação dele; com a ação gasta o mestre é [avisado](#o-aviso-do-mestre) e pode seguir mesmo assim. Desfazer desfaz Disparada, Desengajar e Esquivar, mas não um Esconder-se nem um Ajudar: "Revelar" encerra o esconder e o mestre pode tirar o Ajudar, e nenhum dos dois devolve a ação.
- **Pedir uma jogada, e o teste de grupo.** Fora de um combate o mestre pede a personagens de jogador vivos um teste de perícia, um teste de habilidade ou um teste de resistência: todos ("Todos") ou só os que ele escolhe. Cada jogador pedido rola o seu, com a vantagem, a desvantagem, o dado de Inspiração de Bardo e os dados físicos de sempre (RN-18). Um **teste de grupo** (SRD 5.1, "Working Together"), o padrão quando ele pede a dois personagens ou mais, passa quando pelo menos metade dos pedidos passa; um personagem que não rolou quando o mestre fecha conta como falha. Sem ele, cada jogada é julgada sozinha, e um teste de grupo de um personagem é recusado. Um pedido fica aberto por vez. Só os personagens pedidos o leem; nenhum jogador lê a jogada de outro. Um jogador lê a própria jogada e, só quando o mestre mostra a CD, passou ou falhou e o veredito do grupo. Um teste de resistência de Força ou de Destreza que falha sem dado (o de uma cena também) conta como falho, qualquer que seja a CD: nenhum dado é rolado ou digitado, nada é gasto nele e a Inspiração não pode ser gasta. Antes da jogada o jogador lê que vai falhar, e enquanto o teste de grupo está aberto o mestre lê quais personagens que não responderam vão falhar. O motivo é o primeiro destes que o personagem tem: Paralisado, Atordoado, Inconsciente, Petrificado e, por fim, "A 0 pontos de vida"; um personagem em 0 PV não lê Inconsciente só por isso, e o jogador lê o primeiro que ele pode saber; quando só um efeito escondido pelo mestre dá o motivo, ele lê "Outra fonte". Um d20 já rolado que espera uma resposta (Inspiração de Bardo, Sortudo) vale: enquanto a pergunta espera, nenhuma outra rolagem desse teste é feita, e a resposta fecha a jogada com esse dado; enquanto ela espera, nem quem rola nem o mestre é avisado de que o teste falha sozinho.
- **Surpresa.** O mestre marca, um a um, quem está surpreso (o app sugere a partir da Furtividade de quem se esconde e da Percepção passiva das criaturas). Uma criatura surpresa não pode se mover, agir nem reagir até o primeiro turno dela terminar; o app também tira a ação bônus dela.
- **Frenesi** (Furioso, nível 3). Quando um Furioso entra em fúria, o jogador escolhe: "Entrar em frenesi?" com "Fúria com frenesi" e "Só fúria". Enquanto uma fúria com frenesi dura, em cada turno seguinte do bárbaro um ataque corpo a corpo com arma é uma ação bônus ("Frenesi"): não precisa de uma ação Atacar antes e mantém o modificador de habilidade no dano. O rótulo diz "Em frenesi". Quando a fúria termina por qualquer caminho, o bárbaro ganha um nível de exaustão (RN-22; a linha do registro "Frenesi: +1 nível de exaustão" é do dono e do mestre). Uma fúria sem frenesi nunca soma exaustão.

Como é construído: [Arquitetura](../../architecture/play/contests.md).

## RN-35: Traços de raça e a Queda Lenta do monge em combate

Esses traços do SRD 5.1 mudam os números de um combate (Meio-orc, Halfling, Monge, Ladino) ou dão uma magia para conjurar (Tiefling).

- **Resistência Implacável (meio-orc).** Quando o dano reduz o personagem a 0 pontos de vida e o dano que sobra é menor que o máximo de pontos de vida dele, ele cai para 1 ponto de vida em vez disso e gasta o uso; o uso volta com um descanso longo. O app o usa sozinho, em dano de um ataque, de uma magia ou de uma armadilha. O registro diz "Resistência Implacável: fica com 1 PV". Desfazer o dano devolve o uso.
- **Ataques Selvagens (meio-orc).** Um acerto crítico com um ataque corpo a corpo de arma rola mais uma vez um dos dados de dano da arma, sempre rolado, seja qual for a regra de crítico da mesa. Um golpe desarmado, uma arma de ataque à distância (um dardo, um arco) e uma magia não ganham nada; uma arma corpo a corpo mantém a classe quando arremessada, então uma azagaia ou machadinha arremessada a qualquer distância ganha o dado. Soma-se ao Crítico Brutal. A ficha de dano o nomeia "Ataques Selvagens" ("Crítico Brutal e Ataques Selvagens" quando os dois se aplicam).
- **Queda Lenta (monge 4).** Um monge de nível 4 ou mais que cai num fosso recebe a pergunta "Você está caindo: usar Queda Lenta?".
  O dano da queda espera a resposta.
  "Usar Queda Lenta" tira 5 vezes o nível de monge do dano da queda e gasta a reação.
  Uma queda pequena para em 0 e o resto dos pontos se perde.
  "Deixar passar" deixa o dano como está e mantém a reação.
  Só o jogador do monge e o mestre leem a pergunta; os outros leem "Esperando a reação de ...", ou "Esperando o mestre".
  O jogador do monge lê no registro os pontos tirados; só o mestre lê o dano antes e depois.
  Um monge sem reação, um monge abaixo do nível 4 e um NPC não recebem a pergunta.
  O botão da característica continua para uma queda que já chegou ao mestre.
  Ele é recusado, e a reação mantida, quando não há dano de queda esperando.
  Desfazer a resposta ou o botão devolve os pontos e a reação.
- **Legado Infernal (tiefling).**
  A ficha tem as três magias sem digitar nada, conjuradas com Carisma.
  Taumaturgia é conjurada à vontade desde o nível 1.
  Repreensão Infernal vem no nível 3 e é conjurada como magia de 2º nível; Escuridão vem no nível 5.
  Cada uma das duas tem um uso próprio, mostrado como sua própria linha de cargas, que volta num descanso longo e não num curto.
  Escuridão é conjurada pelo traço sem espaço de magia, dentro e fora de combate, e mantém a sua zona.
  A reação da Repreensão Infernal oferece o uso dela e nunca gasta o da Escuridão.
  Uma cópia digitada de Taumaturgia, Repreensão Infernal ou Escuridão é verificada como qualquer outra magia digitada na ficha: a própria concessão do traço não a isenta de nada, e as conjurações do traço vêm só das concessões dele.
  Uma ficha guardada que digitou uma delas mostra os problemas que a cópia levanta, se houver, e ainda abre e salva.
  A subida de nível de uma ficha guardada é recusada ("sheet_issue") quando, depois dela, uma cópia digitada levanta um problema que a ficha não tinha antes, com as mesmas palavras no mesmo lugar da ficha.
  Numa ficha que o dono já não pode editar (RN-01), a subida de nível do dono acrescenta o que o nível dá.
  Num nível com Incremento no Valor de Habilidade, com a regra de troca da mesa ("Trocar uma escolha no aumento de atributo"), ela também pode trocar um truque por outro, e essa troca pode tirar uma cópia digitada de truque.
  Numa ficha que o dono já não pode editar, qualquer outra remoção de uma cópia digitada é do mestre.
- **Fuga Ágil (o goblin da mesa).** Uma ação bônus para Desengajar ou Esconder-se. A ficha oferece "Desengajar" (encerra os ataques de oportunidade pelo turno) e "Esconder" (o teste de Esconder-se, RN-34).
- **Técnica da Mão Aberta (monge 3).** Quando o monge acerta com um ataque que a Rajada de Golpes concede, o jogador pode impor um efeito, uma vez por acerto, opcional: um teste de resistência de Destreza ou ser derrubado; um teste de resistência de Força ou ser empurrado até 4,5 m; ou nenhuma reação até o fim do próximo turno do monge (sem teste). O teste de resistência é contra a CD de ki (8 + bônus de proficiência + modificador de Sabedoria), rolado pelo app. O empurrão move o token do alvo: veja Movimento forçado abaixo.
- **Movimento forçado.** Uma criatura que falha no teste de Onda Trovejante (empurrada 3 m para longe de quem conjura) ou do empurrão da Mão Aberta (até 4,5 m para longe do monge, sempre toda a distância que o mapa permite) é movida pelo app, em linha reta para longe da origem, em quadrados inteiros (1,5 m cada; um quadrado na diagonal conta como numa caminhada). Ela para no último quadrado em que há lugar para ela (uma criatura de mais de um quadrado pode terminar espremida) antes de uma parede, uma coluna, uma porta fechada ou trancada, a borda do mapa ou outra criatura, e uma criatura que não pode se mover fica onde está. O movimento não gasta deslocamento, não provoca ataque de oportunidade, não causa dano por si só e limpa a marca de cobertura do mestre; a névoa e a cobertura seguem o novo quadrado. O mapa não tem alturas, então um empurrão nunca faz uma criatura cair. A linha diz até onde ela foi ("empurrão de 3 m · 2 quadrados"), que algo a parou antes da distância toda, ou que ela ficou onde estava porque uma parede ou uma criatura estava no caminho. Uma criatura que passa no teste não se move e a linha não fala de empurrão. Sem mapa (teatro da mente) ninguém se move e a linha diz que o mestre posiciona a criatura. O desfazer do mestre na conjuração de Onda Trovejante devolve as criaturas; a resposta da Mão Aberta não pode ser desfeita, como nenhum efeito de golpe de monge ou de criatura.
- **Empurrar ou puxar ao acertar.** Uma característica da mesa pode dizer que um acerto oferece mover o alvo em linha reta, para longe ou para perto de quem ataca (de 1,5 a 18 m), uma vez por turno ou em todo acerto, com ou sem teste de resistência, num só ataque, numa magia com jogada de ataque e sem teste de resistência ou em todo acerto com arma ou golpe desarmado. Um ataque próprio de uma criatura da mesa que um personagem tem também pode oferecer esse movimento (só empurrar ou puxar, sem deixar efeito): quem decide é o jogador dono da criatura, ou o mestre por ele, o movimento é medido a partir da criatura e a CD do teste usa a proficiência e os atributos dela; um NPC feito dessa criatura não oferece. A Explosão Repulsiva do Bruxo é uma: cada raio de Rajada Mística que acerta pode empurrar até 3 m. Quando o dano do acerto entra, o combate oferece o movimento ao jogador de quem atacou e ao mestre até o fim do turno; o "uma vez por turno" é gasto quando se aplica, não quando se dispensa. O servidor move a criatura em linha reta, parando antes de uma parede ou de uma criatura; sem mapa, o mestre posiciona. No app, um cartão oferece o efeito depois do acerto, na página do jogador que atacou e no "Turno" do mestre: a distância, as duas respostas e, depois, uma linha que diz o que aconteceu. O editor de conteúdo não cria esse efeito. Ele mantém o que uma entrada já tem: o de uma característica aparece só para leitura, o de um ataque de criatura não aparece. Uma característica pode, em vez disso, deixar no alvo um efeito que dura até o começo ou o fim do próximo turno de quem ataca, ou um número de rodadas. A oferta diz em palavras o que ele faz; aplicar rola o teste de resistência do alvo, quando há um. O efeito da mesma característica não se soma (um novo substitui o anterior), os de características diferentes sim. Uma proteção que impede uma das condições do efeito (Proteção contra o Bem e o Mal) não deixa nada no alvo, com ou sem teste, e a linha do registro diz "não teve efeito" a quem lê a condição (RN-39). Um alvo imune é lido como quem passou no teste; sem teste, o efeito não dá nada a ele. Só o mestre lê o motivo, em todos esses casos. O jogador do próprio alvo lê a verdade no seu personagem, e nenhuma opção do turno dele é bloqueada. O jogador de quem atacou, os outros jogadores e a tela da mesa leem o alvo como se o efeito o segurasse. As rolagens e as prévias, e o movimento que resta num turno conjunto (para o parceiro ou para quem o conduz), são sempre verdadeiros: o app nunca acrescenta um dado nem uma vantagem que não vale. O mestre pode desfazer uma resposta; um empurrão ou puxão por uma área que fere sem teste de resistência é desfeito junto com esse dano; um dano já rolado é desfeito antes.
- **Ataque Atordoante (monge 5).** Num acerto corpo a corpo com arma (um golpe desarmado conta, um ataque de oportunidade também), o jogador pode gastar 1 ki: o alvo faz um teste de resistência de Constituição contra a CD de ki ou fica atordoado até o fim do próximo turno do monge.
- Os efeitos da Mão Aberta e do Ataque Atordoante são ofertas abertas na rodada do acerto. Uma criatura sem reações nunca recebe a oferta de um ataque de oportunidade nem de uma janela de reação. O que o alvo rolou e a CD aparecem só no registro do mestre e do jogador do monge (RN-20).
- **Sortudo (halfling).** Um halfling que tira 1 no d20 de uma jogada de ataque, de um teste de habilidade ou de um teste de resistência pode rolar aquele dado de novo e deve usar a nova jogada (SRD 5.1).
  - **O app pergunta** "Tirou 1: rolar de novo?" depois do d20 e antes de dizer se a jogada tem sucesso. "Rolar de novo" rola no app ou usa um dado real (RN-18); "Ficar com o 1" o mantém. A nova jogada vale, mesmo outro 1, e nunca é perguntada de novo. O resultado e o registro dizem "Sortudo: 1 → 14".
  - **Com vantagem ou desvantagem** a pergunta vem quando qualquer um dos d20 mostra 1, só aquele dado é rolado de novo (o primeiro quando os dois mostram 1), e o dado que conta é escolhido de novo. Um halfling que também tem um dado de Inspiração de Bardo responde primeiro ao Sortudo. O Talento Confiável conta o novo d20.
  - **Privacidade.** Só o jogador de quem rola e o mestre veem a pergunta; outro jogador não lê nada dela, nem que uma jogada espera. Nada é resolvido enquanto ela espera, e o personagem não faz outra jogada que possa perguntar até que seja respondida.
  Num combate, a pergunta se encerra sozinha quando, nesse combate, o alvo é derrotado, o teste de resistência fica com o mestre ou quem rola não pode mais fazer a ação do turno; ela também se encerra sempre que nenhuma resposta poderia mais ser aceita (quem rola foi marcado como morto ou saiu de 0 PV, chegou o turno de quem rolava uma reação livre, ou uma ação preparada foi recusada de vez, e então a janela continua aberta para tentar de novo ou deixar passar). A Inspiração que a jogada gastou volta.
  - **Quem responde.** O jogador de quem rola responde à pergunta, e o mestre também, de toda jogada que espera, num combate ou fora dele (isso destrava um jogador que saiu da mesa). Os controles do mestre esperam 10 segundos depois que a pergunta é feita, para que um jogador presente tenha a primeira chance: o servidor recusa a resposta do mestre antes disso ("PLAYER_FIRST", com os segundos que faltam); a resposta do próprio jogador nunca espera, nem a do mestre para uma jogada que nenhum jogador rola (a de um NPC, ou a de um jogador que saiu). Depois dos 10 segundos os dois podem tentar ao mesmo tempo: vale a primeira resposta, e a outra recebe que a jogada já foi respondida, com o dado gasto uma vez só. Outro jogador não pode responder e recebe que a jogada não existe. A rolagem do mestre por um personagem de jogador (um teste de resistência, um ataque mágico, um teste em grupo rolado pelo jogador) pergunta como a do próprio jogador: o mestre é perguntado na própria ficha, o jogador lê a mesma pergunta e vale a primeira resposta depois dos 10 segundos. O mestre lê todas as perguntas pendentes da mesa numa lista; o jogador lê as suas.
  - **Onde pergunta:** o teste de habilidade de uma Contramágica acima do nível do espaço, o teste de Furtividade de um Esconder-se, a jogada de qualquer lado de uma disputa (agarrar, empurrar, escapar; um dado de Inspiração de Bardo move o total), uma iniciativa (o personagem de um jogador, antes de o combate começar ou entrando num combate em andamento; o dado soma ao total), um teste contra a morte (o 1 de um halfling, e um dado de Inspiração de Bardo que o personagem tenha, que move o total em relação ao 10 mas nunca um 1 ou um 20 natural), ataques com arma e truques de ataque (o mestre que rola pelo personagem também recebe a pergunta), um teste de cena, um teste de grupo, uma busca de armadilha (fora de um combate, ou a ação Procurar de um combate, que só gasta a ação depois que a pergunta é respondida), uma tentativa de dica de quebra-cabeça e, em combate, um ataque de magia contra um alvo, o teste de resistência de um efeito e um teste de concentração. Uma jogada que o mestre faz pelo personagem de um jogador pergunta também (a pergunta vai para o jogador e para o mestre, e a resposta do mestre espera os 10 s do jogador).
  - **Onde ninguém pode ser perguntado** (o teste de resistência de uma magia, o de uma armadilha, o teste de resistência de Destreza contra a Repreensão Infernal, rolados pelo app dentro da ação de outra pessoa), o app rola o 1 de novo sozinho, já que repetir um 1 nunca baixa o resultado. A linha diz "Sortudo: 1 → 14" a quem vê os dados daquele teste.
  - **Não coberto:** um NPC nunca o tem, mesmo com a ficha de um halfling.
- **Indomitável (guerreiro 9, 13 e 17).**
  Um guerreiro que falha num teste de resistência pode rolá-lo de novo e precisa ficar com o novo resultado, mesmo que seja pior.
  Gasta um uso, e os usos voltam com um descanso longo (1, 2 ou 3 usos por nível).
  - **O app pergunta** "Falhou na salvaguarda. Usar Indomitável para rolar de novo?" só quando o teste falhou e o personagem tem um uso.
    "Rolar de novo" rola no app ou usa um dado real (RN-18); "Manter" fica com a rolagem e não gasta nada.
    Um teste rolado com vantagem ou desvantagem leva os dois dados novos.
    A nova rolagem nunca é perguntada de novo.
    O resultado e o registro dizem "Indomitável: 4 → 15", para o jogador e para o mestre (RN-10).
  - **Ordem.** Primeiro o Sortudo, depois o dado de Inspiração de Bardo, depois o Indomitável, sobre o total que resulta.
  - **O dado.** Um dado de Inspiração de Bardo somado à rolagem fica com essa rolagem.
    Quando o jogador rola de novo, o dado continua gasto e não é somado à nova rolagem.
    Quando o jogador mantém a rolagem, o dado continua no total.
  - **Onde pergunta:** o teste de resistência de um efeito duradouro, o de concentração e o de morte (um 1 natural ou um total abaixo de 10 falha; um 20 natural nunca falha).
    O jogador rola, ou o mestre rola pelo personagem do jogador.
  - **CD escondida.** Quando a mesa esconde a CD do teste, a pergunta vem em todo teste em que o guerreiro tem um uso e não diz nada do resultado.
    Ela também vem em todo teste quando dados de um efeito (Bênção, Praga, uma manobra) são somados depois da rolagem.
  - **Quem responde** é o mesmo do Sortudo: o jogador da rolagem, e o mestre depois de 10 segundos.
  - **Desfazer.** Desfazer um teste de morte devolve o uso.
    Desfazer a resposta de um teste de concentração também devolve o uso.
    O teste de um efeito não tem desfazer próprio, então o uso dele continua gasto.
    A resposta ao teste de uma área volta com a ação que o pediu, e o uso volta.
  - **Fora do alcance:** um teste de resistência rolado dentro da ação de outra pessoa (de uma magia, de uma armadilha, de um efeito de acerto, da Repreensão Infernal) nunca é retido, então não pergunta.
    Um NPC e as criaturas do mestre nunca perguntam.
- **Golpe de Sorte (ladino 20).**
  Um ladino cujo ataque erra pode acertar, ou cujo teste de habilidade falha pode contar o d20 como 20 (SRD 5.1).
  Gasta um uso, e o uso volta com um descanso curto ou longo.
  - **O app pergunta** só quando a rolagem errou ou falhou e o personagem tem um uso.
    A jogada de ataque pergunta "Errou o ataque. Usar Golpe de Sorte para acertar?", e um teste pergunta "Falhou no teste. Usar Golpe de Sorte para contar o d20 como 20?".
    "Usar" gasta o uso; "Manter" fica com a rolagem e não gasta nada.
    Nenhum dado é rolado na resposta, então não há escolha de dado real (RN-18).
    A pergunta nunca é feita duas vezes sobre a mesma rolagem.
  - **A jogada de ataque.** Um ataque que erra, um 1 natural inclusive, vira um acerto.
    É um acerto comum, não um acerto crítico: o d20 não muda, e o dano é rolado como em qualquer acerto.
    O jogador nunca descobre a classe de armadura do alvo pela pergunta (RN-20).
    O erro é julgado pela classe de armadura que o app conhece quando a jogada é feita, então uma reação Escudo que o alvo toma depois não abre a pergunta.
  - **O teste.** O d20 conta como 20, e o total é 20 mais o modificador do teste.
  - **Ordem.** Primeiro o Sortudo, depois o dado de Inspiração de Bardo, depois o Golpe de Sorte, sobre o total que resulta.
  - **Resultado escondido.** Quando a mesa esconde o que a pergunta diria, ela vem em toda rolagem em que o ladino tem um uso e não diz nada do resultado.
    São o teste de cena ou em grupo com a CD escondida, a rolagem de uma disputa ou de Esconder-se, e um ataque com dados de um efeito (Bênção, Praga) somados depois da rolagem.
    Um 20 natural no d20 e um teste sem CD nunca perguntam.
  - **Onde pergunta:** ataques com arma e o ataque de magia contra um alvo, o teste de cena, o teste em grupo, os testes de uma disputa e de Esconder-se, e o teste da Contramágica.
    O jogador rola, ou o mestre rola pelo personagem do jogador.
  - **Privacidade.** A pergunta, o resultado e a linha "Golpe de Sorte" do registro são do jogador da rolagem e do mestre (RN-10).
  - **Quem responde** é o mesmo do Sortudo: o jogador da rolagem, e o mestre depois de 10 segundos.
  - **Desfazer.** Desfazer um ataque, um ataque de magia ou uma Contramágica devolve o uso.
    Os outros testes não se desfazem, então o uso deles continua gasto até um descanso.
  - **Fora do alcance:** a busca por armadilhas, a dica do quebra-cabeça, os testes de resistência e o de morte, uma conjuração com vários ataques ou alvos, e as rolagens feitas na ação de outra pessoa.
    Um NPC e as criaturas do mestre nunca perguntam.

Como é construído: [Arquitetura](../../architecture/play/held-rolls.md) e [ataques e dano](../../architecture/play/attacks-and-damage.md).
Testes: `combat-rolls.spec.ts` e `scenes.spec.ts` (`@RN-35`).

## RN-36: Quem lê uma linha da conversa da cena

A conversa de uma sessão de jogo (MR-051) é um feed de texto. Cada linha tem um autor, um falante e seus leitores, e o servidor decide os três.

- **Quem fala como quem.** O mestre fala como o narrador ou como qualquer NPC da campanha (a linha mostra o nome do NPC e o retrato de cena dele, quando tem). Um jogador fala como o próprio personagem vivo, nunca o de outro (RN-18), ou fora do personagem, o que mostra o nome de exibição do jogador. Uma linha tem de 1 a 2.000 caracteres.
- **Quem lê.** Uma linha é para a mesa toda ou para leitores escolhidos. O mestre sempre lê todas as linhas. O mestre pode escolher qualquer conjunto de jogadores. Um jogador pode escolher todos ou "só o mestre". O autor sempre vê a própria linha.
- **O que quem não lê nunca recebe** (RN-10): o texto, a imagem, a existência da linha, a contagem de linhas, um aviso de que foi enviada e o áudio dela. Vale para a leitura da sessão, o stream ao vivo, o resumo da sessão e a rota da voz; quem não lê e pede o áudio ou a imagem da linha recebe `404`, como para algo que não existe.
- **Uma imagem** (só o mestre, da galeria da campanha) deixa os leitores da linha abrirem essa imagem, como "mostrar imagem" faz (MR-028), e nada além: uma imagem que é o fundo de um mapa com névoa é mostrada como a cópia dela (RN-10).
- **A voz.** A narração e as falas de NPC podem ser ouvidas; as linhas dos jogadores são só texto. O áudio é feito na primeira vez que um leitor pede, guardado com a linha e entregue só aos leitores dela.
- **A digitação do mestre** é um aviso sem conteúdo para os jogadores ("O mestre está escrevendo…"); a digitação dos jogadores não aparece.
- **Quando uma conta é apagada,** as linhas dela ficam e o autor aparece como "Jogador removido".

Como é feito: [Arquitetura](../../architecture/play/live-session.md#the-conversation-of-the-scene).
Testes: `conversa.spec.ts` (`@RN-36`) e `internal/leaktest`.

## RN-37: Áreas que as magias mantêm no mapa

Algumas magias deixam no mapa uma área que continua valendo depois da conjuração: Espíritos Guardiões, Raio Lunar, Névoa Mortal, Teia, Área Escorregadia, Constrição, Névoa Obscurecente, Escuridão, Névoa Fétida, Silêncio, Crescer Espinhos, Muralha de Fogo e Esfera Flamejante (SRD 5.1).
Num mapa com grade, quem conjura posiciona a área como em qualquer magia de área ([Magias de área na grade](#magias-de-área-na-grade)) escolhendo um ponto (`origin`), e o servidor a mantém como uma **zona**. Num mapa, uma magia cuja área é posta num ponto (uma esfera, um cilindro, um só cubo à distância) é recusada sem um, e a Muralha de Fogo também.
A Esfera Flamejante é aceita sem um, e então não põe zona.
As outras magias conjuradas sem ponto não põem zona: cada uma é a magia com os alvos e os efeitos dela. Uma zona guarda os quadrados que cobre, a magia, quem a conjurou e quanto tempo dura.
Uma magia que o mestre escreveu para a mesa pode manter a área do mesmo jeito ([RN-23](#rn-23-conteúdo-da-mesa)). Sem grade (RN-25) uma zona não tem quadrado: ela guarda quem está na área, as criaturas que quem conjurou listou (veja "Sem grade" abaixo).

- **Sem grade.** A conjuração de uma magia que mantém uma área põe a zona com as criaturas listadas dentro dela; uma lista sem ninguém põe uma zona vazia, e nenhum número de alvos limita a lista. A conjuração pede o que pede num mapa: Área Escorregadia, Constrição e Muralha de Fogo pedem o teste de quem foi listado, Teia põe o efeito dela neles, e as outras não atingem ninguém. Nenhuma muralha é posicionada: quem foi listado está nela. Uma magia preparada põe a zona quando é liberada. Uma criatura na zona começa e termina o turno dentro como num mapa, com os mesmos testes, uma vez por turno; o Silêncio age sobre ela; uma criatura que Espíritos Guardiões segura e não poupa tem metade do deslocamento enquanto está na zona, reduzido uma vez só por mais auras que a segurem, sem efeito no cartão. Crescer Espinhos fere a criatura que está nele em 2d4 para cada 1,5 m inteiro da distância de um "Gastar movimento", num único dano pendente; um salto e uma criatura no ar não se ferem. O terreno difícil não custa nada a mais, e o mestre o julga. Uma zona não se move sozinha (não há deriva, nada segue quem conjurou); uma criatura que sai do combate deixa de estar nela. O mestre define quem está nela a qualquer momento, sobre a lista como ele a lê: uma criatura posta na lista é pega como quem entra, uma vez por turno, e o teste de uma criatura que os jogadores não veem espera em silêncio como num mapa, seja de quem for a magia; uma criatura tirada não recebe nada e continua com o que a segura, a não ser numa Teia, que a solta. Uma muralha tem ainda um segundo grupo, perto do lado que queima, que não recebe pedido nenhum ao entrar e sofre o dano no fim do próprio turno. Uma criatura que a zona poupa não pode ser posta nela, e uma que já estava listada e passou a ser poupada sai com a mudança. Quem conjurou move uma zona que se move com uma ação listando quem está na área nova, entre as criaturas que vê: a lista é substituída, só quem não estava nela é pego, e nenhuma distância é medida. A linha do registro da mudança do mestre é só dele. O mestre pode desfazer as duas, a não ser que um teste pedido já tenha sido respondido. A visão não tem regra: o mestre julga o que uma nuvem esconde. Ela acaba com a concentração e com o tempo, e o mestre pode encerrá-la.

- **O que uma zona faz.** Uma criatura que a área pega faz o teste de resistência da magia: Sabedoria em Espíritos Guardiões, Constituição em Raio Lunar e Névoa Mortal, Destreza em Teia e Área Escorregadia, Força em Constrição, Constituição em Névoa Fétida, Destreza na conjuração da Muralha de Fogo. Névoa Obscurecente, Escuridão, Silêncio e Crescer Espinhos não pedem teste, nem os golpes seguintes da Muralha de Fogo. As três primeiras causam o dano numa falha e metade dele num sucesso; o dano tem os dados do espaço com que a magia foi conjurada. O teste, o dano e o modo como ele cai são os de uma conjuração: um NPC sofre o dano na hora, o personagem de um jogador espera o mestre (RN-02), e o teste de concentração de quem se feriu vem em seguida (RN-31).
- **Uma vez por turno.** Uma zona atinge uma criatura no máximo uma vez a cada turno, tenha ela entrado andando ou começado o turno dentro. Sair e entrar de novo, ou andar dentro da área, não a atinge mais naquele turno; o turno seguinte começa uma contagem nova. O teste que a Teia pede no começo do turno a quem ela já prende, quando tem resultado (passou ou falhou, rolado pelo app, pelo jogador ou pelo mestre, digitado, com dado de bônus ou com Resistência Lendária), é essa vez: sair e voltar no mesmo turno, ou atravessar a área, não pede outro teste nem interrompe a caminhada. Um teste fechado sem resultado (dispensado pelo mestre, ou encerrado porque a criatura saiu antes de responder) não conta. O "turno" é o turno que está correndo, seja de quem for: uma criatura empurrada para dentro da área no turno de outro é atingida então, e de novo quando o turno dela começa ali; o turno de um grupo de iniciativa é um turno só, quem quer que dele aja. A conjuração, a entrada e o fim do turno de Área Escorregadia pedem um teste cada, uma vez por turno. A Muralha de Fogo atinge uma vez na entrada e outra no fim do turno; duas muralhas atingem duas vezes. Crescer Espinhos não conta: fere a cada movimento.
- **Quando uma zona pega.** Espíritos Guardiões, Raio Lunar e Névoa Mortal pegam quem entra e quem começa o turno dentro; a conjuração não atinge ninguém, e uma criatura na área na conjuração é pega ao começar o turno ali ou ao entrar de novo. Teia pega os mesmos dois, e o efeito dela cai sobre as criaturas dentro da área na conjuração. Área Escorregadia pega as criaturas dentro na conjuração, quem entra e quem termina o turno dentro. Constrição pega só as criaturas dentro na conjuração. Névoa Fétida pega quem começa o turno dentro; a conjuração não atinge ninguém. Crescer Espinhos pega a criatura por cada quadrado que ela percorre ou em que é empurrada lá dentro. Muralha de Fogo pega as criaturas dentro na conjuração, quem entra e quem termina o turno dentro da muralha ou a até 3 m do lado que queima. Névoa Obscurecente, Escuridão e Silêncio não pegam ninguém.
- **Quando uma zona olha.** A cada mudança de quadrado: uma caminhada, um salto, uma criatura empurrada (Onda Trovejante, o empurrão do monge), derrubada para trás por um empurrão, arrastada ou teletransportada (Passo Nebuloso cai na área como um passo cairia) ou posta em outro lugar pelo mestre (um movimento forçado), e no começo de cada turno. A criatura no ar que desce numa área que fica no chão entra nela: descer conta como um quadrado em que ela entra, seja qual for o movimento que a faz descer (pousar onde está, andar ou saltar a partir do ar, o movimento do mestre). O dano que uma zona causou é um dano pendente próprio, que o mestre descarta enquanto espera e cuja rolagem ou aplicação desfaz como qualquer outra. Desfazer um movimento não reavalia nada e leva o que uma zona fez por causa dele: a pergunta, a resposta, o dano que espera e o dano que o app rolou e aplicou na hora (o de uma criatura sem jogador). Um dano rolado ou aplicado por um passo próprio é desfeito antes.
- **A pergunta do teste.** Quando uma zona atinge o personagem de um jogador, o jogador é perguntado, como no teste que um efeito pede (RN-22): "Rolar no app", ou um d20 digitado nos dados físicos (RN-18), e o app soma o bônus; o turno espera a resposta.
  O teste de um NPC o app rola na hora, exceto o de um NPC com Resistência Lendária e um uso sobrando: ele é pedido ao mestre, que rola e pode usar a característica (RN-29).
  O turno não espera essa pergunta quando quem conjurou é o personagem de um jogador que não vê a criatura.
  Uma criatura em duas zonas recebe uma pergunta de cada vez, na ordem em que as magias foram conjuradas: a seguinte abre quando a anterior é respondida.
  Depois do teste o dano cai como o dano de um efeito (metade num sucesso): um NPC o sofre, o personagem de um jogador espera o mestre aplicar.
  Numa zona cuja magia não pede teste, o dano espera ser rolado por quem rola o dano de quem conjurou.
  Essa pessoa pode rolar na hora, no turno de qualquer um.
  O dano só segura o turno do próprio conjurador, também com 0 pontos de vida e de um personagem marcado como morto na página dele, que fica na ordem até o mestre confirmar a morte (com a morte confirmada ele sai da ordem dos turnos, não tem turno a segurar, e o dano ainda pode ser rolado), o mestre sempre pode resolvê-lo por um jogador ausente, e um dano numa criatura que o jogador não vê, ou numa que o fim de uma concentração tirou do combate (também para o mestre), não segura nada.
  A linha do encontro no registro diz que o dano ainda não foi rolado, e recebe o valor com a rolagem.
  Um dano descartado antes de entrar (pelo mestre, por um turno que passou por cima dele, por uma criatura que saiu do combate ou pelo fim do combate) faz a linha dizer isso: o valor "descartado" (depois dos ajustes para o mestre e o jogador do personagem ferido, como rolado para os outros), ou "o dano foi descartado" se nunca foi rolado.
  O "Desfazer" do movimento, pelo mestre, leva o dano que espera junto com a linha dele.
  Um dano já rolado ou aplicado é desfeito primeiro, depois o movimento.
- **Deslocamento e terreno.** Uma criatura que Espíritos Guardiões atinge anda com metade do deslocamento naquele turno. Teia, Área Escorregadia, Constrição e Crescer Espinhos são terreno difícil: um quadrado delas custa o dobro para andar. Quem voa paga o da Teia, que enche o ar, e não o das outras três, que cobrem o chão.
- **Como uma zona acaba, e a linha dela.** O registro tem uma linha para cada jeito: quem conjurou perdeu a concentração, começou outra magia de concentração (a linha diz que a zona acabou com a magia antiga), o tempo passou, ou o mestre a encerrou. O mestre encerra uma zona com "Encerrar zona"; só ele pode, para uma concentração que acabou fora do app. As linhas de um conjurador escondido são do mestre. O "Desfazer" do mestre sobre a conjuração leva a zona junto com a concentração. O que uma zona fez depois volta com a ação que o causou.
O desfazer de uma caminhada, de montar ou desmontar, de um empurrão, da resposta de uma característica ou de um teletransporte leva o que uma zona fez por causa dele.
Voltam a pergunta, a resposta, o dano, o efeito, os pontos de vida de quem o app rolou, a concentração que acabou, a marca do turno e o que a resposta gastou.
Um dano rolado ou aplicado por uma ação própria é desfeito antes, por essa ação.
Se os pontos de vida mudaram depois por outro caminho, nada é desfeito.
O que uma zona fez na conjuração (Área Escorregadia, Constrição) se desfaz com ela, inclusive a queda ou a contenção que a resposta de um jogador deu depois. As linhas dos testes saem do registro junto.
- **O que um jogador lê de uma zona.** Um jogador lê o nome, a forma, os quadrados, "Concentração de <quem conjurou>" e quem está dentro (entre os que ele vê) de qualquer zona cujo conjurador ele vê. O teste, a CD, os dados, o dano, as notas e o tempo são do mestre e do jogador de quem conjurou: outro jogador não lê nenhum deles. A pergunta do teste é a única exceção: o jogador cuja criatura o faz lê a CD quando a mesa mostra a CD dos testes de resistência (RN-24).
- **Quem é poupado.** Espíritos Guardiões deixa em paz quem conjura e os aliados de quem conjura: a magia deixa quem conjura nomear as criaturas que ela não afeta, e a mesa usa a escolha mais comum. Raio Lunar, Névoa Mortal, Teia, Área Escorregadia, Constrição, Névoa Fétida, Crescer Espinhos e Muralha de Fogo pegam todos, inclusive quem conjura e os aliados.
- **Como acaba.** Com a concentração (outra magia de concentração, 0 pontos de vida, o mestre encerrando) e com o tempo, contado até o começo do turno de quem conjura: 1 minuto são 10 rodadas (Raio Lunar), 10 minutos são 100 (Espíritos Guardiões, Névoa Mortal), 1 hora são 600 (Teia). Área Escorregadia não pede concentração e acaba só com o tempo, 1 minuto (10 rodadas); Constrição pede 1 minuto de concentração. O "Desfazer" do mestre sobre a conjuração leva a zona junto com a concentração. Névoa Obscurecente dura 1 hora (600 rodadas), Escuridão 10 minutos (100), Névoa Fétida 1 minuto (10), Silêncio 10 minutos (100), Crescer Espinhos 10 minutos (100) e Muralha de Fogo 1 minuto (10), todas por concentração. O "Desfazer" do mestre sobre o que encerrou a concentração traz a área de volta onde ela estava, e ela não pega de novo quem já tinha pegado naquele turno; um teste que ela pedia quando acabou é pedido de novo quando o "Desfazer" volta o que encerrou a área e isso foi um "Encerrar" do mestre (de um efeito ou de uma área), um "Remover do combate" ou o fim de um turno; quando foi qualquer outro fim, ele não é pedido de novo.
- **Como se move.** Espíritos Guardiões é centrado em quem conjura e vai aonde essa pessoa vai; as criaturas que a nova área alcança contam como se tivessem entrado. Raio Lunar fica onde foi posto, e em cada turno seguinte quem conjura pode gastar uma ação para movê-lo até 18 m ("Mover o raio"); o mestre move qualquer zona sem a ação nem a distância, ou age por quem conjura: aí é o turno de quem conjura, a ação é gasta e a distância vale, e o mestre confirma para passar de qualquer uma das duas. Névoa Mortal anda 3 m (dois quadrados) para longe de quem conjura no começo de cada turno de quem conjura, até onde as paredes deixam; as criaturas que ela alcança contam como se tivessem entrado. Esfera Flamejante é rolada por quem conjura com uma ação bônus, até 9 m. Teia, Crescer Espinhos e Muralha de Fogo ficam paradas. Uma muralha não se move: o mestre a encerra e a magia é conjurada de novo.
- **Esfera Flamejante.** Uma esfera de 1,5 m de diâmetro, um quadrado, num quadrado livre, concentração de até 1 minuto. Uma criatura que termina o turno a até 1,5 m dela faz um teste de Destreza contra 2d6 de dano de fogo (mais 1d6 por espaço acima do 2º), metade num sucesso; ninguém é poupado, e a conjuração não atinge ninguém. Quem conjura gasta uma ação bônus para rolá-la até 9 m em linha reta; uma parede a para. Rolada contra uma criatura, ela para antes dela e essa criatura faz o teste na hora; quem está no caminho não é atingido, e uma criatura que quem conjura não enxerga é atingida sem que o conjurador ou a mesa sejam avisados. O mestre a move pelo cartão da zona sem alcance, custo nem parede. Sem grade, quem conjura nomeia a criatura atingida, ou nenhuma.
- **Teia.** A conjuração põe o efeito da teia nas criaturas dentro da área, com o teste de Destreza no começo do turno delas. Uma criatura que entra depois faz o teste de Destreza na hora, e uma falha a prende com o mesmo efeito; uma criatura que a teia já segura, ou de quem já pede um teste, não é perguntada duas vezes, nem no começo do turno dela. Teia solta quem sai dela: o efeito e o teste que esperava acabam juntos, com uma linha do registro para cada efeito que acabou, dizendo que a criatura saiu da área; o mestre a lê, e também o jogador de um personagem ou de uma criatura sua que saiu, e a linha de uma criatura de fora do grupo é só do mestre. Uma caminhada que atravessaria a teia termina no primeiro quadrado dela quando a teia pediria um teste à criatura naquele momento, e o teste é pedido ali. Quem já foi perguntado neste turno segue andando. Um teste fechado antes do resultado, porque a criatura está fora da teia, não conta como pedido no turno. Um salto, um empurrão, a ação de empurrar, o arrasto, um teletransporte ou a colocação pelo mestre que atravessa e termina fora não pede nada. Constrição segura até a magia acabar ou até a criatura se soltar.
- **Área Escorregadia.** Um quadrado de 3 m num ponto, terreno difícil. Cada criatura nele quando ele surge faz um teste de Destreza ou cai no chão; quem entra e quem termina o turno ali faz o mesmo teste (um na entrada e um no fim do turno). Não pede teste no começo do turno. A pergunta do fim do turno abre junto com os testes que os efeitos da criatura pedem então. Cair dura até a criatura se levantar, então não acaba com a zona. O "Desfazer" da conjuração levanta de novo as criaturas que ela derrubou.
- **Constrição.** Um quadrado de 6 m num ponto, terreno difícil, concentração de até 1 minuto. Só as criaturas na área quando a magia é conjurada fazem um teste de Força; uma falha prende a criatura até a magia acabar, e ela pode gastar a ação num teste de Força contra a CD da magia para se soltar, como na teia. Uma criatura que entra depois não é perguntada. A contenção acaba com a concentração, e o "Desfazer" da conjuração a tira.
- **Névoa Obscurecente.** Uma esfera de 6 m de raio num ponto, muito obscurecida, concentração de até 1 hora. Cada espaço acima do 1º soma 6 m ao raio. Ela se espalha pelos cantos.
- **Escuridão.** Uma esfera de 4,5 m de raio num ponto, escuridão mágica, concentração de até 10 minutos. A visão no escuro não enxerga nela e nenhuma luz que a mesa pinta ou carrega a ilumina; a visão verdadeira, a visão às cegas e a Visão do diabo (36 m) enxergam. A Visão do diabo enxerga a escuridão como luz clara e deixa a penumbra como penumbra. A forma em objeto da magia e as magias de luz que a dissipam ficam por conta do mestre. Ela se espalha pelos cantos.
- **Névoa Fétida.** Uma esfera de 6 m de raio num ponto, muito obscurecida, concentração de até 1 minuto. Uma criatura que começa o turno dentro faz um teste de Constituição e, se falhar, gasta a ação engasgando: a ação daquele turno fica usada. Uma criatura está dentro quando todos os seus quadrados estão na esfera. Uma criatura imune a dano de veneno ou à condição envenenado não é perguntada. Nada mais conta: o app não lê o tipo da criatura. Ela se espalha pelos cantos.
- **Silêncio.** Uma esfera de 6 m de raio num ponto, concentração de até 10 minutos. Não pede teste de ninguém e a conjuração não atinge ninguém. Uma criatura está dentro quando todos os seus quadrados estão na esfera. Uma criatura dentro fica imune a dano trovejante, fica surda e não pode conjurar uma magia com componente verbal: a conjuração é recusada e não custa nada, e uma magia só com componentes somáticos ou materiais é conjurada normalmente. A condição surdo dura enquanto a criatura está dentro, acaba quando ela sai ou a esfera acaba, e não substitui uma surdez de outra fonte. Uma criatura em duas esferas só perde a condição quando está fora das duas. Só o dono da criatura e o mestre leem a condição surdo (ela não tem sinal por fora). Reviver e as magias de reação com componente verbal são recusadas dentro da esfera como quaisquer outras. Silêncio não se espalha pelos cantos. O som que atravessa a esfera e os objetos são do mestre decidir. Se Magia Sutil deixa quem conjura lançar uma magia verbal dentro da esfera, o mestre decide: o app recusa a conjuração.
- **Crescer Espinhos.** Um cilindro de 6 m de raio num ponto, terreno difícil, concentração de até 10 minutos. Não pede teste e a conjuração não atinge ninguém. Uma criatura que se move pela área sofre 2d4 de dano perfurante por cada passo que deixa algum quadrado do espaço dela lá dentro: o dano espera ser rolado por quem rola o dano de quem conjurou. Andar, ser empurrada ou derrubada para trás e ser arrastada contam; um salto, um teletransporte e a colocação pelo mestre não contam, porque não atravessam quadrado. Descer do ar sobre a área é a exceção: conta como um quadrado em que ela entra, seja qual for o movimento que a faz descer. Uma criatura agarrada que quem a agarra arrasta pela área se fere pelos quadrados que percorre. Uma criatura que voa passa por cima dos espinhos e não se fere, como o terreno difícil do chão não lhe custa nada. Não poupa ninguém e não é uma vez por turno: a criatura se fere de novo a cada movimento. Quem começa dentro, ou é posto dentro no chão, só se fere ao se mover. A área aparece para todos os jogadores; o teste de Percepção que deixa a criatura ver o chão camuflado não tem regra, e o mestre decide quem notou.
- **Muralha de Fogo.** Uma muralha de fogo posta a partir de um ponto, concentração de até 1 minuto. O app posiciona uma linha reta ou um anel: a muralha reta sai do ponto numa das oito direções, com 18 m no máximo, e o anel tem diâmetro de 6 m no máximo. O SRD não exige que a muralha de 18 m seja reta: uma muralha torta fica por conta do mestre. O comprimento é "até": quem conjura pode pôr uma muralha ou um anel menor, de 1,5 m em 1,5 m. Uma muralha na diagonal segue a regra de distância do mapa, então 18 m são 12 quadrados numa linha e 9 na diagonal. Quem conjura escolhe, na conjuração, o lado que queima: esquerda ou direita da muralha reta, dentro ou fora do anel. As criaturas dentro da muralha na conjuração fazem um teste de Destreza contra 5d8 de dano de fogo (1d8 a mais por espaço acima do 4º), metade num sucesso. Depois da conjuração, sem teste, uma criatura que termina o turno dentro da muralha ou a até 3 m do lado que queima sofre o dano uma vez, e uma criatura que entra na muralha o sofre também, como um golpe à parte: entrar e terminar o turno dentro são dois golpes. A muralha fere e não impede: ninguém é barrado ao cruzá-la. A folha de conjuração pergunta onde a muralha fica (linha reta ou anel, a direção, o comprimento e o lado que queima) antes do lançamento.
- **As decisões do mestre.** Seis magias deixam um julgamento para a mesa: a luz de uma magia de nível 2 ou menor que a Escuridão toque é dissipada; um vento forte dispersa a Névoa Obscurecente em 1 rodada; uma criatura que não precisa respirar passa no teste da Névoa Fétida (o app já poupa quem é imune a veneno e não sabe nada de respiração); um metamorfo faz o teste do Raio Lunar com desvantagem e, se falhar, volta à forma original e não muda de forma até sair da luz, e o cilindro fica em penumbra; cada 1,5 m de Teia exposto ao fogo queima em 1 rodada (2d4 de fogo a quem começa o turno nele), e a Teia sem apoio desaba no início do próximo turno de quem conjurou; a Esfera Flamejante põe fogo em objetos inflamáveis que ninguém veste nem carrega e emite luz clara até 6 m e penumbra por mais 6 m. O app não decide nenhuma delas; o mestre as aplica, encerrando a zona ou dizendo ao jogador para não rolar. Quando a conjuração põe uma zona, o cartão da zona do mestre diz a decisão em uma linha; o cartão de um jogador não tem essa linha, e o servidor manda a decisão só ao mestre. Quando a conjuração não põe zona (uma conjuração num mapa sem ponto escolhido, uma conjuração fora de combate), as palavras são uma nota da magia, no resultado da conjuração. Numa conjuração em combate, elas também aparecem sob a linha do mestre no registro; numa conjuração fora de combate, só o resultado de quem conjurou as mostra, como em qualquer outra nota de magia.
- **O que uma nuvem faz com a visão (mapas com névoa).** Num mapa com névoa, uma linha de visão que cruza um quadrado de Névoa Obscurecente, de Névoa Fétida ou de Muralha de Fogo é bloqueada, e o que está na nuvem não é visto de fora. Uma criatura enxerga a partir dos quadrados do seu espaço, e de um quadrado dentro de uma nuvem ela enxerga só aquele quadrado. Que é isso o que se enxerga de dentro de uma nuvem, e que uma linha que cruza uma nuvem é bloqueada, é a regra da mesa. O obscurecimento pesado do SRD só cega quem tenta ver algo na área. Quem tem visão às cegas enxerga através da nuvem dentro do alcance. A nuvem ou a muralha de um conjurador escondido bloqueia a visão do mesmo jeito. Os quadrados de Escuridão são escuros seja qual for a luz, e só a visão verdadeira, a visão às cegas ou a Visão do diabo (até 36 m) enxerga dentro deles. A Visão do diabo não enxerga através de uma nuvem. Num mapa sem névoa as zonas são desenhadas e não escondem nada no mapa, mas num combate uma nuvem ou uma Escuridão ainda impede uma criatura de ver a outra (nos itens a seguir).
- **O que a visão faz num ataque.** Quando uma criatura não consegue ser vista por outra, o ataque conta isso, para os dois lados: quem não vê o alvo ataca com desvantagem ("Alvo que o atacante não vê: desvantagem"), e quem o alvo não vê ataca com vantagem ("Atacante que o alvo não vê: vantagem"). As duas juntas se cancelam. Vale entre criaturas de lados opostos, e o modo que o mestre escolhe continua valendo.
  - Num mapa com névoa, a luz, as paredes, as nuvens e a escuridão mágica impedem uma criatura de ver, com os sentidos da ficha. Se o personagem de um jogador vê um NPC segue o que o jogador dele vê ali.
  - Num mapa sem névoa, só uma nuvem ou uma Escuridão fazem isso. Uma nuvem entre os dois, ou sobre eles, está no caminho; uma Escuridão cobre quem está nela e não esconde nada além dela. A luz pintada, a luz de base e as paredes não mudam ataque nenhum.
  - Sem grade nenhuma zona tem quadrados: o mestre escolhe o modo. Num mapa sem névoa o seletor de modo do mestre diz "Este mapa não tem névoa: a luz não conta. Se alguém não vê o outro, escolha o modo."
- **Reações que dependem da visão.** O ataque de oportunidade que o app oferece, a Contramágica e a reação a dano seguem a mesma regra: uma criatura que não percebe quem se move ou quem conjura, através de uma nuvem ou numa Escuridão sem Visão do diabo, visão verdadeira nem visão às cegas ao alcance, não faz nenhuma delas, num mapa com névoa ou sem. O sentido sísmico ao alcance também alcança uma criatura no chão. O ataque de oportunidade que o mestre oferece à mão é decisão dele: nenhuma luz, nuvem ou Escuridão o recusa.
- **Limites.** O que a visão verdadeira faz além da visão (ilusões, formas verdadeiras, Plano Etéreo) é do mestre. Não há camada pintada para folhagem densa. O teste de Percepção do próprio NPC não lê a luz (issue #1150).
- **O que os jogadores leem (RN-10).** O mapa mostra uma zona a todos que veem quem a conjurou. A zona de um conjurador escondido é só do mestre, no combate, no registro e nos avisos do stream: a cópia do mestre a marca, a de um jogador não tem rastro dela. A linha de que uma criatura foi atingida nomeia a criatura só para quem a vê e para quem a conjurou; a CD é do mestre, e do jogador do alvo quando a mesa mostra a CD dos testes de resistência (RN-24). Uma criatura que os jogadores não veem não é nomeada por uma zona que a atinge.

As zonas estão em `Encounter.zones` para o mapa desenhar; `MoveSpellZone` move uma (`PreviewSpellZoneMove` diz onde ela pararia), e sem mapa `SetSpellZoneMembers` define quem está em uma.
Como é feito: [Arquitetura](../../architecture/play/spell-zones.md).
Testes: `zones_test.go`, `zones_grease_test.go`, `zones_obscure_test.go` e `zones_hidden_test.go` em `internal/play`, e `internal/leaktest`.

## RN-38: Ações de teste de resistência de uma criatura

Um NPC que vem do bestiário (RN-29) tem as ações da ficha do SRD 5.1, e o app lê do texto delas o que consegue calcular.
Uma ação que pede um teste de resistência em vez de rolar para acertar (o sopro de um dragão, um olhar, uma presença aterradora) é usada pelo mestre no cartão do NPC, em "Outras ações", no turno desse NPC; só o mestre pode. A recusa que o jogador teria por uma ação gasta é o [aviso do mestre](#o-aviso-do-mestre) para o mestre, que pode seguir.
O cartão mostra o que o app leu da ação: o atributo e a CD do teste, a área, o dano com o que o sucesso faz ("metade se passar" ou "nada se passar") e a condição que uma falha dá (RN-39).

- **Até onde o app lê uma ação.** Cada ação é *estruturada* (toda parte de dano, teste e condição do texto está no plano), *parcial* (o plano tem o teste ou o dano, mas o texto diz algo mais, um número ou uma condição que o app não calcula) ou *só texto* (nada a rolar). Numa ação parcial ou só texto o cartão mostra o texto do SRD, em inglês, como lembrete, e uma nota ("O texto diz algo que o app não calcula: leia o lembrete."). O que o plano não consegue ler fica no texto para o mestre decidir.
- **Quem é atingido.** Num mapa, uma ação com forma pergunta para onde ela vai, com o mesmo mapa da área das magias: um cone, uma linha ou um cubo a partir de uma direção, uma esfera ou um cilindro num ponto (até 36 m de distância, pois a ficha descreve a distância em texto), e um raio ao redor da criatura, sem escolha. O servidor pega quem está dentro, com a cobertura, e o mestre não nomeia ninguém. Uma ação sem forma, e toda ação num combate sem grade (RN-25), pede que o mestre nomeie os alvos; os inimigos da criatura já começam marcados. Num mapa, quando o texto da ação dá uma distância ("uma criatura que ela possa ver a até 18 m"), só os inimigos dentro dela começam marcados, e nomear uma criatura além dela gera o [aviso do mestre](#o-aviso-do-mestre).
- **O teste.** O app rola um d20 para cada alvo contra a CD da ação (o personagem de um jogador também, como no teste de uma magia com os dados do app), com os modificadores, vantagens e condições do próprio alvo.
- **O dano.** O dano que o teste governa abre como dano pendente para cada alvo que o toma, nas partes da ficha (RN-42): inteiro para quem falha, metade para quem passa quando a ação diz "metade", nada para quem passa quando diz "nada". O alvo NPC toma na hora e o personagem de um jogador espera o mestre, como em qualquer dano (RN-02); o dano aparece sob o resultado e é aplicado ou descartado ali. O teste de concentração de quem tomou dano vem em seguida (RN-31).
- **O que o uso custa.** A ação do turno do NPC. Não há espaço de magia, concentração nem janela de reação; um limite como "Recarga 5–6" ou "3/dia" (o SRD diz "Recharge 5-6" e "3/day") é mostrado e imposto como a RN-29 diz, também para o mestre. O registro tem uma linha para o uso, e "Desfazer última ação" o desfaz com o dano e a condição.
- **O que os jogadores leem (RN-20).** Um jogador nunca vê uma ficha, a CD de uma ação nem a chave dela (que revela o tipo da criatura). A linha do registro diz o nome da ação e, para cada alvo que o jogador vê, se passou ou falhou, com o dano; os dados do teste e a CD são do mestre, e o dono de um personagem alvo lê os dados do próprio personagem. A ação de uma criatura escondida é mascarada como o ataque de um NPC escondido.

Como é construído: [Ataques e dano](../../architecture/play/attacks-and-damage.md#a-creatures-actions-and-riders) e [Regras: criaturas](../../architecture/rules-creatures-items.md#the-actions-of-a-stat-block).
Testes: `combat_creature_action_test.go` em `internal/play`, `creatureaction_test.go` em `internal/leaktest` (`TestACreatureActionShowsThePlayersTheirSaveNeverTheStatBlock`) e `monsterplan_test.go` em `internal/rules`.

## RN-39: Condição de um teste falho

Quando o teste de uma ação de criatura (RN-38) nomeia uma condição, o alvo que falha recebe a condição, como qualquer outra (RN-22), a menos que seja imune a ela, pela ficha, pelo bloco de estatísticas ou por um efeito, ou já a tenha.
O SRD diz a duração ("por 1 minuto") e às vezes um novo teste no fim de cada turno do alvo; o app escreve as duas coisas na linha do registro e numa nota sob o resultado e não conta o tempo, então o mestre encerra a condição.
A condição de um ataque, de uma ação ou de uma armadilha que dura mais de um minuto vira um efeito do personagem quando o combate termina, e o mestre também a encerra fora do combate; o combate seguinte a traz junto.
O tempo que vale é o da condição que a ação dá, nunca o de uma imunidade ou de outra condição do mesmo texto.
Uma condição sem tempo e sem cura, como o enfeitiçamento do Escravizar do aboleth, sai com o combate.
Esse tempo e a fonte de uma condição acabam quando a condição deixa de existir sem um efeito, e o "desfazer" do mestre deixa os dois como estavam antes do ato.
Uma condição que o texto só encerra com uma cura também vira um efeito do personagem: o veneno do cão da morte e o do otyugh, a flecha da erínia, e petrificado, como quer que tenha sido dado, a não ser por um efeito com tempo próprio.
O que acaba com o que prende (um agarrão, uma teia, uma rede) e uma condição sem tempo vão embora com o combate.
A linha do registro diz quais alvos a receberam. Um jogador lê a condição de um alvo que é dele e de um que tem um sinal que todos veem; de qualquer outro alvo, só se passou ou falhou.
Quando uma proteção ou uma imunidade impede a condição num alvo que falhou, o resultado diz "Não teve efeito." e a linha do registro termina com "Não teve efeito no [alvo]" ("A condição não teve efeito no [alvo]" quando a ação também o feriu), para quem leria a condição; só o mestre lê o motivo, e um jogador lê as mesmas palavras para a proteção e para a imunidade.
De um alvo que passou, ou que já tinha a condição, nada disso é escrito, e a duração e o novo teste só aparecem quando algum alvo recebeu a condição.

## RN-40: Efeito extra no acerto de uma criatura

Alguns ataques da ficha somam algo ao acerto: as garras do carniçal e a mordida da aranha gigante pedem um teste do alvo (uma condição, ou dano extra com metade se passar), e o ataque de uma serpente constritora agarra sem teste (o SRD dá uma CD de fuga).
O ataque em si é feito como antes, com o cartão de ataque.
O efeito é da ficha, então um monstro do mestre, a criatura de um personagem (um lobo conjurado) e um druida em Forma Selvagem como essa fera o oferecem do mesmo jeito.
A condição de um efeito extra que uma proteção ou uma imunidade impede diz "não teve efeito" no fim da linha do efeito no registro ("a condição não teve efeito" quando o teste também decidia um dano), para os mesmos leitores de uma ação com teste (RN-39).
A oferta vai só para o mestre: o jogador da criatura e o do druida não a leem nem respondem.
A criatura de um personagem também é um alvo como o personagem (a mordida de um monstro num familiar, num lobo conjurado ou numa montaria): a oferta é feita, o teste é rolado com o bônus da própria criatura e valem as imunidades dela. Quem aplica é o mestre, e o jogador da criatura lê a rolagem do teste e o resultado, como o jogador de um personagem.
Um efeito que pede o teste de novo quando há dano (Riso Histérico) também o pede à criatura, e o mestre o rola; uma criatura que o dano derrotou não faz teste. A concentração de um personagem e a Repreensão Infernal não são de uma criatura.
O dano extra que ela abre é do atacante, então esse jogador o rola como o resto do dano do ataque (RN-20).
A CD é a da ficha, nunca a CD das magias do druida.
O druida que deixa a forma, antes ou depois de o dano cair, mantém o efeito daquele acerto.
Depois que o dano caiu num alvo do outro lado, e o acerto não derrubou o alvo (num ataque sem dano, depois que o acerto se confirma: Escudo ou Aparar é perguntado antes, como em qualquer acerto), o mestre recebe uma oferta ao lado dos cartões de dano: "Pedir teste de resistência de Brisa (CD 10, Constituição). Se falhar: Paralisado" ou "Agarrar (CD de fuga 12)", com "Aplicar" e "Dispensar".

- **Aplicar.** Num teste, o app rola o teste do alvo, abre o dano extra como dano pendente (metade se passar, quando a ação diz) e dá a condição a quem falha (RN-39). Num agarrão, o app dá a condição, faz o atacante segurar o alvo (no lugar de outra criatura que o segurava) e escreve a CD de fuga na linha; um alvo imune a Agarrado não recebe nem uma coisa nem outra. O escape, e o fim da agarrada, seguem a RN-34.
- **Um dreno.** Falhar no teste contra o Drenar vida de um espectro, de um wight ou de uma aparição, ou contra o golpe de um golem de argila, reduz o máximo de pontos de vida no valor do dano sofrido. O app não muda o máximo.
  O cartão mostra o número, o dano depois da resistência, e quanto dura: até um descanso longo, ou, no golem, até Restauração Maior ou outra magia.
  Depois de um teste falho um lembrete mantém o número, e ele continua depois do fim da rodada, até o mestre o dispensar. O alvo cujo máximo chega a 0 morre, e o mestre resolve. Um jogador não lê nada disso.
- **O porte, a contenção e o limite do agarrão** vêm do texto do ataque (SRD 5.1, "Monsters"). Um alvo maior do que o texto permite ("Medium or smaller") gera o aviso ao mestre no "Aplicar". Quando o texto diz que o alvo fica impedido até a agarrada acabar, o app dá Impedido junto com a agarrada e o retira por qualquer fim dela (soltar, fuga vencida, agarrador removido, incapacitado ou fora do alcance, agarrada de outra criatura que não impede); uma contenção que já havia antes permanece, a de um efeito duradouro dura o que o efeito durar, e um alvo imune a Impedido é agarrado sem ficar impedido. Um ataque que só segura tantas criaturas (uma da constritora, duas das garras do caranguejo, seis dos tentáculos do roper, dez dos do kraken) avisa o mestre na rolagem do ataque contra uma criatura além do limite, contando só as agarradas feitas por aquele mesmo ataque. O mesmo se pergunta no "Aplicar" quando outra agarrada desse ataque veio depois da rolagem, a não ser que o mestre já tenha passado do limite naquela rolagem.
- **Desfazer.** Desfazer uma ação que encerrou uma agarrada (a condição tirada à mão, um acerto que leva o agarrador a 0) devolve a agarrada com as condições, quando as duas criaturas ainda estão no combate e nenhuma outra agarrou o alvo desde então. Agarrar à mão, pela mesma criatura, quem ela já segura mantém a agarrada do ataque e a contenção.
- **Dispensar.** Nada acontece e o registro diz que o mestre deixou o efeito de lado.
- **Uma vez.** Um ataque oferece o efeito uma vez para cada dano; um alvo derrubado não tem oferta, e o desfazer do mestre sobre esse dano retira a oferta. Uma oferta respondida não se desfaz, como os efeitos do monge (RN-35).
- **O que os jogadores leem (RN-20).** Um jogador nunca recebe a oferta: o efeito da criatura é só do mestre. A linha da resposta nomeia o ataque e o alvo; a rolagem do teste (d20 e total) é do mestre e do dono do alvo, a CD é só do mestre (como na RN-20), e um jogador que tente responder é recusado, exista a oferta ou não.
- **Limites que o mestre julga.** A oferta mostra o texto do SRD da ação ("Texto do SRD") e, quando a ficha define um, o limite de porte ("Só criaturas até grande"). O app confere só o porte no agarrão (acima) e nunca o tipo: exceções como a paralisia do carniçal que ignora elfos e mortos-vivos ficam por conta do mestre ao aplicar. Uma ação cujo teste tem efeito próprio no sucesso ("other") é marcada como parcial, porque o plano a lê como nenhum. A disputa de escape de quem foi agarrado é contra a CD de fuga da ficha (RN-34), que só o mestre lê.

### O lembrete do que o texto diz depois do acerto

Alguns ataques dizem algo que o app não aplica: o acerto de uma sombra tira 1d4 da Força do alvo, as mordidas dos vampiros baixam o máximo de pontos de vida, a teia de uma aranha prende o alvo.
Quando o dano desse acerto cai, ou, num ataque sem dano, quando o acerto se confirma, o mestre lê um lembrete com o texto do SRD do ataque, com o nome do alvo. Ele vem também quando o acerto leva o alvo a 0 pontos de vida. Nada é rolado e nada muda na ficha; o mestre o fecha.
Não é o cartão acima, e a regra é outra:

- **O cartão** (um teste ou um agarrão) não é oferecido para um alvo que o acerto derrubou.
- **O lembrete** não tem esse limite: não há nada a rolar.
- **Nunca os dois ao mesmo tempo.** Um acerto com cartão recebe só o cartão, e o cartão mostra "Texto do SRD" quando o texto diz mais. O lembrete de um dreno vem depois do cartão, num teste falho. Se esse acerto derruba o alvo, o cartão não vem e o lembrete vem, quando o texto tem algo depois do acerto.
- **Sem lembrete** para um texto que só diz outro valor do dano, uma regra sobre o dano, uma escolha no lugar do dano, o que acontece a um objeto que ninguém veste ou carrega, ou para quem é o teste (um limite de porte, uma exceção).
- **As mesmas condições** do cartão: uma vez para cada dano, nunca no lado do próprio atacante, aberto até ser fechado ou a rodada acabar (o lembrete do dreno não acaba com a rodada: fica até ser fechado). Ao contrário do cartão, o lembrete fica quando o atacante cai, mas não quando o mestre o tira do combate: a sombra derrubada por uma Repreensão Infernal já tinha drenado a Força.
- **Fechar** não escreve linha e não é uma ação a desfazer. O desfazer do acerto leva o lembrete, aberto ou fechado.
- **O que os jogadores leem.** Nada: o lembrete, o texto e o motivo são só do mestre.

Como é construído: [Ataques e dano](../../architecture/play/attacks-and-damage.md#a-creatures-actions-and-riders).
**Empurrar ou puxar de uma característica.** Uma característica de uma ficha (a Explosão Repulsiva, ou uma da mesa) pode oferecer empurrar ou puxar a criatura acertada, depois que o dano caiu, ao lado de qualquer outra oferta daquele acerto. O mestre pode desfazer a resposta: a criatura volta e a oferta fica aberta de novo. O que uma área no mapa (RN-37) fez por causa do movimento volta junto com ele. A exceção é a resposta que leva junto a área que acompanha a criatura sem que a área pegue ninguém: ela não é desfeita, e o mestre devolve a criatura com um movimento forçado. Uma oferta de uma criatura sem jogador que o mestre dispensa não é contada a nenhum jogador. Uma característica também pode oferecer um efeito que dura: o mestre pode desfazer a resposta, o que tira o efeito, devolve o que ele substituiu e reabre a oferta enquanto o turno continua. A oferta cuja criatura saiu do combate (uma invocação dispensada) sai com ela.
O jogador de quem ataca e o mestre respondem; num NPC, só o mestre.
Um ataque próprio de uma criatura da mesa que um personagem tem faz a mesma oferta, só de empurrar ou puxar, ao dono da criatura (RN-35).
Escolhe-se a distância, até a da característica em passos de 1,5 m, ou dispensa-se.
Não há oferta num erro, num alvo derrubado, num alvo do mesmo lado de quem ataca nem num que o jogador de quem ataca não vê.
Ela acaba com o turno e com o desfazer do acerto.
Uma característica de uma vez por turno é gasta quando aplicada, não quando dispensada.
Um movimento de 1,5 m na diagonal é um quadrado.

Uma característica da mesa pode, em vez disso, descrever um efeito duradouro no alvo (condições, ou uma mudança nas jogadas dele) que acaba no próximo turno de quem atacou ou depois de algumas rodadas, com ou sem teste de resistência; cada oferta é uma coisa só, o movimento ou o efeito. Esse efeito pode deixar o alvo mais lento (de 1,5 a 18 m a menos de deslocamento, como o Raio de Gelo); o deslocamento nunca fica abaixo de 0. No app, o cartão dessa oferta diz a frase do efeito, com "Aplicar" e "Dispensar"; o registro diz "aplicado" só quando o efeito foi aplicado (quando o alvo passa no teste de resistência, diz que ele passou), e só a linha do mestre diz por que um alvo imune não recebeu nada.

Testes: `TestACreatureRiderShowsThePlayersTheirSaveNeverTheStatBlock` e `TestTheReminderOfAHitIsTheMasters` em `internal/leaktest`.

## RN-41: Ações sem rolagem

Uma criatura tem ações que não rolam nada: Mudar de Forma, Invisibilidade, um teletransporte, um toque que cura (SRD 5.1).
O app não as joga.
O mestre usa a ação no cartão do NPC como qualquer outra: ela gasta a ação do NPC, o registro ganha "usou <ação>: lembrete, a ação foi gasta" e o cartão mostra o texto do SRD, em inglês, com "Lembrete registrado no registro do combate. A ação foi gasta."
O mestre faz o resto à mão (posição, pontos de vida e condições da criatura) com as ferramentas da ordem.
Um jogador lê a linha do registro só com o nome da ação.

## RN-42: Ataque de monstro com várias partes de dano

Um ataque da ficha pode causar mais de um tipo de dano (uma espada flamejante: cortante mais fogo; uma mordida: perfurante mais veneno).
A primeira parte é o dano do próprio ataque e as outras vêm do plano da ficha, então um acerto abre um só dano pendente com todas as partes como partes automáticas: um "Aplicar", uma checagem de concentração, e cada parte é resistida, tornada vulnerável ou imune pelo próprio tipo de dano (RN-20, RN-22).
Um acerto crítico segue a regra da mesa (RN-24) em todas as partes.
Um druida em Forma Selvagem que ataca como uma fera também ganha as outras partes da fera, e as mantém se a forma acabar antes de o dano cair.
O ataque da forma de fera não confere nem gasta o limite da ação (uma Recarga, um número de usos), porque nada o recarrega para um personagem.
Qualquer outro ataque do personagem de um jogador não muda.
Um jogador lê o dano como rolado, com o tipo de cada parte, e nunca o que o alvo resiste.

Alguns ataques dão outro valor para a primeira parte: uma arma com as duas mãos, uma criatura aumentada ou em forma pequena ou média, um enxame com metade dos pontos de vida ou menos, uma azagaia arremessada além do alcance corpo a corpo.
O mestre escolhe a empunhadura, o tamanho ou a forma no cartão, e o primeiro valor é o padrão.
A escolha vale para aquela criatura até o fim do combate.
O app escolhe a metade do enxame (sem os pontos de vida temporários) e o arremesso: além do alcance corpo a corpo num mapa e, sem mapa, a qualquer distância que não seja "Junto" ([RN-25](#rn-25-distancia)); uma arma segurada com as duas mãos e arremessada rola os dados de uma mão.
Um dano fixo não pede dado, e um acerto crítico não dobra nada nele.
Um ataque sem dano, e sem nada a somar, não abre dano.
O jogador não lê nenhuma dessas escolhas nem o motivo.

## RN-43: A Inspiração do mestre

**Construída em parte.**
Construído: a concessão do mestre, a lista de quem a tem e gastá-la numa jogada de ataque, num conjuro com uma só jogada de ataque, num teste de resistência de concentração, num teste de resistência de efeito, num teste de cena, num teste em grupo, numa disputa (o início e a resposta), em Esconder, numa busca por armadilhas e numa tentativa de dica de quebra-cabeça.
Também construído: pedir para passá-la a outro personagem de jogador e a resposta do mestre ao pedido, com as linhas no registro do combate e o desfazer do mestre de uma passagem aceita; o desfazer do mestre de uma concessão; e a pergunta do mestre sobre uma Inspiração que uma jogada gastou à toa.
Limites do que está construído: fora de um combate a passagem e a concessão não escrevem linha em registro e não se desfazem (as respostas aparecem na lista de quem a tem e no aviso ao vivo). O mestre só retira uma concessão com o desfazer, num combate; ele não pode passar uma Inspiração (só quem a tem pede), e conceder a quem já tem uma é recusado, então fora de um combate nada tira a Inspiração de um personagem além de gastá-la.
Não construído: gastá-la num teste de morte, num teste de Contramágica e na iniciativa.
Este é o comportamento pretendido:

O mestre concede Inspiração a um personagem de jogador como recompensa por jogar bem (PHB 2014, cap. 4, fora do SRD 5.1).
O app diz "Inspiração"; ela não é o dado de Inspiração de Bardo, que o bardo dá com uma característica de classe (RN-35).
O personagem a tem ou não: ela nunca acumula, e conceder a um personagem que já tem uma é recusado.
Criaturas, NPCs e personagens na reserva nunca a têm.
O jogador de quem a tem a gasta para fazer, com vantagem, uma jogada de ataque, um teste de resistência ou um teste de habilidade do próprio personagem.
O jogador escolhe antes de o d20 ser rolado, e a vantagem se anula com a desvantagem como qualquer outra.
Um jogador só pode passá-la a outro personagem de jogador da mesma campanha pedindo, e só com uma sessão aberta (o mestre responde à mesa): o mestre lê "<jogador> quer passar a Inspiração para <personagem>" e aceita ("Aceitar") ou recusa ("Recusar"). Enquanto o mestre não responde, nada muda de lugar.
- **O pedido.** Um personagem tem um pedido por vez. Enquanto ele espera, quem pediu lê "Esperando o mestre", pode cancelá-lo e não pode gastar a Inspiração (o gasto é recusado até o pedido ser respondido ou cancelado); uma jogada que uma janela de reação segurou e refaz nesse meio-tempo é feita sem ela, e diz isso.
- **Aceitar.** Muda a Inspiração de lugar: quem pediu a perde e quem recebe passa a tê-la. Quem recebe e já tem uma não pode recebê-la: só o mestre é avisado, nada muda e o pedido continua, para ele recusar. Quem pediu nunca lê o estado de quem recebe.
- **Recusar.** Ela continua com quem pediu, que lê uma só frase para toda recusa: "O mestre recusou: a Inspiração continua com você."
- **O fim da sessão** cancela os pedidos ainda abertos: a Inspiração continua com quem pediu.
- **O pedido acompanha o personagem.** O pedido pertence ao personagem que vai dar a Inspiração: se esse personagem muda de dono enquanto o pedido espera, o novo dono o lê e o cancela, e o dono anterior não lê nem cancela nada dele.
- **Um personagem que não pode ficar com ela.** O "Devolver" do mestre e o desfazer dele de uma passagem aceita recusam um personagem que está na reserva ou que deixou de ser personagem de jogador: nada muda e a pergunta da devolução continua aberta, então ele ainda pode escolher "Manter gasta". O "Aceitar" de uma passagem recusa do mesmo modo quem pediu, se está na reserva, e quem recebe, se não pode ficar com ela.
- **Uma devolução que o próprio app faz** (uma jogada segurada que cai antes de ser respondida, o desfazer de uma jogada) sempre devolve a Inspiração ao personagem que a gastou, também quando esse personagem está na reserva: ela desfaz um gasto, e não há ninguém a quem dizer não.
- **Quem pediu e está na reserva** não tem dono, então ninguém cancela o pedido dele: ele se encerra pelo "Recusar" do mestre ou pelo fim da sessão.
- **Quem lê.** O mestre lê todos os pedidos; quem pediu, só os seus; quem recebe não lê nada até ela mudar de mãos e então só que a tem. Outro jogador não lê nada (RN-10).
- **Num combate.** A resposta é uma linha do registro do combate, nas palavras de cada leitor: o mestre lê os nomes, quem pediu lê o que aconteceu com a sua, quem recebe lê quem a passou para ele, e nenhum outro jogador lê nada. O combatente de um personagem de jogador não pode ser escondido da mesa, então nenhum combatente escondido entra numa concessão, numa passagem ou numa devolução; o código ainda deixa só do mestre a linha de uma entrada assim, se ela existisse. O desfazer do mestre de uma passagem aceita é um só passo: ela volta a quem pediu e sai de quem recebeu, que lê "O mestre desfez a passagem: a Inspiração não está mais com você."; é recusado se quem recebeu já a gastou ou se quem pediu tem outra. Uma recusa ou uma desistência é contada só ao jogador de quem pediu (e ao mestre); só uma passagem aceita é contada ao jogador de quem recebe. A concessão do mestre é uma linha que só ele lê ("O mestre deu a Inspiração a …"), para que o desfazer dela apareça como o de qualquer ação; desfazer uma concessão ou uma passagem aceita também encerra o pedido que quem a tinha fez para passá-la adiante. A desistência de quem pediu e uma recusa escritas num combate também são linhas, e cada uma vira a última ação do mestre: o desfazer dela só tira a linha, pois a Inspiração nunca mudou de lugar.
- **A devolução.** Quando uma jogada a gastou e ela não acrescentou nada sobre todas as fontes de vantagem (uma fonte que o jogador não pode ler já a dava), a jogada resolve na hora e o mestre escolhe "Devolver" ou "Manter gasta". O jogador lê só "O mestre devolveu a sua Inspiração.", nunca o porquê; uma pergunta sem resposta mantém a Inspiração gasta quando a sessão acaba. A pergunta pertence à sua jogada: desfazer a jogada, ou esquecê-la antes de ser respondida, devolve a Inspiração e encerra a pergunta como mantida (desfazer a conjuração cujo teste de zona a gastou também); e "Devolver" para quem já tem uma Inspiração é recusado, de modo que um gasto nunca é devolvido duas vezes.
O desfazer do mestre desfaz uma concessão feita por engano, num combate; uma já gasta é recusada.
Um jogador lê só se os próprios personagens a têm.
Outro jogador não lê quem a tem nem que ela mudou de mãos (RN-10).

## RN-44: Infusões do artífice

**Construída em parte.**
Construído: o lado do servidor para os itens do próprio artífice: os registros, o limite, os números na ficha, a sintonização, o aviso da transmissão e os eventos da sessão da mesa.
Não construído: as telas; um item de outro personagem; as cargas de um item infundido; o fim de uma infusão quando a subida de nível troca a escolha.
Este é o comportamento pretendido:

Um artífice (uma classe do conteúdo da mesa) conhece infusões, escolhidas como opções da característica da sua classe, e as põe em itens.
Uma infusão num item é um registro: qual infusão, em qual item, desde quando, e se o item está sintonizado.
A ficha lista os registros, valendo ou não, do mais antigo ao mais novo, e os números que uma infusão dá são calculados do registro e do nível na classe quando a ficha é lida.
O app nunca confere se um descanso longo terminou: a mesa decide quando uma infusão é posta, e o mestre não aprova nada.

**Quem.** O dono do artífice e o mestre põem uma infusão, a mudam de item e a encerram, também numa ficha trancada, como o equipar funciona.
Nesta versão o item é do próprio artífice.
Nenhum outro jogador as lê nem as muda.

**O item.**
Uma infusão vai no tipo de peça que ela pede (uma arma, uma arma de arremesso, uma arma com munição, uma armadura, um escudo, ou uma armadura ou um escudo).
Uma que vai em qualquer objeto, ou num foco de conjuração, vai num objeto que o jogador nomeia, que a ficha não lista como peça.
O nome é uma linha de 1 a 40 caracteres, e dois objetos podem ter o mesmo nome.
Uma peça que já é mágica (um bônus mágico, ou a marca de mágica da arma) não recebe uma infusão, e uma peça guarda uma só infusão.
A lista de peças diz, para cada uma, o motivo de ela não poder recebê-la, em palavras.

**Um foco de conjuração.**
O bônus dele vai para o ataque de magia de cada classe e de toda magia que uma raça, um talento ou uma característica dá, nunca para a CD de resistência; com mais de um, vale só o melhor que conta.

**O limite e o fim da mais antiga.**
A característica da classe diz quantas infusões ficam em uso ao mesmo tempo, por nível na classe.
Pôr uma no limite encerra uma: o jogador pode escolher qual (uma que conta no limite), e sem escolha é a mais antiga.
Pôr uma numa peça que já tem uma, escolhendo esse registro para encerrar, a substitui, no limite ou não.
Uma escrita nunca tira um registro válido em silêncio: depois de pôr uma infusão ou mudar uma de peça, todo registro que valia continua valendo, menos o que o pedido encerra.
Com o limite cheio, o registro a encerrar precisa ser um que conta no limite.
Escolher um que está acima do limite é recusado e nada muda, porque encerrá-lo não libera lugar; o jogador o encerra sozinho, o que também não libera lugar.
Com o limite cheio, pôr uma infusão numa peça que tem um registro acima do limite é recusado, com ou sem registro escolhido, pelo mesmo motivo.
Com o limite cheio, mudar de peça um registro que não vale agora e passaria a contar depois da mudança é recusado: a mudança começa o tempo de novo, ele viraria o mais novo e o registro válido mais antigo cederia sem ser encerrado.
Isso vale para um registro acima do limite e para um cuja peça saiu da ficha.
Com um lugar livre, o mesmo registro muda de peça.
Escolher o registro que está na peça que recebe a infusão, quando ele não vale por outro motivo (um pré-requisito perdido, ou de outro artífice), não pede nada a mais: ele termina como termina quando nenhum é escolhido, e o registro válido mais antigo cede com o seu encerramento.
A ficha nunca aplica mais infusões do que o limite: quando mais registros valem (o mestre devolveu uma escolha, um pré-requisito voltou, ou um nível foi tirado), os mais antigos cedem, dizem "acima do limite", não dão número e não ocupam lugar de sintonização.
Nada termina sozinho: o registro fica, para o dono ou o mestre encerrar ou manter.
Uma infusão só de texto, que o app não calcula, conta como uma; as telas vão marcar o item como texto que a mesa aplica.
Mudar uma infusão para outro item começa a contar o tempo de novo.

**Números.**
Uma infusão com bônus mágico segue as regras do bônus mágico do equipamento (RN-02): vale para uma peça equipada, um escudo não soma nada enquanto uma arma de duas mãos está equipada, e uma infusão que pede sintonização não soma nada até o item estar sintonizado.
A ficha nomeia a infusão na peça, no ataque dela e nas linhas de modificadores.
Um bônus manual na mesma peça vence: a infusão não dá número ali, e um bônus manual novo numa peça com infusão é recusado.
Um registro que não vale agora (o nível na classe, a característica, a peça ou um pré-requisito sumiu, ou o limite não tem lugar para ele) não dá número e não ocupa lugar do limite.
Uma opção que o mestre arquivou ou desligou depois da escolha continua infundindo.

**Sintonização.**
Uma infusão que a pede conta entre os três itens a que o personagem está sintonizado (RN-02), como um item mágico, e o jogador a sintoniza na janela de um descanso, como qualquer item.
Ao pôr a infusão, quem a põe pode sintonizar na hora, dentro dessa janela.

**O que encerra um registro.**
O jogador ou o mestre o encerra (o item volta a ser o item comum).
Uma infusão nova no limite encerra a que cede lugar.
Uma peça que sai da ficha encerra o registro dela.
Um registro antigo que não vale agora termina quando a peça dele ou a infusão dele é posta em uso de novo.
Uma infusão que a subida de nível não deixa o personagem manter também encerra, e isso espera as telas da subida de nível.
Um personagem que morre mantém os registros até o mestre encerrá-los: o mestre pode encerrar um, e o dono não.
Um personagem morto não recebe infusão nova nem muda nenhuma de peça.

**Quem lê o quê.**
O dono e o mestre leem os registros na ficha.
A sessão da mesa guarda um evento para cada mudança enquanto há uma sessão aberta, e nenhum quando não há sessão aberta.
O registro do combate, os destaques e o resumo não fazem linha deles, e nenhum jogador os lê.
O desfazer do mestre não desfaz uma infusão, e uma infusão fecha a cadeia do desfazer.
O mestre e o dono são avisados, sem conteúdo, de que as infusões mudaram, e o combate que tem o artífice lê o turno de novo.
Uma cópia da campanha (o pacote) não traz registros: um personagem importado não tem nenhum.

## RN-45: A decisão do mestre

**A regra permanente (RN-45 a RN-47).**
Um limite de regra que nenhuma decisão de produto assinada cobre segue o SRD 5.1.
Quatro motivos impedem que um limite o siga:

- segui-lo revelaria informação escondida (RN-10);
- segui-lo tomaria uma decisão que é do mestre (RN-45, esta regra);
- o SRD não diz nada sobre o caso (RN-46);
- segui-lo exigiria um registro de que o app não guarda nada (RN-47).

Qualquer outro motivo para manter um limite, o custo inclusive, precisa de uma decisão de produto própria.

**O que o produto faz.**
Onde o SRD 5.1 deixa um resultado ao julgamento do mestre, o app não aplica nada dele.
Exemplos são o que uma adivinhação responde, o que um aliado chamado de outro plano pede em troca e o que a ilusão de um lugar mostra.
O mestre decide na mesa, e o app nunca decide isso por ele.

**Quem protege.**
O mestre, cuja palavra na mesa continua sendo dele.

**Como a mesa percebe.**
Uma entrada mantida por este motivo tem uma linha no manifesto de cobertura das regras com o estado `by-design` e `rule=RN-45`.
O manifesto e o seu teste estão em [Conteúdo das regras](../../rules-content.md#the-rule-coverage-manifest).
O documento das regras não lista nenhuma dessas entradas.

## RN-46: O SRD não diz nada

**O que o produto faz.**
Onde o SRD 5.1 não dá regra para um caso que o app encontra, o app não acrescenta nenhuma e a mesa decide.
A regra permanente e os outros motivos estão escritos uma só vez em [RN-45](#rn-45-a-decisão-do-mestre).

**Quem protege.**
A mesa, que mantém o caso nas próprias mãos, e o produto, que não inventa regra que o livro não tem.

**Como a mesa percebe.**
Uma entrada mantida por este motivo tem uma linha no manifesto de cobertura das regras com o estado `by-design` e `rule=RN-46`.
O manifesto e o seu teste estão em [Conteúdo das regras](../../rules-content.md#the-rule-coverage-manifest).
O documento das regras não lista nenhuma dessas entradas.

## RN-47: Um registro que o app não guarda

**O que o produto faz.**
Onde seguir o SRD 5.1 exige algo de que o app não guarda registro nenhum, o app não aplica nada disso e o mestre aplica na mesa.
A lista é fechada:

- uma doença ou uma maldição;
- a idade de uma criatura;
- comida e água;
- os idiomas entendidos em jogo;
- o clima;
- a viagem por terra;
- um objeto como alvo de uma magia;
- um lugar fora do mapa (um espaço extradimensional, outro plano).

O que está fora da lista não é este motivo: esse limite segue o SRD 5.1 ou precisa de uma decisão de produto.
A regra permanente e os outros motivos estão escritos uma só vez em [RN-45](#rn-45-a-decisão-do-mestre).

**Quem protege.**
O mestre, que aplica a regra na mesa sem o app o contradizer.

**Como a mesa percebe.**
Uma entrada mantida por este motivo tem uma linha no manifesto de cobertura das regras com o estado `by-design` e `rule=RN-47`.
O manifesto e o seu teste estão em [Conteúdo das regras](../../rules-content.md#the-rule-coverage-manifest).
O documento das regras não lista nenhuma dessas entradas.

## Fluxos e estados

Dois fluxos guardam as regras do ciclo de vida: quem pode mexer na ficha em cada momento (RN-01, RN-03 e RN-15) e como o jogador chega à sessão (RN-06 e RN-07).

### Ciclo de vida da ficha

```mermaid
stateDiagram-v2
    state "Aguardando aprovação" as Pending
    state "Rascunho" as Draft
    state "Rascunho (cópia)" as DraftCopy
    state "Morto" as Dead

    state Locked {
        state "Em sessão" as InSession
        state "Entre sessões" as BetweenSessions
        InSession --> BetweenSessions : termina
        BetweenSessions --> InSession : próxima sessão
    }

    [*] --> Pending : criada pelo convite com aprovação
    [*] --> Draft : criada pelo convite sem aprovação
    Pending --> Draft : o mestre aprova
    Pending --> [*] : o mestre rejeita
    Draft --> InSession : a próxima sessão começa
    BetweenSessions --> DraftCopy : cópia para outra campanha
    InSession --> Dead : o personagem morre
    BetweenSessions --> Dead : o personagem morre

    note right of Pending : O jogador já edita a ficha, mas só entra na campanha depois da aprovação, RN-15
    note right of Draft : O jogador edita a ficha inteira
    note right of InSession : O sistema marca PV e espaços de magia
    note right of BetweenSessions : O mestre edita e aplica o nível
    note right of DraftCopy : Personagem novo, veja a RN-03
    note right of Dead : Fica no sistema, como base de outro personagem ou como NPC do mestre, RN-03 e RN-04
```

| Estado | Significado |
| --- | --- |
| Aguardando aprovação | Criada por um membro pendente pelo convite com aprovação (RN-15, MR-024). Aprovada, vira rascunho; rejeitada, é apagada. Não trava enquanto espera e não pode morrer. |
| Rascunho (também uma cópia) | O jogador edita a ficha inteira. |
| Travada | Em sessão ou entre sessões: as duas só diferem em haver ou não uma sessão aberta. |
| Morto | Nunca apagado (RN-03); só muda de estado. |

Os NPCs são sempre rascunhos: nunca travam nem morrem, e o mestre sempre os edita.
A trava é por campanha: uma cópia começa como rascunho e só trava na primeira sessão da campanha nova.
Um personagem criado depois da primeira sessão continua rascunho até a próxima sessão começar.
Depois da trava, a história do personagem só muda quando o mestre a destrava (RN-01), e o jogador sobe de nível pela subida de nível guiada (RN-01, MR-040).
Os nomes da API e as colunas estão no [Modelo de dados](../../data/README.md#modules-and-tables).

### Entrada na sessão

```mermaid
flowchart TD
    A["O mestre inicia a sessão"]
    B["O servidor abre a sessão<br/>e trava as fichas que ainda são rascunhos"]
    C["Aviso no app, para quem está com o app aberto"]
    D["Link da sessão, que o mestre envia como preferir"]
    E["O jogador abre o aviso ou o link e entra na conta"]
    F{"É membro ativo?"}
    S{"A sessão está aberta?"}
    G["Entra na sessão, ao vivo, vê o mapa sem spoilers e a própria ficha"]
    H["Vê a mensagem para pedir um convite ao mestre"]
    N["Não vê sessão em andamento, com o link da campanha"]

    A --> B
    B --> C
    B --> D
    C --> E
    D --> E
    E --> F
    F -->|"sim"| S
    F -->|"não, ou pendente"| H
    S -->|"sim"| G
    S -->|"não"| N
```

O aviso e o link só levam até a porta.
O servidor decide se a pessoa entra, conferindo que ela é membro ativo da campanha.
Um membro pendente (RN-15) ainda não é membro, e vê a mesma mensagem que alguém de fora.

## Ver também

- [Histórias e critérios de aceite](historias.md): as histórias que implementam cada regra.
- [Arquitetura](../../architecture/README.md): módulos e códigos de erro que aplicam estas regras.
- [Modelo de dados](../../data/README.md): onde vivem a trava da ficha e os outros estados citados aqui.
- [Glossário](glossario.md)
