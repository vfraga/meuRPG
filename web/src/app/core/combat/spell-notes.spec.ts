import { SPELL_NOTES, spellNotes, ZONE_SPELL_NOTES } from './spell-notes';
import { CALL_WORDS } from './zones';

describe('the notes of a spell', () => {
  it('has the notes the master applies, for each spell that needs them', () => {
    expect(Object.keys(SPELL_NOTES).sort()).toEqual([
      'spell:blight',
      'spell:burning-hands',
      'spell:call-lightning',
      'spell:delayed-blast-fireball',
      'spell:demiplane',
      'spell:disintegrate',
      'spell:enthrall',
      'spell:eyebite',
      'spell:faithful-hound',
      'spell:fear',
      'spell:fireball',
      'spell:flame-blade',
      'spell:gate',
      'spell:guiding-bolt',
      'spell:gust-of-wind',
      'spell:heal',
      'spell:heat-metal',
      'spell:hypnotic-pattern',
      'spell:lightning-bolt',
      'spell:ray-of-enfeeblement',
      'spell:shatter',
      'spell:slow',
      'spell:suggestion',
      'spell:thunderwave',
      'spell:vampiric-touch',
      'spell:wind-wall',
    ]);
  });

  it('words Disintegrate as a condition, never as an outcome', () => {
    expect(spellNotes('spell:disintegrate')).toEqual([
      'Se uma criatura chegar a 0 PV por essa magia, ela vira pó: o mestre aplica isso.',
    ]);
  });

  it('says the later attacks of Flame Blade and Vampiric Touch are an action while the spell lasts', () => {
    expect(spellNotes('spell:flame-blade')[0]).toMatch(/enquanto a magia durar.*como uma ação/i);
    expect(spellNotes('spell:vampiric-touch')[0]).toMatch(/enquanto a magia durar.*como uma ação/i);
  });

  it('says what a failed save of Eyebite does, and the retarget, and leaves it to the master', () => {
    expect(spellNotes('spell:eyebite')).toEqual([
      'Quem falhar no teste de resistência dorme, entra em pânico ou passa mal, à escolha de quem conjura. Em cada turno seguinte, enquanto a magia durar, quem conjura pode usar uma ação para mirar outra criatura. O mestre aplica o efeito.',
    ]);
  });

  it('says when the Faithful Hound bites, what it reaches and how hard', () => {
    expect(spellNotes('spell:faithful-hound')).toEqual([
      'No início de cada turno de quem conjura, enquanto a magia durar, o cão tenta morder uma criatura hostil a até 1,5 m dele (4d8 perfurante, se acertar). O mestre aplica a mordida.',
    ]);
  });

  it('says what Gate and Demiplane leave to the master', () => {
    expect(spellNotes('spell:gate')).toEqual([
      'O portal, o plano e a criatura chamada pelo nome são do mestre.',
    ]);
    expect(spellNotes('spell:demiplane')).toEqual([
      'A porta, a sala e o que fica nela são do mestre.',
    ]);
  });

  it('says Heal also ends diseases and leaves it to the master', () => {
    expect(spellNotes('spell:heal')).toEqual(['Também encerra doenças: o mestre aplica isso.']);
  });

  it('says Blight kills a plant that is not a creature with no save and leaves it to the master', () => {
    expect(spellNotes('spell:blight')).toEqual([
      'Uma planta que não é criatura, como uma árvore ou um arbusto, murcha e morre, sem teste de resistência: o mestre aplica isso.',
    ]);
  });

  it.each([
    [
      'guiding-bolt',
      [
        'Se acertar, a próxima jogada de ataque contra o alvo tem vantagem, até o fim do próximo turno de quem conjurou.',
      ],
    ],
    [
      'ray-of-enfeeblement',
      [
        'Enquanto a magia durar, o alvo causa só metade do dano com ataques de arma que usam Força: o mestre aplica isso.',
      ],
    ],
    ...['burning-hands', 'fireball', 'lightning-bolt'].map((k) => [
      k,
      [
        'Objetos inflamáveis na área que ninguém veste nem carrega pegam fogo: o mestre aplica isso.',
      ],
    ]),
    [
      'delayed-blast-fireball',
      [
        'O fogo causa dano aos objetos na área, e os inflamáveis que ninguém veste nem carrega pegam fogo: o mestre aplica isso.',
      ],
    ],
    [
      'thunderwave',
      [
        'Objetos soltos completamente dentro da área são empurrados 3 m, e o estrondo se ouve a até 90 m: o mestre aplica isso.',
      ],
    ],
    [
      'shatter',
      [
        'Uma criatura feita de material inorgânico, como pedra, cristal ou metal, tem desvantagem no teste de resistência.',
        'Um objeto não mágico na área que ninguém veste nem carrega também sofre o dano: o mestre aplica isso.',
      ],
    ],
    [
      'fear',
      [
        'Quem falhar larga o que estiver segurando e, em cada turno, usa a ação de Disparada para fugir de quem conjurou pelo caminho mais seguro, a menos que não haja para onde ir: o mestre aplica isso.',
      ],
    ],
    [
      'slow',
      [
        'Quem falhar usa, em cada turno, uma ação ou uma ação bônus, nunca as duas, e faz no máximo um ataque: o mestre aplica isso.',
        'Se essa criatura conjurar uma magia de 1 ação, role 1d20: com 11 ou mais, a magia só acontece no turno seguinte dela, que gasta a ação para completá-la; se não puder, a magia se perde.',
      ],
    ],
    [
      'hypnotic-pattern',
      [
        'Só afeta quem vê o padrão.',
        'Outra criatura pode usar a ação para sacudir quem falhou e acabar com o efeito nela: o mestre aplica isso.',
      ],
    ],
    [
      'heat-metal',
      [
        'Quem segura ou veste o objeto e sofre o dano faz um teste de resistência de Constituição para não o largar. Se não largar, tem desvantagem em jogadas de ataque e testes de habilidade até o início do próximo turno de quem conjurou.',
        'Enquanto a magia durar, quem conjurou pode usar uma ação bônus, em cada turno seguinte, para causar o dano de novo.',
      ],
    ],
    [
      'call-lightning',
      [
        'A nuvem tem 3 m de altura e 18 m de raio, 30 m acima de quem conjurou. A magia falha onde ela não cabe, como numa sala; uma grande caverna serve: o mestre aplica isso.',
        'Enquanto a magia durar, quem conjurou pode usar uma ação, em cada turno seguinte, para chamar outro raio, sem gastar outro espaço.',
        'Se já houver uma tempestade ao ar livre, o dano aumenta 1d10: o mestre aplica isso.',
      ],
    ],
    [
      'enthrall',
      [
        'Quem não pode ser enfeitiçado passa no teste de resistência. Quem está lutando contra quem conjurou ou os aliados dele tem vantagem.',
        'Quem falhar tem desvantagem em testes de Sabedoria (Percepção) para notar qualquer criatura que não seja quem conjurou, por até 1 minuto ou até não poder mais ouvir essa pessoa. A magia acaba se quem conjurou ficar Incapacitado ou não puder falar: o mestre aplica isso.',
      ],
    ],
    [
      'suggestion',
      [
        'Quem não pode ser enfeitiçado não é afetado.',
        'Quem falhar segue a sugestão por até 8 horas, enquanto durar a concentração. Se quem conjurou ou um aliado dele ferir o alvo, a magia acaba: o mestre aplica isso.',
      ],
    ],
    [
      'gust-of-wind',
      [
        'Quem falhar no teste de resistência de Força é empurrado 4,5 m para longe de quem conjurou, na direção da linha. Quem começa o turno na linha faz o teste.',
        'Aproximar-se de quem conjurou dentro da linha custa o dobro do deslocamento, e o vento dispersa gases e apaga chamas desprotegidas. Quem conjurou pode mudar a direção com uma ação bônus em cada turno: o mestre aplica isso.',
      ],
    ],
    [
      'wind-wall',
      [
        'A muralha impede a passagem de névoa, fumaça e gases, de criaturas em forma gasosa, de criaturas e objetos voadores Pequenos ou menores e de projéteis comuns, como flechas: o mestre aplica isso.',
      ],
    ],
  ] as [string, string[]][])('words %s exactly', (key, words) => {
    expect(spellNotes(`spell:${key}`)).toEqual(words);
  });

  it('has none for the spells whose effect card says it', () => {
    for (const k of [
      'blindness-deafness',
      'charm-person',
      'animal-friendship',
      'pass-without-trace',
      'sleep',
      'color-spray',
    ]) {
      expect(spellNotes(`spell:${k}`)).toEqual([]);
    }
  });

  it('has nothing for another spell, and no gendered word or foot in any note', () => {
    expect(spellNotes('spell:shield')).toEqual([]);
    for (const n of Object.values(SPELL_NOTES).flat()) {
      expect(n).not.toMatch(/\b(ft|pés?)\b|\b(concentrad|cansad)[oa]\b/);
    }
  });
});

describe('the notes of a spell that lays a zone', () => {
  const words: [string, string][] = [
    [
      'spell:darkness',
      'A luz de uma magia de nível 2 ou menor que toque a Escuridão é dissipada: o mestre aplica isso.',
    ],
    ['spell:fog-cloud', 'Um vento forte dispersa a Névoa em 1 rodada: o mestre aplica isso.'],
    [
      'spell:stinking-cloud',
      'Quem não precisa respirar passa no teste de resistência sem rolar: o mestre aplica isso.',
    ],
    [
      'spell:moonbeam',
      'Um metamorfo faz o teste de resistência com desvantagem e, se falhar, volta à forma original e não muda de forma até sair da luz. O cilindro fica em penumbra: o mestre aplica isso.',
    ],
    [
      'spell:web',
      'Cada 1,5 m de teia exposto ao fogo queima em 1 rodada (2d4 de fogo a quem começa o turno nele), e a teia sem apoio desaba no início do próximo turno de quem conjurou: o mestre aplica isso.',
    ],
  ];

  it.each(words)('says %s when the cast laid no zone', (key, note) => {
    expect(spellNotes(key)).toEqual([note]);
    expect(spellNotes(key, { zoneLaid: false, failed: false })).toEqual([note]);
  });

  it.each(words)('says nothing of %s when the zone card says it, or the cast failed', (key) => {
    expect(spellNotes(key, { zoneLaid: true })).toEqual([]);
    expect(spellNotes(key, { failed: true })).toEqual([]);
  });

  it('keeps the notes of another spell whatever the cast laid', () => {
    expect(spellNotes('spell:heal', { zoneLaid: true })).toEqual(spellNotes('spell:heal'));
  });

  it("has the note of the spell of every call of the master's zone card, and no other", () => {
    const spellOfCall: Record<string, string> = {
      master_light: 'spell:darkness',
      master_wind: 'spell:fog-cloud',
      master_breath: 'spell:stinking-cloud',
      master_moonlight: 'spell:moonbeam',
      master_webs: 'spell:web',
    };
    expect(Object.keys(CALL_WORDS).sort()).toEqual(Object.keys(spellOfCall).sort());
    expect(Object.keys(ZONE_SPELL_NOTES).sort()).toEqual(Object.values(spellOfCall).sort());
  });
});
