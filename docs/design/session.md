# Live session

The session page shows what the master chose to show and what a player may read.
Every piece draws what the server sends (RN-10, RN-20); nothing hidden is drawn grey, it is absent.

## Frames and the meaning of burgundy

A 1 to 2 px `accent` frame means "this is on the players' screens now" or "this is the session": the shown image, the open scene, the session notice, the puzzle notice.
It always comes with a sentence and an icon beside it.
Other panels use a `line` border. A "burgundy border" is never used for anything else, including in-place questions.

## The session bar and the phone nav

- **Session bar** (`pages/live-session/session-header`, `app-session-header`): one row at the top of every live screen (60 px on a computer, 56 px on a phone), for the master and the players alike.
  It holds, left to right: the back link to the campaign (the campaign's name beside the arrow from 768 px, the arrow alone on a phone; its name is "Voltar para a campanha <nome>"), the title "Sessão 3" (the page's `h1`), the "Ao vivo" pill with "desde 20:12" ("desde 30/09 às 20:05" when it started on another day; "desde" goes on a phone), and at the right "Dados" (the free dice roller, below).
  The master also has "Iniciar combate" while no combat is on, the "Tela da mesa" button (from 1024 px, below) and the "Sessão" menu.
  The master's "Iniciar combate" is an outlined button from 768 px and the menu's first item on a phone: the master's "Sessão" is a 44 px button with three dots, and under 360 px "Dados" is an icon for everyone and the live status leaves the bar.
  "Iniciar combate" opens the dialog of the same name (a full-screen dialog on a phone) with the session's current map; it waits while the map is read, and a map that could not be read puts a warning notice with "Tentar de novo" under the bar and starts nothing.
  The dialog's lead says what the old "Combate" strip said: "Escolha quem luta e o app pede a iniciativa de todos." (the theatre of the mind explains itself in the dialog).
  "Adicionar combatente", in a running fight, opens the same dialog as "Adicionar combatentes": "Grupo" comes first, with the characters that are out of the fight, none checked (a reserved one's checkbox is off and cannot be marked), then the NPCs and the bestiary.
  The button says how many come in ("Adicionar 2 personagens", "Adicionar 3 combatentes"), and after a refusal the group and the fight are read again, and then the reason shows in the footer.
- **"Tela da mesa" button** (the master only, from 1024 px, `(min-width: 1024px)` in `session-header/wide-bar.ts`): an outlined button with the TV icon, before the "Sessão" menu, that opens the panel of [the table screen](#the-table-screen-tela-da-mesa).
  Its words follow the TV: "Tela da mesa" while no TV tab is open, "Na TV: Cena" (or "Mapa", "Imagem", "Combate", "Espera") while one is, with a pin marker when the master fixed the item, and "TV sem conexão" with a warning icon and the warning look when the last TV tab lost its connection.
  While a TV tab is open the button takes the accent look.
  Under 1024 px the button leaves the bar and the "Sessão" menu has a line "Tela da mesa…" (the TV icon, and under it a second line: "Nenhuma tela aberta", "Na TV: Cena · espelhando", "Na TV: Mapa · fixo" or "Sem conexão desde 21:14") that opens the same panel.
- **"Sessão" menu** (a Material menu, 250 px, `aria-haspopup="menu"`; the button has its word and a chevron from 768 px and three dots on a phone): "Copiar link da sessão" (RN-07), which turns the button into "Link copiado" for two seconds and, if the clipboard refuses, shows the link in a selected read-only field under the bar; and "Encerrar sessão…".
- **Ending the session** asks in place under the bar, in a `role="group"` marked `data-confirm` (clicks are ignored for the first 500 ms) on the warning surface: "**Encerrar a sessão 3?** Ela não reabre depois.", "Cancelar" (focused, with a 2 px accent ring, in the neutral ink) and "Confirmar encerramento", the only one outlined in the danger ink; on a phone the two buttons are full width, equal and 48 px high. Cancelling returns focus to the "Sessão" button; a failure says "Não foi possível encerrar a sessão." under the bar.
  While a combat is running or in setup, a line of its own comes first, above the question and part of the group's name: "O combate acaba com a sessão e não volta na próxima. Para dar o XP, encerre antes com "Encerrar combate"." or "O combate que você está montando acaba com a sessão e não volta na próxima.". It follows the combat while the confirm is open, and it is announced (`aria-live`). While the page has no answer about the combat (the read has not answered yet, or the last one failed) and it shows no open one, the line says "Se houver um combate aberto, ele acaba junto com a sessão." instead.
- **Reconnecting:** the pill and "desde" stay; the neutral notice, a full-width row under the title (one line on a phone), says "Reconectando… Última atualização às 21:14. Não dá para rolar sem conexão." (without the time on a phone), and "Dados" is off on a dashed border (still focusable, `aria-describedby` points at the notice).
- **Pinned phone nav** (`app-session-tabs`): under 768 px, "Cena | Ficha | Conversa" is fixed to the bottom of every live screen (64 px plus the safe-area inset), outside the page, so it stays usable while the chat covers it.
  The page keeps `--mr-session-nav` of room under its content, the full-screen chat ends above the nav, and the player's sticky turn bar sits right above it (`bottom: var(--mr-session-nav)`); at 320 x 568 both bars leave the turn usable.
  "Cena" is the page, "Ficha" is the player's panel inside the session (a player without a living character finds the notice that says so; the master's second item is "Grupo", below), "Conversa" the chat; the current one is `aria-current`; the count on "Conversa" (a 20 px pill in `--mr-accent`) is in words in the name and stays live while "Ficha" is open; only the current item is filled, and new messages show as the badge alone. The nav's top line is drawn outside its box (exactly 64 px), so the player's turn bar sits flush above it.
  The open section is a 48 px pill (`--mr-accent-soft`, the ink at 12:1 on it); in the dark theme it has a 2 px `--mr-accent` ring too, since the soft maroon alone is 1.1:1 against the bar.
  While the nav is pinned the page's footer links are not drawn (`body.mr-live-phone`), so nothing sits under it.
  For the master it is "Cena | Grupo | Conversa" ("Combate | Grupo | Conversa" in a combat, where "Grupo" opens the party's panel and the combat waits behind it): "Cena" and "Grupo" choose a tab of the board, "Grupo" carries the amber count of casts waiting.
- **Sticky bars never cover what has the focus** (`keepClear`, `shared/scroll-clearance`): while a bar sticks to the top or the bottom of the screen (the player's turn bar at 1024 px and up, the phone's bar of what is left), the page's `scroll-padding` on that side is the bar's height, its offset and 16 px, followed with a `ResizeObserver`; a bar that flows with the page leaves it clear.

## The master's session outside combat

`pages/live-session/master-board` composes the master's page when no combat is on screen: the tabs "Cena", "Mapa" and "Grupo", with the conversation in a rail.
Nothing here is drawn for a player, and no panel is rebuilt for it: the existing panels are placed in the tabs.

- **Tabs** (`shared/tab-list`, "Seções da mesa"): the ARIA tabs pattern, one tab stop and arrow keys. The tab is the query parameter `?vista=` (`cena`, `mapa`, `grupo`), so a reload or a shared link comes back to it; nothing is stored on the device.
  The default is "Cena" while a scene is open and "Mapa" otherwise; "Abrir cena" switches to "Cena". Every panel stays mounted and is `hidden` when its tab is not the shown one, so a half-written draft, a map and a form keep their state.
  The count sits in the tab's name, as words for a screen reader: "Cena" carries an amber count of new rolls while another tab is shown, "Grupo" the casts waiting.
- **Above the tabs:** the held rolls ("Perguntas pendentes") and the notice about a map that could not be read stay above the tabs for as long as they apply.
- **Cena:** the open scene is one card with the accent frame, and its parts follow one another under a rule each, every one with an icon at the left of its title:
  the open-scene lines (`scene-who`: "Aberta desde 20:20 para" with the players in the scene as chips, a count ("6 de 8 jogadores") and overlapping initials past three, "Quem está na cena" as a text action; under it who is out ("Toren não está nesta cena.", "Fora da cena: Sálvia e Jabuti.") and, for a scene open to only some players, the switch "Os jogadores podem entrar" with its state word, or "Toren entrou na cena às 20:41." after a player joined by themselves; a scene open to everyone keeps "Aberta para os jogadores desde 21:10" and no switch); the title with "Trocar cena" and "Fechar cena" as text actions with icons; "Em cena · 2 de 4" with "+ Pôr em cena" as a text action of the header;
  "Imagens da cena · 3 de 8"; "Ações e rolagens"; "Pistas"; "Ganchos e anotações · Só você vê" as a fold that starts folded. "Rolagens da mesa" closes the column as a one-line fold, outside the card.
  - **Em cena** is one compact row per NPC: an eye at the left (a 44 px button named "Esconder Lia dos jogadores" / "Mostrar Lia aos jogadores"), the token, the name with "Os jogadores veem" or, hidden, "Escondida dos jogadores" in bold (the eye is muted and the "Dar a fala" button is dashed, off and still reachable, since a hidden NPC never speaks), a "Fala agora" / "Dar a fala" button of a fixed width (the speaker's has the 2 px accent border) and a menu with "Tirar de cena" and "Abrir a ficha do NPC".
  - **Imagens da cena** is the row of thumbnails with their names (a tap shows one; the one on show carries "À mostra" and the accent frame) and a dashed "Da galeria" tile at its end; under it "Deixar com os jogadores" with its state word on one line, and "Parar de mostrar" as the one button. An image of the whole map asks first, in place.
    With the scene open to only some players a tap on a thumbnail opens a menu in place ("Mostrar “O porão” para": "Só quem está na cena", the default and checked, "Toda a mesa", "Escolher quem vê…", each with the names small under it) and the thumbnail wears a "Mostrar ▾" tag on hover, on focus and with the menu open (always where there is no hover). Under the row a line says who sees the image on show ("Pensantus e Brisa veem", "Só Brisa vê", "6 de 8 jogadores veem", "Toda a mesa vê", "Os jogadores veem"), with "Mostrar a toda a mesa" (only when the table does not see it yet) and "Mudar quem vê" as text actions. Both choosers are `who-chooser`: the first row "Todos" (a tri-state box), one row per player with the character's name and "na cena" / "fora da cena", a live line ("Pensantus e Brisa veem a imagem.") and Cancelar / Pronto, the last dashed while nobody is chosen; a sheet on a phone, a dialog from a tablet up.
  - **Ações e rolagens** has one line per action ("Percepção · CD 14 · 1 tentativa") with each player's roll as a chip beside it ("Brisa 16 ✓", "Toren 7 ✗": the verdict in an icon and in words). A chip opens the roll under its row (the formula, the mode, "Dar mais uma tentativa"). A roll that arrives while the page is open is "nova" until its chip is opened: the header and the action say "1 rolagem nova". "Só você vê a CD" and "Teste em grupo" (named "Pedir teste em grupo"; its form opens under the header) sit in the header.
  - **Pistas** list each clue with who has it ("Ninguém tem esta pista ainda.", "Com Brisa") and "Revelar" / "Revelar a mais alguém".
  With no scene open the tab holds the scene picker, the full "Imagem para os jogadores" panel and "Pedir teste em grupo". Puzzles close the column.
  An action's eye sits at the left of its row; hidden, the row says "Escondida" with the eye-off icon at the end of its line, and the eye is off when the scene's point is not on the open map. The players' side of a scene open to some ("Nesta cena: você e Brisa", "Entrar na cena") is described under the player's scene.
- **Mapa:** the header is "Mapa atual" beside its select, "24 × 16 · 1,5 m", and "Editar o mapa" and "Abrir mapa" (the map and its controls on the browser's full screen) as text actions with icons. Under the map, the token shapes (Personagem, NPC, Escondido (só você vê), Vez); the legends of the fog and of the marks stay where they are. The zoom buttons that cannot act keep a solid border.
  The sub-tabs "Pontos · Tokens · Névoa e luz · Armadilhas · Tesouro · Encontros" each name their count and are panels that stay mounted; "Tokens" holds the moving of tokens outside combat (below); "Névoa e luz" is there only with fog on, with "Ver como" (one line a person: the name, who plays it, the squares it sees) and "Luz dos personagens" side by side from 720 px of room, and the legend of the marks goes with "Pontos".
  **Tokens (B2, `session-tokens`):** the switch "Os jogadores movem os próprios personagens" (`keep-switch` with its state word and a line under it), then "Pôr o grupo no mapa" and "Selecionar" as outlined buttons (the second `aria-pressed`, with a check), the line "Arrastar um token move esse token. Shift e clique escolhem vários.", then `token-move-panel` (only with someone chosen) and "Tokens no mapa" with a box before each character's row (a creature's has none). One chosen is "Mover Tor": the lead, "Direção" (a 3 × 3 pad of 44 px buttons, the move icon in the middle, one `aria-pressed`) and "Quadrados por toque" (− 1 +), the grey box "Tor vai 3 quadrados para a direita / Distância: 4,5 m", and one button that is dashed while there is no destination ("Escolha o quadrado de destino.") and reads "Movendo Tor…" while the server has not answered. After a move the box reads "Pedido: 10 quadrados (15 m) · andou 5 (7,5 m)" and a notice: green when it got there, amber and bold "O movimento parou antes." with the reason (a wall, "Não dá para passar", a locked door) when it did not, red and "O token voltou para onde estava." when the server refused. Several chosen are "3 selecionados" (no pad: "Arraste um dos 3: os outros vão junto"), "Mover os 3 juntos" and "Limpar seleção". On the map (`move-overlay`, in the map's overlay): a dashed ring on each token chosen, a dashed line and ring to the destination, and after a move that stopped early the solid line walked, an X where it was headed and the pill "7,5 m · parou antes" (the X and the pill do not scale with the zoom). "Pôr o grupo no mapa" is `put-party-dialog` (a dialog of 760 px, a sheet on a phone): "Quem vem · 4 de 5" (a box, the token and the class; one left out says "fora desta vez"), "Formação" (Em fila, Em bloco, Em arco, with one line under it), "Onde ficam: toque num quadrado do mapa" (the map's picture with its layers, the tokens as dots and the corner as a frame; the arrows move it a square), and "Cancelar" / "Pôr 4 no mapa".
- **Grupo:** each panel has an icon at the left of its title and no filled button.
  "Grupo" has one row per character: the token, the name with the class and a condition ("Barda 3 · Envenenada"), "23 de 24 PV" with a thin bar and a word when low, the slots ("1º ○○○● 3 de 4", "Sem espaços de magia"), "Ajustar" as a text action and a menu with "Chamar a atenção"; "Dar XP" is in the title.
  "Cargas e munição" is above "Descanso": one block per character with the items that have charges and the counted ammunition, each row with "N de M" and a "Corrigir" text action.
  "Corrigir" reads the sheets again and opens a stepper in place with "eram N", "Salvar" and "Cancelar"; an item also has a "Destruída" switch.
  "Amanhecer" in the panel head gives the dawn to the whole table and lists what each item regained ("Amanhecer. 2 itens receberam cargas:"); it is off, with "Nenhum item espera o amanhecer.", when nothing waits.
  A failed read says "Não foi possível ler as cargas do grupo.", and an empty party says "Nenhum personagem do grupo tem itens com cargas nem munição."
  "Descanso" is two equal outlined buttons under "Você vê o que volta para cada um e confirma antes.". "Efeitos em jogo" has one row per effect ("Armadura Arcana · Pensantus", the duration and "Os jogadores veem: o dono") with "Encerrar" as a text action, "Adicionar efeito" and "Exaustão" in the header, and "Passar o tempo" as four equal outlined buttons (1 min, 10 min, 1 hora, 8 horas) that pass the time at once; "Outro tempo" opens the seconds field.
  "Magias" counts the casts that wait in amber; a waiting cast is a line on the warning surface ("Pensantus conjura Identificar como ritual. 10 minutos, desde 20:31.") with an outlined "Concluir", and "O que foi conjurado nesta sessão · 4" is a fold.
  Mending on the caster's creatures: the cast sheet lists them as target cards ("Sua criatura"), one or none, a full one off with its reason; the waiting line of such a cast asks "Soma dos dados de 2d6", and the log says "Relógio recuperou 9 PV." to the master and the caster's player.
- **Conversa** is a rail (`shared/session-rail`) from 1024 px, its top level with the tab row, with the heading row (the icon, "Conversa", "4 na mesa" with its icon): a sticky `complementary` column beside the board as tall as the screen, with its own scroll. From 768 to 1023 px it is the board's fourth tab, "Conversa" (with the unread count in words), so it is never only at the bottom of a long page; on a phone it is the pinned nav's "Conversa". The composer keeps its draft across tab changes because the conversation is one component, not one per tab.
- **Phone:** there is no "Mapa" tab; the map is a fold of "Cena" ("Mapa · <nome do mapa>"), and the scene's actions, clues and hooks fold too. The page uses the pinned nav (above) instead of the tab list.

## The table screen (Tela da mesa)

The table screen is the TV at the table: a tab the master opens and drags to a screen the whole table looks at, and the panel with which the master chooses what it shows ([MR-056](../product/stories.md#mr-056-show-the-table-on-a-screen), [RN-10](../product/rules.md#rn-10-map-without-spoilers)).

### The TV page

`pages/table-screen` is the route `/campaigns/:id/table-screen`, without the app's bar and footer.
It is made to be read from a sofa, so its type is large: from 1600 px every size goes up one step (the header, the notice line, the panels).

- **One screen, no scroll.** From 900 px the page is as tall as the window, and the header, the notices and the stage share it; nothing scrolls.
  A list draws only the rows that fit and puts "+N" under it for the rows left out (`tv-fit`, [Web app](../architecture/web.md#the-table-screen-page)); a row is never cut in half.
  Under 900 px the page is one column of natural height that scrolls like any other page.
- **Header** (`app-tv-header`): the icon of the stage, a small line above ("Mapa · Mirathel · Sessão 3"; for the waiting screen only the campaign's name), the title of the stage (the map's name, the image's name, the scene's name, "Combate · Cripta do Corvo", "Combate sem mapa", or "Sessão 3") and the chip of the connection at the right.
- **Chips:** "Ao vivo" (the live pill) while connected; "Reconectando…" (pending look) once the connection or a read has been bad for 3 s; "Sem conexão" (pending look, after a minute) and "Encerrada às 23:40" (neutral).
  A chip always has its icon and its words.
- **Late line:** under the header, a warning notice "Esta tela pode estar atrasada desde 21:14. Ela continua assim por até 1 minuto." while the chip says "Reconectando…".
  After a minute without a connection the stage is hidden: the card "Sem conexão desde 21:14" says that the screen hid what it showed and comes back by itself.
  The line has a polite live region of its own, always in the page, so its coming is read.
- **Notice line:** when the master's pin could not be shown, a plain line under the header says why ("O combate acabou. A TV foi para a tela de espera.", "A cena está aberta só para alguns jogadores, então a TV não a mostra.", "O mapa tem névoa e a Visão do grupo está desligada, então a TV não o mostra.").
  A change of stage is announced to a screen reader ("Na tela: Combate · Cripta do Corvo") in a polite status.
- **Full screen:** a button bar at the top, "Pressione F11 ou clique na tela para pôr em tela cheia.", shows where the browser can; it goes away when the tab is full screen or once used.

| Stage | Layout from 900 px | Under 900 px |
| --- | --- | --- |
| Waiting | Centred: "Nada à mostra ainda", "O que o mestre mostrar à mesa aparece aqui." and "Na mesa" with the characters (up to 12, the rest as "+N") | The same, centred |
| Map | The map in a card, with the free rolls beside it (a column of 260 to 480 px) | The map, then the rolls |
| Image | The picture as large as the room allows, with its name under it | The picture, then the name |
| Scene | The scene's text, and beside it "Em cena" with the NPCs the table sees (up to 8, the speaking one marked "Fala agora"); with no NPC the text takes the whole width | One column |
| Combat with a map | The map, and a column of 280 to 520 px with "Ordem", the rolls and "Último no combate" | One column: the map, the order, the rolls, the log |
| Combat without a map | "Ordem" in the left half, and the rolls and the log in the right | One column |

- **The map** (`app-tv-map`) is the player's map component with its zoom, fit and full-screen buttons off, as tall as its card allows: the picture never pushes the legend out of the card.
  A map with the fog on is drawn from the group's tiles, black where the group does not see.
- **"Ordem"** has one row per combatant the table sees: the token, the name and one word (RN-20), "Vez" for whoever has the turn (a larger token), and "Vez do mestre" with an eye-off icon when the turn is one the table does not see; the round is in the title.
  A player's character or creature with no initiative reads "Esperando a iniciativa", except a commanded creature, which never waits for one.
  One that is down or out keeps its word.
  When the list is longer than the room, the last rows are replaced by "+N".
- **The fog card** (`app-tv-fog-card`): a map icon, "O mapa fica na tela de cada um." and "A névoa está ligada e cada jogador vê só o que o próprio personagem vê.", in a panel in the place of the map, only in a combat whose map the fog hides (the order, the rolls and the log stay).
  A mirrored or pinned map the fog hides is not drawn at all: the waiting screen shows, with the notice line "O mapa tem névoa e a Visão do grupo está desligada, então a TV não o mostra."
- **The refusals and the end** are one card each, centred, with a large icon: "Só o mestre abre a Tela da mesa." (a lock), "Entre para abrir a Tela da mesa." (the page then sends the viewer to sign in and back), "Não deu para abrir a Tela da mesa." (it tries again in 10 s), "Carregando a mesa…", and "A sessão 3 terminou às 23:40." with "Até a próxima sessão de Mirathel." and "O mestre pode fechar esta aba." under the header chip "Encerrada às 23:40".
- **At 390 px** the TV page is the phone layout above: one column, every panel whole, the page scrolls, and the fit hides nothing.

### The master's panel

The panel is the sheet frame (`app-sheet-frame`, small title) opened by `openTableScreenSheet`: a bottom sheet on a phone, a dialog from a tablet up.
It fits one screen in its longest state, at 390 x 844 and at 1280 x 800: the frame's rows sit closer than in the other sheets, and no state makes the body scroll.

- **Title bar:** the TV icon, "Tela da mesa" and a tag at the right: "Aberta" (success look with a check), "Fechada" (neutral), "Abrindo…" after "Abrir a Tela da mesa" until a TV connects, and "Sem conexão" (pending look with a warning icon).
- **States of the body:**
  - Reading: "Lendo a Tela da mesa…".
    A failed first read is a danger notice "Não deu para ler a Tela da mesa." with "Tentar de novo".
  - No TV open: one line, "Abra a Tela da mesa na TV; depois escolha o que ela mostra.", and no rows.
  - Lost: a warning notice "Sem conexão desde 21:14. Depois de 1 minuto a TV esconde o que mostra; volta sozinha quando a conexão voltar."
  - A choice that did not go through: a danger notice "Não deu para mudar a Tela da mesa. A TV continua como estava." with "Tentar de novo"; it replaces the rows, so it is never out of sight.
  - A TV open: "Na TV agora" with the icon and the name ("O mapa **Cripta do Corvo**, fixa."), or the neutral notice of the pin that could not be shown in its place, then the rows.
- **Rows:** "O que a TV mostra" is a radio group.
  The first row is "Espelhar o que eu mostro" ("A TV segue o que você mostra à mesa"); under "Fixar" come "Só o mapa", "Imagem", "Cena", "Combate" and "Tela de espera", each with the name of what it would show under its title.
  Every row is a real radio button (the arrow keys move the choice; a screen reader hears the title, the line and "selecionado, 2 de 6"), at least 50 px high.
  The chosen row has a 2 px accent border, the soft accent surface and the filled radio dot, so the choice is never only a colour.
  While a choice is on its way no row can be picked.
- **Dashed rows:** a row the table cannot fill is dashed, with a "not allowed" mark where the radio dot would be, muted, and cannot be picked; the line under its title is the reason ("Nenhum combate agora.", "Nenhuma imagem à mostra.", "Nenhuma cena aberta.", "A cena está aberta só para alguns.", "Nenhum mapa agora.", "Precisa da Visão do grupo (editor do mapa).").
- **ⓘ:** at the right of "Espelhar", a 44 px button "Como o Espelhar escolhe" (`aria-expanded`).
  Open, it takes the place of the pins: "A TV mostra o primeiro que houver:" and the list "uma imagem mostrada a toda a mesa; o combate; a cena aberta a todos; o mapa; a tela de espera.", and "Na TV agora" steps aside so the panel does not grow.
- **Foot** (never scrolls away): the privacy line with an eye icon, "A TV mostra só o que toda a mesa pode ver. O que é só seu, ou só de alguns jogadores, fica fora."; then "Abrir a Tela da mesa" (a link that opens a new tab; filled in the phone's sheet, outlined in the dialog) and "Copiar o link" (outlined, 44 px).
  "Copiar o link" turns into "Link copiado" with a check for a moment; if the clipboard refuses, the address is shown in a selected read-only field "Endereço da Tela da mesa".
  While the tab opens, "Esperando a tela se conectar." is read under the buttons.
- The link is only the tab's address, with no query and no key; the panel stores nothing in the browser.

## Images shown to players

- **"Imagem para os jogadores"** (`pages/live-session/shown-image-panel`): with a scene open it is the scene's image row (`appearance="row"`: "Da galeria", "Parar de mostrar", the keep switch); otherwise the panel. Empty it says "Nenhuma imagem à mostra." with an outlined "Mostrar imagem"; showing, it has a 1.5 px `accent` frame, the thumbnail, the tag "Mostrando agora" and "Parar de mostrar" / "Trocar imagem".
  Stopping acts at once (showing again undoes it) and moves focus to "Mostrar imagem"; showing moves focus to "Parar de mostrar".
  Every change is announced in a `role="status"`.
- **"Deixar com os jogadores"** is a `role="switch"` that only asks: the server decides and the state comes from the response. The master's list "Deixadas com os jogadores" removes an image with "Tirar".
- **Players' blocks** (`shown-image-block`, `left-images-block`): "O mestre está mostrando" (an `accent` frame) and "Imagens que o mestre deixou (2)" (a `line` border, a fold). The image frame takes the image's proportion and the card's width, at most 40 % of the screen's height and 360 px, a taller image letterboxed on `--mr-ground`, so the scene under it is never pushed off the screen; it never takes focus; a `role="status"` announces changes; "Ver em tela cheia" follows the state (if the master removes the image, it closes). The images left are a grid of two columns of thumbnails, each one a button named "Ver <nome> em tela cheia"; on a phone the block is a fold of one row; from 768 px with an image shown it sits inside the image's card under a divider (the card ends after the thumbnails), and with no image shown it is a card of its own, open. See [The player's scene](#the-players-scene-and-the-ficha-panel).
- **Picker** (`shared/gallery-picker/image-picker-dialog`): a 720 px dialog (full screen on a phone). An image that shows a whole map carries "Mapa inteiro"; where the picker shows it to players, choosing it asks first ("Mostrar o mapa inteiro?", "Voltar" with focus, "Mostrar mesmo assim"). An image that is the background of a hidden map carries "Fundo de mapa escondido".
- **A player's image only while it is shown, left with the players, or from a map they see** (RN-10): the screen keeps nothing for later.

## RP scenes, stage, clues and notes

- **Scene:** the master sees the DC and the result; the player only receives them when the master turns on "Mostrar a CD aos jogadores": off, the player's screen has neither the word "CD" nor "passou".
  Each action rolls up to its attempt limit (1 by default); after the last roll the row shows the result and "Sem mais tentativas".
- **A save that fails with no die** (`auto_fail` from the server: a Strength or Dexterity save of a paralyzed, stunned, unconscious or petrified character, or one at 0 hit points; `shared/auto-fail`): the sheet of the scene action and of the group check has the danger notice "Falha automática." and, under it, the reason with the `block` icon ("Paralisado: falha sem rolar nos testes de resistência de Força e de Destreza."), and one filled "Continuar": no bonus, die, typed field, Inspiração or hand-off to the master.
  The result is the "Falhou" tag and "Sem rolagem." in a live region that is on the sheet from the start; the group check's card reads "Abrir a folha".
  The master's group list shows the reason and "sem rolagem" under the name and the tag "Falha automática", counts the member as answered, has no "Rolar por" and says it in a live region of its own.
  The master's roll line reads "Falha automática · Paralisado, sem rolagem" in the formula's place, and its chip has the `block` icon where the total would be; the player's row of the action says "Sem rolagem.".
- **An effect's die on an asked check** (Orientação, Bênção, Perdição; `app-check-roll-form` with `ExtraDiceState`): at a physical-dice roll the player's sheet and the master's "Rolar por" row work as the scene's roll sheet does. Once the server says the roll takes a die, the sentence "Esta rolagem leva mais um d4: role-o e digite o resultado." appears and the form draws "Resultado do d4 (Outra fonte)", above the d20 field, naming no effect; the d20 typed stays.
  With the field empty nothing is sent ("Digite o resultado do d4 antes de confirmar."). The app's dice draw no field. Another character or another check starts with none: the sentence and the field go with their question, so they are gone when the check is replaced or closed, when the character got the roll from somebody else (the master's form closes) and on the player's result step.
  The result lists each effect's line ("Orientação +1d4: 3"): in the player's "Como foi rolado" and under the character's name in the master's list. For an effect the master hides, the player reads "Outra fonte +1d4: 3"; the master always reads the effect's name.
  A master's roll that waits for an answer about it (Sortudo, Inspiração de Bardo, Golpe de Sorte, a table's reroll rule) closes the row's form with no error: the question is in "Perguntas pendentes".
- **While a combat is on screen the scene blocks are not drawn;** the scene stays open on the server and returns as it was when the combat ends.
- **Stage** (`scene/stage-player`): the NPCs in the scene are chips on a grid of two columns (three from a host 520 px wide): a 48 px square portrait (contained, never cropped) or the initials, and the name, which wraps when it is long (the chip grows, never cuts it). Whoever speaks has a 2 px `--mr-ink` border on the portrait, a bold name and "Fala agora" in words; empty, the stage disappears. A chip opens the portrait larger.
- **Clues, hooks and notes:** every form that takes free text carries the "É ficção" notice; no player screen shows the hooks, an unrevealed clue or the name of an undiscovered scene.
  "Anotações" is a button in the shell (`shell/session-notes`) that opens a sheet; a clue that arrives shows a notice.
- **Session summary** (`shared/highlights`, `shared/session-summary`): one box per category with the number as the largest text; a tie names everyone. The player sees only "O combate acabou" with "Você" in words.

## The player's scene and the "Ficha" panel

The player's page outside a combat (`live-session.html`, the `player-board` block) reads in this order, and the same blocks sit differently by width.

- **A phone (under 768 px):** a group check when the master asked one, then "O mestre está mostrando" while an image is shown (at most 40 % of the screen, "Ver em tela cheia"), which stays above the scene and is never inside a tab.
  With a scene open, the scene's card (`scene-player`) is its title and then tabs "Ações · Mapa · Imagens · n" (`app-tab-list`, the ARIA tabs pattern, every panel mounted and `hidden` while another is open; the state lives in memory):
  "Ações" is the stage chips and "O que você pode fazer" with each "Rolar"; "Mapa" is the map card (the preview, or the fog map, its caption and "Ver mapa", then "Procurar armadilhas" and the lights); "Imagens" is the thumbnails the master left, and its tab is not drawn without any.
  A group check that waits for the player lights "Ações" amber with "1" (the count is in words in the tab's name: "Ações, um teste em grupo espera você"), whichever tab is open.
  Under the card come what the table found (treasure, traps) and "Rolagens da mesa" folded.
  Without a scene open there are no tabs: the map is one row of 52 px, "Mapa · <nome>" with "Ver mapa" (the whole map), and under it, in this order: the line that says who moves the tokens, one row of two equal halves of 48 px, "Mover Duda" at the left and "Procurar armadilhas" at the right (each keeps its half when the other is absent), and the lights. With no token of the player's on the map there is no line and no "Mover", and the search is as wide as the card. And "Imagens que o mestre deixou (n)" is a fold of one row.
- **From 1024 px:** with an image shown or images left beside an open scene, a grid of two columns: the image (and the images left under it, filling the column) on the left, the scene on the right, equal in height; the map under both (its title "Mapa" with the map icon and, muted, "<nome> · mapa atual", and "Ver mapa" as a 44 px full-screen icon button at the right); the rail on the right with "Conversa" and "Ficha" (not while a combat is on screen: the combat keeps the whole width); "Rolagens da mesa" as a fold at the end.
  Without an image or images left the scene takes the whole column, and a page with neither shows the map under the scene as before.
  The map keeps its preview and "Ver mapa" on a computer.
  Between 768 and 1023 px it is one column, with the character's numbers under the scene.
- **"Ficha"** shows the numbers used in play and links to the rest; it is drawn once, where the width puts it. On a phone it is a panel of the session (a `section` named "Ficha", under the same bar, the pinned nav still at the bottom): the "Cena" is hidden but stays mounted, and the stream, the notices and the count on "Conversa" go on while it is open. From 1024 px it is the rail's second tab, mounted and `hidden` while "Conversa" is shown. It holds, top to bottom: the character's name and summary; the hit points in a card with a neutral border ("31 de 38 pontos de vida" on one line, a 4 px bar under it); three equal tiles with an icon each, "CA" (named "Classe de Armadura" for a screen reader), "PV temporários" and "Dados de vida" ("1 de 5 livres", with the sizes in words for a screen reader); the effects; the notice of a long rest (below); "Gastar dados de vida" (the player spends their dice during a session, so it stays); "Espaços de magia" with its icon (one row per level, "1º", the dots and "3 de 4 livres"); "Magias" with its icon (one line, "Nada sendo conjurado agora. Concentração: nenhuma.", then the full-width outlined "Conjurar fora do combate", then "Revivificar" and its words only when the sheet has the spell, then the cast going on, the spells that last and the log); the Bardic Inspiration block; the line "Durante a sessão, só o mestre muda esses números, fora os dados de vida que você gasta."; and "Abrir a ficha completa". No button in "Ficha" is filled.
  The sheet "Conjurar fora do combate" asks "Qual arma?" under "Quem você toca" for a spell cast on a weapon, with the footer line over its buttons ([combat.md](combat.md#rolling-and-results)).
- **The notice of a long rest** (`prepare-notice`): while the window to prepare spells is open, a neutral box in `role="status"` above "Gastar dados de vida": a moon, "**Descanso longo feito.** Você pode trocar as magias preparadas." and an outlined 44 px "Preparar magias", which opens the sheet. In a combat the box and the button are dashed and "Só fora do combate" is under them. After a save the box gives way to "Magias preparadas salvas.", which takes the focus. A save from another page closes it too. The compact numbers of the combat view do not draw it.
- **The rail** (`shared/session-rail`): an `aside` named "Conversa e ficha", `position: sticky` under the bars (124 px), as tall as the screen, each panel with its own scroll. Its tabs follow the ARIA tabs pattern (one tab stop, the arrow keys, Home and End); the unread count on "Conversa" is a 20 px pill in `--mr-accent` and is spoken in words in the tab's name ("Conversa, 3 mensagens novas"). The conversation keeps running while "Ficha" is shown, and its lines count as unread then. Inside the rail the conversation has no header of its own (the tab says it); its composer is the segmented "Como <personagem> | Fora do personagem", the message box (its label "Mensagem" only for a screen reader) and, under it, "Só o mestre lê" (a lock icon and its words, pressed when on) at the left and "Enviar" (a send icon) at the right; on a phone both are icon buttons.
- **Folds** (`shared/fold`): "Imagens que o mestre deixou (n)" (a fold on a phone, always open from 768 px) and "Rolagens da mesa" are bordered rows with a 48 px header button (`aria-expanded`) and the chevron at the right; open or folded lives in memory only. The master's page folds the same log to one line at the end of its "Cena" tab.
- **A scene the player may join** (`scene-player`, the card `sc--join`): a player outside a scene open to only some players reads no scene, and the page is as when none is open (the map row and the images fold; no tabs, no stage). When the master lets players join the page draws one card with the accent frame instead: the eyebrow "Há uma cena aberta", the scene's name as its title, "Você ainda não está nela. Entre para ver e participar." and the one filled button of the screen, "Entrar na cena" (full width, 48 px, off while the call is on its way). Nothing of the scene is on the screen before entering (RN-10). Entering replaces the card with the scene as any player's, under the eyebrow "Você entrou na cena", and moves focus to the title; a refusal (the switch went off) is a `role="alert"` in the card, and when the card goes away the live region says "A cena não está mais aberta para entrar.". The live region also says "Há uma cena aberta: <nome>. Você pode entrar." when the card comes and "Você entrou na cena: <nome>." when it gives way.
- **Not drawn yet:** the line "Nesta cena: você, Pensantus e Brisa": the server tells a player who is in a scene only about themselves (`OpenSceneInfo.audience` is the master's), so it waits for a change of the contract.

- **Who moves the tokens (B2, C9-01 to C9-03, `player-move`):** one line under the player's map, in the tab "Mapa" of the scene's card on a phone and under the map from 768 px, after a rule; on a phone with no scene open it is in the map's card of one row, with no rule, and its button shares the row with "Procurar armadilhas" (side by side they look alike and have one height, growing together when a long name breaks). With "Os jogadores movem os próprios personagens" off (the map's default) it is the lock and "O mestre move os tokens agora." with no control. On, it is "Arraste Duda no mapa ou use “Mover Duda”. Os outros ficam com o mestre." (on a phone, without the dragging: "Use “Mover Duda”…") and the outlined button "Mover Duda", for the player's own character only. The button opens the master's `token-move-panel` for that character: in the card from 768 px (the button is outlined there, because the filled one of the screen is "Enviar"; "Fechar" is a text action beside it), in a sheet on a phone (filled button, "Cancelar", the sheet's own title "Mover Duda"). "Quadrados por clique" from 768 px, "por toque" on a phone; the plan reads "Duda vai 4 quadrados para a direita · Distância: 6 m"; with no plan the grey box says "Escolha a direção". After a move: "Duda andou 2 (3 m)." in green, or amber "O movimento parou antes." with the reason, and "Duda andou 2 (3 m)." (with no reason when the server gave none). From 768 px the player's own token can be dragged, and only it; the map has no cover link then. When the master frees or locks the moving while the player looks, the line is a box of one line for 8 s, in a polite live region and with the focus where it was ("O mestre liberou: agora você move Duda." in green with the move icon, "O mestre voltou a mover os tokens." with the lock), and locking closes the panel or sheet without moving. A token the master hides or takes off the map closes the sheet the same way. When the sheet closes the focus goes back to "Mover Duda", or, with no button, to the card's heading (in the tab "Mapa", which has none, to the line, or, with no token of theirs left on the map, to the map's section); it is not moved when something else holds it, such as another sheet that took this one's place. There is no warning before sending a path across a marked square: only the result says it.

## The conversation of the scene

`pages/live-session/conversation` draws the table's chat (RN-36). `app-conversation` is a lazy part of the session page (an `@defer` block), so its code is not in the first download.
It draws what `ConversationState` holds; the server decides who may read a line, so the screen never filters or counts a line it was not sent, and the typing hint carries no text.

- **Placement:** the master's page outside a combat has the rail from 1024 px (below); a running combat draws the conversation in its own rail from 1024 px. The player's page outside a combat: from 1024 px the right column is the rail "Conversa · Ficha" (`shared/session-rail`, below), sticky under the bars with its own scroll; between 768 and 1023 px the conversation sits under the board. Otherwise the column is from 1600 px, 380 to 420 px beside the stage and map, with the header "Conversa" and "<n> na mesa", sticky while the board scrolls, and under the board below that. On a phone the pinned nav (above) opens it.
  On a phone (under 768 px) `app-session-tabs` is a three-part nav "Cena | Ficha | Conversa" ("Cena | Grupo | Conversa" for the master outside a combat): "Cena" is the page, "Ficha" opens the player's panel inside the session, and "Conversa" opens the full-screen view over the page (the page behind is `inert`).
  The unread count is a 20 px pill in `--mr-accent` on "Conversa", capped at "99+"; the button's name says it in words ("Conversa, 3 mensagens novas"). The full-screen view has a back arrow "Voltar à sessão" and the scene's name under the title ("Você é o mestre" for the master). The count is of lines that arrived while the conversation was not on screen (the phone's other tabs, or the browser tab hidden) and clears when it is shown.
  While the count is above 0 and the chat is closed a phone also draws one `mr-notice--neutral` row at the very top of the column, above the board: the message icon, "Conversa: 3 mensagens novas" ("1 mensagem nova") and "Abrir", all one 44 px button that opens the chat.
  The row is in the flow (never fixed or sticky, so it covers no icon) and is not drawn at 0, so the turn's actions stay right under the title in the normal case; with news they sit one row lower.
  It is not a live region: the open panel's log already announces each line once.
  The row goes when the count clears, and the tab keeps its pill.
  Tablet and desktop widths never draw it.
- **The feed** is an `ol` named "Mensagens da cena", not a live region. A separate visually hidden `role="log"` with `aria-live="polite"` announces lines that arrive at the end ("<label>. <text>"), never the history, older pages or the reader's own lines (a player's character line, the master's NPC line).
  The feed follows the newest line unless the reader scrolled up; a narration picture reserves its box from the image's width and height (no jump) and, when it finishes loading, the feed goes to the end again only if the reader was at the end; sending a line brings them back. "Carregar anteriores" (44 px) is the first item when there are older lines. Empty: "A conversa começa quando o mestre narrar a cena. Você pode escrever antes, se quiser." "O mestre está escrevendo…" is a `role="status"` under the feed. While reconnecting a warning notice says "Reconectando. As mensagens que chegaram enquanto isso aparecem assim que a conexão voltar."
- **Line looks** (`app-conversation-line`, worded by `viewLine`): narration in Alegreya 18/26 on the page ground (`--mr-ground`; on the phone's full-screen feed, which is itself the ground, a white card: `--mr-surface`, 1 px `--mr-line`, 10 px radius, 12 px padding) with the label "Narração" in `--mr-accent-text` and an optional picture above the text; an NPC's or another player's line with a 40 px round portrait (the initial when there is none) and the name in 13 px bold, the text in a bordered bubble (`--mr-line`); the reader's own line right-aligned in `--mr-accent-soft` with "<personagem> · você" for a player's character line, and, for the master, "Narração · você" and "<nome> · você" on the narration and the NPC lines they wrote (the table reads the narration on the page ground and the NPC line with its portrait); an out-of-character remark small and muted ("<nome> · fora do personagem", "Jogador removido"); a line for chosen readers with a dashed `--mr-accent` border and a lock icon ("Sussurro do mestre · só você lê" for a player, "Narração · só para Pensantus e Brisa" for the master).
  A line that did not go (`app-pending-line`) stays as sent, quieter while it goes, with a `--mr-danger-*` alert "Não foi enviada. <motivo>" and a 44 px "Tentar de novo" that reuses the same idempotency key.
- **Player composer** (`app-player-composer`): one compact switch (`app-segmented` with `appearance="track"`: a rounded `--mr-ground` track, options 36 px high, 40 px on a phone, the chosen one a raised bold chip) "Como <personagem> | Fora do personagem" (the first is disabled without a living character), the "Mensagem" box, a "Só o mestre lê" toggle (`aria-pressed`; from 768 px a 48 px button with the lock icon and its words, under the box at the left, with "Enviar" at the right; on a phone a 48 px lock icon button with a tooltip beside "Enviar"; the default is the whole table) and "Enviar" (the send icon).
  **Master composer** (`app-master-composer`): "Falar como" (an Angular Material select, 44 px, the arrow 12 px from the right edge, like the text on the left: "Narrador", then the NPCs, those on stage first and marked "· na cena"), "Para" (a 44 px button with the readers: "Todos" or their names), the message box with a dashed border while the readers are chosen, "Imagem da galeria" (the app's gallery picker; the picked image waits as a chip with a 44 px remove button) and "Enviar". Both keep the voice and the readers after a send.
  The message box (`app-composer-field`) has the visible label "Mensagem" (visually hidden on a phone), a counter "1.850 / 2.000" from 1,800 characters, and a refusal line (empty, over 2,000) that the box points to with `aria-describedby`. Ctrl+Enter sends. On a phone "Enviar" and "Imagem da galeria" are 48 px icon buttons whose words stay for screen readers.
- **Audience chooser** (`app-audience-chooser`): "Quem lê esta mensagem?" as a bottom sheet on a phone and a dialog from a tablet (`openSheet`). In the sheet the title is Alegreya 21/26 bold and there is no grab bar; the close button "Fechar" (44 px, with a tooltip) stays (`app-sheet-frame` options `handle` and `small`, off for every other sheet). Radios "Toda a mesa | Só algumas pessoas" (48 px rows, the chosen one with a 2 px accent border), a checkbox per player's character with class and race as small muted text, a `role="status"` line ("Pensantus e Brisa leem esta mensagem."), the note "Você sempre lê. Quem não for escolhido não vê a mensagem nem sabe que ela existe." and "Cancelar | Pronto". It opens with the current readers; "Cancelar" keeps them; "Pronto" is off (`aria-disabled`) while "Só algumas pessoas" has no one.
- **Listen button** (`app-listen-button`) on narrator and NPC lines, only when the server says the voice is on: "Ouvir", "Gerando a voz…" while the voice is made, "Parar" (pressed, `--mr-accent-soft`) while it plays, and a quiet status "A voz não carregou. Tente de novo." beside it. One line plays at a time, nothing plays by itself, and the voice stops when the panel leaves the screen.

## Rolls

- **Dice animation** (`shared/roll-overlay`, mounted once in the shell) plays when this screen rolls in the app: attacks, damage, scene checks, saving throws, initiative, grapples, reactions, hit dice and the like.
  It never plays for a physical die the player typed, for another person's roll arriving by stream (the free dice roller's table roll is the one exception, below), or outside play (editors, campaign pages).
  A word ("Passou", "Falhou") appears only where the same screen tells it to this viewer; the DC and the other side's result are never shown.
  It is a native popover (`popover="manual"`) so it lies above open sheets; the picture is `aria-hidden` and one polite sentence is read when the dice land; focus does not move.
- **The tray** (`RollTray`) is one `<canvas>`: a felt with a wooden rim, with the dice thrown in, seen from above.
  The dice roll for about 1.0 to 1.8 s (never past 3 s), bump into each other and the rim, and stop on the faces the server rolled, with their numbers within ±10° of upright.
  Each screen picks its own seed, so the same roll looks different on two screens; the result never differs.
  The d20 and the tens die of a d100 are garnet, every other die is paper; numbers are ink, or light on garnet.
  A d4 keeps its numbers at the corners and its result upright at the top corner; a d100 is two d10, labelled "dezenas" and "unidades".
  When the dice rest, the numbers on the sides fade and only the result stays strong.
  A d20 that advantage or disadvantage left out is drawn at half strength and labelled "descartado"; a critical glows gold with sparks and "Crítico!", a fumble darkens, shakes and says "Falha crítica".
  Meaning is always in words as well as colour.
- **Size:** on a phone the tray spans the overlay's content width (16 px gutters) with a height of 0.55 times its width; from a tablet up it is at most 520 × 280 px.
  The dice get smaller as there are more of them. At most 8 dice are drawn; the rest is a "+N" chip.
  The label, the line, the note and the outcome stay under the tray and appear when the dice have landed.
- **Closing:** a tap or Esc while the dice roll lands them at once; a second tap or Esc closes; the overlay closes by itself after 10 s at most; a new roll replaces the one in flight.
- **Sound:** off by default, and quiet when on.
  The "Som dos dados" button in the overlay (`aria-pressed`, 44 px) switches it on or off; the sound is synthesized, with nothing to load, and the browser starts it from that tap.
  It lasts for the open tab: the setting lives in memory (`DiceSoundSetting`), never in web storage or a cookie, so a reload starts silent.
- **Reduced motion** (`prefers-reduced-motion: reduce`, or a browser without `matchMedia`): nothing moves.
  The dice appear at rest, in rows, with their results, in a card that neither dims nor blocks the page, with "Som dos dados" and "Fechar" under the words; Esc and the 10 s close it too.
- **Colours** are the tray tokens ([tokens.md](tokens.md#dice-tray-tokens)); the canvas reads them from the page, and draws its numbers in the app's own Alegreya (never a font from a third party).
  The module (`shared/roll-overlay/tray`, plain TypeScript with no Angular) loads with the first roll, so the first screen does not carry it.
- **Natural 20 and natural 1:** a check, saving throw, contest, group check, scene roll or initiative whose counting d20 came up 20 or 1 carries a small `mr-tag` "20 natural" or "1 natural" next to its formula (`naturalMark`, `core/combat/natural-mark.ts`).
  It is information only: those rolls have no automatic success or failure on a natural die, so the tag never says "crítico" or changes a verdict. Attacks keep their "crítico" wording; an attack that misses on a natural 1 reads "Errou · 1 natural".
  A player sees it only on a roll whose face they already read.
- **What a use costs:** a choice that spends something says what, in words, beside the button, with what is left ("Gasta 1 ki · restam N"), never an armor class or an NPC's number (RN-20).

## The free dice roller

Any member of the table rolls any dice with the server's dice, outside every game rule (MR-052; [architecture](../architecture/play/free-dice-roller.md)).

- **"Dados" button** (`app-session-header`): in the session bar, for the master and the players, on a phone and on a desktop; it exists only on the live session, never on the "no session" screen.
  It is the outlined button with the `casino` icon.
  While a roll is on its way it reads "Rolando…", and while the stream reconnects it is off (`mr-button--off`, still focusable) and the notice under the bar says "Reconectando… Não dá para rolar sem conexão." (the button points at that line with `aria-describedby`).
- **Sheet and dialog** (`pages/live-session/free-dice`, opened by `openSheet`): a bottom sheet on a phone, a 440 px dialog from a tablet up, titled "Rolar dados".
  The form is "Atalhos (preenchem o formulário)" (1d20, 1d6, 2d6, 1d100, which keep the modifier), the die chips d4 to d100, "Quantidade (1 a 20)" and "Modificador (−20 a +20)" as typeable steppers ("Digite o número ou use os botões."), "Como rolar o d20" (Normal, Vantagem, Desvantagem) only while one d20 is chosen and otherwise the sentence "Vantagem e desvantagem valem para um d20 só.", and for the master "Quem vê" (Para a mesa, Só eu) with its sentence and a "Só eu" badge in the title bar.
  The footer holds the one filled button, "Rolar 2d6 + 3" ("para a mesa" or ", só eu" for the master, "com vantagem" in the formula, "Rolar no app" with the note "Esta é a rolagem do app." at a table of physical dice), and the notices: a refusal says "Não deu para rolar." with the wait ("Tente de novo em 3 segundos."), no connection says why.
  The roll goes to the server with a key per tap; a double tap rolls once.
- **Result card:** replaces the form: the total as the largest text, the formula with the sum ("1d20 + 5 = 25 · 20 natural", "· 1 natural", in words), one box per die (the d20 left out by advantage is dashed and says "descartado"; 20 dice wrap under the sum), and "Rolagem livre · para a mesa" or the "Só você" badge with "Só você viu esta rolagem. Nenhum jogador a recebeu.".
  "Mudar dados" goes back to the form with the same dice; "Rolar … de novo" is the filled button.
- **Last rolls:** "Suas últimas rolagens nesta sessão" (the caller's newest ten, "há 3 min", the "Só você" badge on the master's secret ones) with "Repetir 2d6 + 3", which rolls the same dice at once.
  It has its own loading, empty ("Você ainda não rolou nesta sessão. As rolagens aparecem aqui.") and failure ("Tentar de novo", the form still works) states.
- **What the table sees:** the dice overlay above, labelled "Brisa rolou", the dice, the total and "Rolagem livre · 2d6 + 3", for every screen except the roller's own (the roller reads the result card) and never for a secret roll, which no player's stream carries.
- **"Rolagens da mesa"** (`app-free-roll-log`): a small card under the board (under the stage, after the master's panels and the player's board, before the phone's section tabs), full width, so no existing screen's layout moves at any width.
  It lists the table's free rolls newest first ("**Rolagem livre · Brisa:** 2d6 + 3 = 11 (4, 4)"), the newest ten and "Mostrar as outras N", kept up to date by the stream; the master sees his own secret rolls in it with the "Só você" badge, a player never does.
  Empty: "Ninguém rolou dados nesta sessão ainda. As rolagens da mesa aparecem aqui."; failed: "Não deu para carregar o registro." with "Tentar de novo".

## Pending questions of the held rolls

A roll that waits for its roller's answer (the halfling's "Tirou 1: rolar de novo?", a Bardic Inspiration die) is also on the master's screen: the roller answers first, and after 10 seconds the master may answer for them.
The question is a `--warning` surface (`app-held-question`, `pages/live-session/held-questions`), never an `accent` frame: it is not on the players' screens.

- **In a combat** the question sits inside the row of the combatant who rolled (the `held` area of `order-list`), titled with the question alone ("Tirou 1: rolar de novo?"). The title row of the combat bar carries a chip "N perguntas pendentes" from 1024 px; a visually hidden polite status says the same count at every width.
- **The reroll rule's question** reads "Tor · Tirou 2: rolar de novo?" with "Tor responde primeiro. Você pode responder por Tor em 7 s." while the buttons wait, then "Tor não respondeu."; it has no "Digitar o resultado" and its footer says "O app rola o novo d20; não há resultado para digitar.". When the question goes away, a polite "Essa pergunta não vale mais." stays a few seconds.
- **Outside a combat** the "Perguntas pendentes" panel (`app-held-rolls-panel`) stands above the stage, under its title alone. The cards are titled "Brisa · Tirou 1: rolar de novo?" in two columns from 768 px. On a phone one card is open (the one the master can answer, else the first) and each other question is a 48 px row with `aria-expanded` ("Brisa · Tirou 1: rolar de novo? · você em 4 s") that opens it.
- **The card** reads: the icon (clock while the roller has the time, triangle after; a reroll rule's question keeps the clock), the title, the status at the right, what was rolled ("Ataque com arma contra Goblin chefe." or the kind of the roll), the rule ("Sortudo: Brisa pode rolar esse d20 de novo e ficar com o novo resultado."), the d20 in a 44 px chip with "d20 · bônus +5" (the die's question adds the total), and the answers: "Rolar de novo" / "Digitar o resultado" / "Ficar com o 1", or "Somar o d8 (Inspiração de Orla)" / "Digitar o resultado" / "Guardar o dado". The primary buttons are 44 px, 48 px on a phone.
- **States:** waiting ("Brisa responde primeiro · você em 7 s", buttons disabled), can answer ("Brisa não respondeu"), answering (`aria-busy`, "Rolando o d20 de novo…"), too early (the server refused: an alert "Ainda é a vez de Brisa responder." and the countdown resumes from when the roll was held), the roller answered first ("Brisa respondeu."), the master's own answer ("Você respondeu por Brisa: rolou de novo e tirou 14 (19 com o bônus)."), and another answer first ("Essa pergunta já foi respondida. O resultado está no registro do combate."). An ended question stays as a polite line for 6 s.
- **Announcing:** the status line is a `role="status"` whose words change only when the state changes; the seconds are `aria-hidden`, so a countdown is never read out second by second.
- **The roller** whose question is gone because the master answered reads "O mestre respondeu por você." in the notices of the combat (and in the Bardic block outside it), with "Entendi". A sheet that still shows the question (attack, spell, scene check, group check, effect save) drops it and says the same line, with no buttons. Their view has no result of the master's answer, so the line is the short one.

## Cutting Words outside a combat

A College of Lore bard may cut the check an NPC makes outside a combat (boards 591-01 to 591-08).
The master rolls it, the bards are asked one at a time, and the master's card follows.
Code: `core/npc-check` (the words and the state), `pages/live-session/npc-check` (the screens).
No text of this feature takes a gender from a creature's name: a name follows "de" ("Rolar Enganação de Capitão bandido", "Teste de Bartolo"), and a title names it alone ("Capitão bandido faz um teste").

- **The entry** is one name, "Teste de um NPC".
  It is a button in the head of "Ações e rolagens" beside "Teste em grupo", "Teste de Bartolo" in the "⋮" of a stage NPC (the sheet opens with that NPC chosen), and, with no scene open, a button beside "Pedir teste em grupo".
  While a combat is open the entry is the app's dashed button with "Há um combate aberto: os testes das criaturas são do combate." beside it.
- **The sheet "Teste de um NPC"** is a dialog from 768 px (two columns: "Quem rola" at the left, the check, the d20 and the box at the right) and a bottom sheet under it (one column).
  "Quem rola" has one heading and one radio group for each source: the stage ("Em cena"), the NPC tokens of the map ("No mapa") and the bestiary ("Do bestiário", with its search outside the group, which reads one SRD creature).
  Each row says "Os jogadores veem" or "Escondido dos jogadores", and "Sem bloco de estatísticas: rola com +0" for an NPC typed by hand.
  The select "Teste" shows each check with its bonus ("Enganação +4", "sem bônus"), under "Uma perícia ou uma habilidade de Capitão bandido, com o bônus que consta no teste."
  A creature with no number for the check says "Sem bônus para Persuasão: o d20 conta com +0 e você soma o bônus que achar justo." beside the select.
  "Como rolar o d20" is "Rolar no app" or "Digitar o d20" (1 to 20).
  The box "Os bardos veem a criatura e ela os ouve" shows only when the map cannot measure the creature (no token of it beside a bard's).
  When the map can, a quiet line says the app measures the 18 m and the sight.
  The box starts ticked, and unticked for a creature the master hid, with the line that ticked the bards read "uma criatura", without the name.
  The one filled button names the roll ("Rolar Enganação de Capitão bandido").
  With nothing chosen, or a d20 outside 1 to 20, it is the dashed one with the reason above it ("Escolha quem rola e o teste.", "O d20 vai de 1 a 20."), and "Rolando…" while the roll is on the way.
  A refusal stays in the sheet as an alert: "Um combate começou.", "Só numa sessão aberta.", "Não deu para rolar agora."
  Each says nothing was rolled.
- **The master's card** (`app-npc-check-card`) is under the head of "Ações e rolagens" (or with the entry when no scene is open), titled "Capitão bandido · Enganação".
  It shows the number in a box, how it came ("d20 (13) + 4 = 17"; after a cut "17 − 4 = 13, por enquanto"), "Só você vê", and one row for each bard asked in the party's order.
  The tags are "Esperando Brisa", "Na fila", "Cortou 4", "Deixou passar" and "Sem resposta".
  A question the server closed (the master went on, the creature's token was hidden after the roll, or the bard's player left the scene) reads "Sem resposta" with "d8 · a pergunta foi encerrada · nada gasto".
  Only the formula and its line are a polite live region; the number in the box is read once, as "Total 13".
  While a bard may still answer the card has "Continuar sem esperar" (it closes every open question and keeps the cuts); a skip that fails reads the card again.
  A settled card has the "X" that hides it on this device only: the hidden card is kept for the page, so a scene opening or closing does not bring it back, and a reload shows it again until the next check or the end of the session.
  The "X" sends the focus to the button "Teste de um NPC".
  A creature with no known bonus adds "Sem bônus: Bartolo não tem número para Persuasão. O d20 contou com +0: some o bônus que achar justo."
  A check nobody was asked about says "Ninguém foi perguntado" and why (no bard can cut, the creature cannot be charmed, its token is hidden, nobody sees it), from the master-only `nobody_reason`.
  The check is not in "Perguntas pendentes": the card is the only place.
- **The bard's question** (`app-npc-cut-sheet`) is an alert sheet that Esc and the backdrop do not close, opened over the board or an open puzzle.
  It reads "Capitão bandido faz um teste" (or "Uma criatura faz um teste"), "Palavras de Interrupção · fora de combate" and "Usar Palavras de Interrupção?"
  It has the chips "Gasta 1 Inspiração de Bardo", "Você tem 3" and "Não gasta reação", and the lines that the check, the total and the DC stay with the master and that the master may go on without the answer.
  It has no clock and never reads "Sem efeito".
  "Deixar passar" is the first focus.
  "Cortar" rolls the bard's own die in the app; at a table with physical dice the field "Número que saiu no seu d8 (1 a 8)" comes first and the button reads "Cortar com 4".
  After a cut the sheet reads "Palavras de Interrupção usadas", "Você cortou: −4", "Gastou 1 Inspiração de Bardo", "Restam 2" and "Voltar à cena".
  Letting it pass closes the sheet and leaves "Você deixou passar. Nada foi gasto." on the page for a moment.
  When the question is closed while the sheet is open (the master went on, the creature's token was hidden after the roll, the bard's player left the scene) the open sheet reads "A pergunta foi encerrada. Nada foi gasto." as an alert, with only "Fechar".
  An answer that arrives after that is refused: "A pergunta já foi encerrada. Nada foi gasto." when the server no longer has the question (not found, or no open session), and "Essa pergunta já foi respondida. Nada foi gasto." when this bard answered it already.
  A failure reads "Não deu para cortar agora. Nada foi gasto. Tente de novo."
  The content of the sheet is inside a polite live region, and when the phase changes the new primary button takes the focus.
  A different question that comes while a result is on screen or an answer is on its way waits for the sheet to close.
  RN-10: the bard never reads the creature's d20, bonus, total or DC, and no other player reads anything.


## Experience and level up

- **Who receives** (`xp-recipients`, `app-check-box`): one row per character with the name, a lower line and "+116 XP" or "Não recebe" in words (the empty box is never the only signal).
- **Split line** (`xp-split`): the big number and the written calculation; the polite live region only says "116 XP para cada.".
- **The two buttons** (`xp-actions`): two real buttons of the same size, 44 px side by side on desktop, 48 px stacked on a phone, the filled one first; while invalid the filled one is dashed with the reason above it, linked by `aria-describedby`.
- Dialogs ("Dar XP", "Registrar marco") use `sheet-frame` so the title and footer stay in reach at 320 × 568.

## Traps, treasure and rests

- **Trap card, treasure card, "Quem notaria"** (`app-trap-noticers`): the table shows the server's numbers (passive Perception, the dim-light deduction, where the character is, whether they notice); the browser neither sums nor compares.
- **Waiting damage:** an amber card in an `aria-live` region with a number field ("Mude o número se houver resistência: o app não calcula."), the HP before and after, "Aplicar N de dano" (the only filled button) and "Não aplicar", which asks in place. A damage that would kill outright carries the "Morte instantânea" mark above the buttons, as on the combat's damage card ([combat](combat.md#rolling-and-results)); it follows the typed number.
- **Rests** (`rest-card`): the master's "Descanso curto" / "Descanso longo" read the server's preview and open an `alertdialog`-style question in place that lists what comes back. A resource that gives back one use (`RestResourceBack.back`) reads "Kai +1 uso" instead of "3 de 3". Each on_event hook of the owner for that rest is one more line, "Ao terminar o descanso longo, Kai: Fôlego da Mesa entrou em ação: ganha 3 PV temporários." (`hookSentence`, `core/combat/hook-text.ts`); a heal from dice is marked "(em média)" because the preview shows the average and the rest rolls the dice. The line prints only the numbers the server sent (the master and the owner), never a computed one.
  A long rest reads the charges again before it asks, and the question has an "Amanhecer" check row, on by default, when an item waits for the dawn.
  The row lists each item with its dice, has an info button (44 px, `aria-expanded`) that explains the dawn in place, and says "As cargas do amanhecer ficam como estão: N itens esperam." when it is off.
  When the charges could not be read, or are still being read, the row stays on and says so instead of claiming that no item waits; the server then decides which items get their charges.
- **Treasure** (`pages/treasure`): generated by the server; "Pôr no mapa" asks for a hidden point; gold becomes XP only in a gold campaign.

## Puzzles

The player's and master's screens draw only what the server sends: no solution, minimum or victory maths in the browser.
`PuzzleHost` is the one place that knows which screen belongs to which kind and returns the move the server accepts.
The master's live view labels what only he knows with "Só você vê". The player's notice uses the session's burgundy frame and a 48 px "Abrir o quebra-cabeça"; the puzzle page opens inside the session page.

## Generated images

The "Gerar imagem" dialog (`shared/image-generate`) asks the server for an image, shows the result in the gallery (hidden, RN-10) and lets the master show or adjust it.
Each field states in one sentence what goes to Google and says not to write names of people; the SynthID watermark is stated once in the footer.
A generated image carries "Gerada por IA"; an adjusted one "Editada de Imagem 1".

## Campaign document and gallery

- **Gallery** (`pages/gallery`): cards with the thumbnail, name, size and where the image is used; deleting an image that is a map's background is refused by the server and the card names the maps. The filled button is "Enviar imagem", so the delete confirmation is outlined in `danger-ink`. The quota becomes a `--warning` notice from 90%.
  The image window is a native `<dialog>` with the app's only large shadow; an upload error notice uses the server's `reason`, never its message.
- **Campaign document** (`pages/campaign-document`): Markdown read and drawn by `app-markdown` (our parser, no `innerHTML`); `[text](map:<id>)` and `[text](character:<id>)` open windows; a deleted target becomes text; only `https://` links open in another tab. The editor keeps the draft in memory only and asks before leaving ("Sair sem salvar?" with its own words, through `shared/leave-question`; a reload or a closed tab gets the browser's own question).
