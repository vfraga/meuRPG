import { TestBed } from '@angular/core/testing';

import { CuttingWordsAsk } from '../../../gen/meurpg/characters/v1/characters_pb';
import { CONNECT_TRANSPORT } from '../connect/transport';
import {
  CuttingWordsClient,
  askLabel,
  cuttingWordsSentence,
  masterChangedNote,
} from './cutting-words';

describe('cuttingWordsSentence', () => {
  it('words each setting', () => {
    expect(cuttingWordsSentence(CuttingWordsAsk.ALL, false)).toBe(
      'Pergunta em ataques, testes e dano',
    );
    expect(cuttingWordsSentence(CuttingWordsAsk.ONLY_ATTACKS, false)).toBe(
      'Pergunta só em ataques',
    );
    expect(cuttingWordsSentence(CuttingWordsAsk.NEVER, false)).toBe('Não pergunta');
  });

  it('reads the unspecified ask as "Só em ataques"', () => {
    expect(cuttingWordsSentence(CuttingWordsAsk.UNSPECIFIED, false)).toBe('Pergunta só em ataques');
    expect(askLabel(CuttingWordsAsk.UNSPECIFIED)).toBe('Só em ataques');
  });

  it('adds the allies, never after "Não pergunta"', () => {
    expect(cuttingWordsSentence(CuttingWordsAsk.ALL, true)).toBe(
      'Pergunta em ataques, testes e dano · aliados também',
    );
    expect(cuttingWordsSentence(CuttingWordsAsk.UNSPECIFIED, true)).toBe(
      'Pergunta só em ataques · aliados também',
    );
    expect(cuttingWordsSentence(CuttingWordsAsk.NEVER, true)).toBe('Não pergunta');
  });

  it('has the labels of the three values', () => {
    expect(
      [CuttingWordsAsk.ALL, CuttingWordsAsk.ONLY_ATTACKS, CuttingWordsAsk.NEVER].map(askLabel),
    ).toEqual(['Em ataques, testes e dano', 'Só em ataques', 'Nunca']);
  });

  it("says the master's change with the sentence in lower case", () => {
    expect(masterChangedNote(CuttingWordsAsk.ONLY_ATTACKS, true)).toBe(
      'O mestre mudou Palavras de Interrupção: pergunta só em ataques, aliados também.',
    );
  });
});

describe('CuttingWordsClient', () => {
  function clientWith(setCuttingWords: ReturnType<typeof vi.fn>): CuttingWordsClient {
    TestBed.configureTestingModule({
      providers: [CuttingWordsClient, { provide: CONNECT_TRANSPORT, useValue: {} }],
    });
    const client = TestBed.inject(CuttingWordsClient);
    (client as unknown as { characters: unknown }).characters = { setCuttingWords };
    return client;
  }

  it('sends only what changed', async () => {
    const call = vi.fn().mockResolvedValue({});
    const client = clientWith(call);
    await client.set('c', 'ch', { ask: CuttingWordsAsk.NEVER });
    await client.set('c', 'ch', { allies: false });
    expect(call.mock.calls[0][0]).toEqual({
      campaignId: 'c',
      characterId: 'ch',
      ask: CuttingWordsAsk.NEVER,
    });
    expect(call.mock.calls[1][0]).toEqual({ campaignId: 'c', characterId: 'ch', allies: false });
    expect('allies' in call.mock.calls[0][0]).toBe(false);
  });
});
