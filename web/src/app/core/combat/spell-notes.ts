const FLAMMABLE: readonly string[] = [
  'Objetos inflamáveis na área que ninguém veste nem carrega pegam fogo: o mestre aplica isso.',
];

/**
 * What a spell leaves to the table after the cast: the master applies what the app does not track.
 * Static Portuguese by spell key, worded as a condition.
 * A note never says what happened to a creature.
 */
export const SPELL_NOTES: Readonly<Record<string, readonly string[]>> = {
  'spell:disintegrate': [
    'Se uma criatura chegar a 0 PV por essa magia, ela vira pó: o mestre aplica isso.',
  ],
  'spell:flame-blade': [
    'Enquanto a magia durar, dá para atacar com a lâmina como uma ação, em cada turno seguinte.',
  ],
  'spell:eyebite': [
    'Quem falhar no teste de resistência dorme, entra em pânico ou passa mal, à escolha de quem conjura. Em cada turno seguinte, enquanto a magia durar, quem conjura pode usar uma ação para mirar outra criatura. O mestre aplica o efeito.',
  ],
  'spell:faithful-hound': [
    'No início de cada turno de quem conjura, enquanto a magia durar, o cão tenta morder uma criatura hostil a até 1,5 m dele (4d8 perfurante, se acertar). O mestre aplica a mordida.',
  ],
  'spell:gate': ['O portal, o plano e a criatura chamada pelo nome são do mestre.'],
  'spell:demiplane': ['A porta, a sala e o que fica nela são do mestre.'],
  'spell:heal': ['Também encerra doenças: o mestre aplica isso.'],
  'spell:blight': [
    'Uma planta que não é criatura, como uma árvore ou um arbusto, murcha e morre, sem teste de resistência: o mestre aplica isso.',
  ],
  'spell:vampiric-touch': [
    'Enquanto a magia durar, dá para repetir o ataque como uma ação, em cada turno seguinte.',
  ],
  'spell:guiding-bolt': [
    'Se acertar, a próxima jogada de ataque contra o alvo tem vantagem, até o fim do próximo turno de quem conjurou.',
  ],
  'spell:ray-of-enfeeblement': [
    'Enquanto a magia durar, o alvo causa só metade do dano com ataques de arma que usam Força: o mestre aplica isso.',
  ],
  'spell:burning-hands': FLAMMABLE,
  'spell:fireball': FLAMMABLE,
  'spell:lightning-bolt': FLAMMABLE,
  'spell:delayed-blast-fireball': [
    'O fogo causa dano aos objetos na área, e os inflamáveis que ninguém veste nem carrega pegam fogo: o mestre aplica isso.',
  ],
  'spell:thunderwave': [
    'Objetos soltos completamente dentro da área são empurrados 3 m, e o estrondo se ouve a até 90 m: o mestre aplica isso.',
  ],
  'spell:shatter': [
    'Uma criatura feita de material inorgânico, como pedra, cristal ou metal, tem desvantagem no teste de resistência.',
    'Um objeto não mágico na área que ninguém veste nem carrega também sofre o dano: o mestre aplica isso.',
  ],
  'spell:fear': [
    'Quem falhar larga o que estiver segurando e, em cada turno, usa a ação de Disparada para fugir de quem conjurou pelo caminho mais seguro, a menos que não haja para onde ir: o mestre aplica isso.',
  ],
  'spell:slow': [
    'Quem falhar usa, em cada turno, uma ação ou uma ação bônus, nunca as duas, e faz no máximo um ataque: o mestre aplica isso.',
    'Se essa criatura conjurar uma magia de 1 ação, role 1d20: com 11 ou mais, a magia só acontece no turno seguinte dela, que gasta a ação para completá-la; se não puder, a magia se perde.',
  ],
  'spell:hypnotic-pattern': [
    'Só afeta quem vê o padrão.',
    'Outra criatura pode usar a ação para sacudir quem falhou e acabar com o efeito nela: o mestre aplica isso.',
  ],
  'spell:heat-metal': [
    'Quem segura ou veste o objeto e sofre o dano faz um teste de resistência de Constituição para não o largar. Se não largar, tem desvantagem em jogadas de ataque e testes de habilidade até o início do próximo turno de quem conjurou.',
    'Enquanto a magia durar, quem conjurou pode usar uma ação bônus, em cada turno seguinte, para causar o dano de novo.',
  ],
  'spell:call-lightning': [
    'A nuvem tem 3 m de altura e 18 m de raio, 30 m acima de quem conjurou. A magia falha onde ela não cabe, como numa sala; uma grande caverna serve: o mestre aplica isso.',
    'Enquanto a magia durar, quem conjurou pode usar uma ação, em cada turno seguinte, para chamar outro raio, sem gastar outro espaço.',
    'Se já houver uma tempestade ao ar livre, o dano aumenta 1d10: o mestre aplica isso.',
  ],
  'spell:enthrall': [
    'Quem não pode ser enfeitiçado passa no teste de resistência. Quem está lutando contra quem conjurou ou os aliados dele tem vantagem.',
    'Quem falhar tem desvantagem em testes de Sabedoria (Percepção) para notar qualquer criatura que não seja quem conjurou, por até 1 minuto ou até não poder mais ouvir essa pessoa. A magia acaba se quem conjurou ficar Incapacitado ou não puder falar: o mestre aplica isso.',
  ],
  'spell:suggestion': [
    'Quem não pode ser enfeitiçado não é afetado.',
    'Quem falhar segue a sugestão por até 8 horas, enquanto durar a concentração. Se quem conjurou ou um aliado dele ferir o alvo, a magia acaba: o mestre aplica isso.',
  ],
  'spell:gust-of-wind': [
    'Quem falhar no teste de resistência de Força é empurrado 4,5 m para longe de quem conjurou, na direção da linha. Quem começa o turno na linha faz o teste.',
    'Aproximar-se de quem conjurou dentro da linha custa o dobro do deslocamento, e o vento dispersa gases e apaga chamas desprotegidas. Quem conjurou pode mudar a direção com uma ação bônus em cada turno: o mestre aplica isso.',
  ],
  'spell:wind-wall': [
    'A muralha impede a passagem de névoa, fumaça e gases, de criaturas em forma gasosa, de criaturas e objetos voadores Pequenos ou menores e de projéteis comuns, como flechas: o mestre aplica isso.',
  ],
};

/**
 * What a spell that keeps an area leaves to the master, for a cast that laid no zone (a fight with no map, a cast on a
 * map that chose no point, a cast outside a fight). A cast that laid one says it on the zone's card (`CALL_WORDS`).
 */
export const ZONE_SPELL_NOTES: Readonly<Record<string, readonly string[]>> = {
  'spell:darkness': [
    'A luz de uma magia de nível 2 ou menor que toque a Escuridão é dissipada: o mestre aplica isso.',
  ],
  'spell:fog-cloud': ['Um vento forte dispersa a Névoa em 1 rodada: o mestre aplica isso.'],
  'spell:stinking-cloud': [
    'Quem não precisa respirar passa no teste de resistência sem rolar: o mestre aplica isso.',
  ],
  'spell:moonbeam': [
    'Um metamorfo faz o teste de resistência com desvantagem e, se falhar, volta à forma original e não muda de forma até sair da luz. O cilindro fica em penumbra: o mestre aplica isso.',
  ],
  'spell:web': [
    'Cada 1,5 m de teia exposto ao fogo queima em 1 rodada (2d4 de fogo a quem começa o turno nele), e a teia sem apoio desaba no início do próximo turno de quem conjurou: o mestre aplica isso.',
  ],
};

/** The notes of a spell, empty for one that has none. `cast` says what became of the cast. */
export function spellNotes(
  key: string,
  cast: { zoneLaid?: boolean; failed?: boolean } = {},
): readonly string[] {
  const zone = cast.zoneLaid || cast.failed ? [] : (ZONE_SPELL_NOTES[key] ?? []);
  return [...(SPELL_NOTES[key] ?? []), ...zone];
}
