import { create } from '@bufbuild/protobuf';

import { DuplicateRollSchema } from '../../../gen/meurpg/play/v1/combat_rolls_pb';
import {
  afterText,
  dieLead,
  duplicateField,
  duplicatesCountText,
  isDuplicatesLabel,
  noticeLead,
  noticeRest,
  rayDieText,
  rayResultText,
  struckText,
} from './duplicates';

const roll = (over: object) => create(DuplicateRollSchema, over);

describe('the words of Reflexos', () => {
  it('counts the duplicates', () => {
    expect([3, 2, 1].map(duplicatesCountText)).toEqual(['3 reflexos', '2 reflexos', '1 reflexo']);
    expect(isDuplicatesLabel('2 reflexos')).toBe(true);
    expect(isDuplicatesLabel('1 reflexo')).toBe(true);
    expect(isDuplicatesLabel('Paralisado')).toBe(false);
  });

  it('says the notice with the server numbers', () => {
    expect(noticeLead('Arquimago', 2)).toBe('Arquimago tem 2 reflexos.');
    expect(noticeRest(8)).toBe(
      'O d20 dos reflexos vem antes do ataque: com 8 ou mais, o ataque vai num reflexo.',
    );
  });

  it('says where the attack went, and the die only when it is readable', () => {
    expect(dieLead(14)).toBe('d20 dos reflexos: 14.');
    expect(dieLead(0)).toBe('');
    expect(struckText(true)).toBe('O ataque foi num reflexo.');
    expect(struckText(false)).toBe('O ataque foi no alvo.');
  });

  it('says what became of the duplicates', () => {
    expect(afterText(roll({ struck: true, destroyed: true, left: 2 }))).toBe(
      'O reflexo se desfez. Restam 2.',
    );
    expect(afterText(roll({ struck: true, destroyed: true, left: 1 }))).toBe(
      'O reflexo se desfez. Resta 1.',
    );
    expect(afterText(roll({ struck: true, destroyed: true, left: 0 }))).toBe(
      'Era o último reflexo: a magia acabou.',
    );
    expect(afterText(roll({ struck: true, left: 2 }))).toBe('Nenhum reflexo se desfez. Restam 2.');
    expect(afterText(roll({ struck: false, left: 2 }))).toBe('');
  });

  it('writes the two lines of a ray', () => {
    expect(rayDieText(roll({ face: 14, struck: true }))).toBe(
      'd20 dos reflexos: 14, foi num reflexo',
    );
    expect(rayDieText(roll({ face: 3 }))).toBe('d20 dos reflexos: 3, foi no alvo');
    expect(rayResultText('15 + 7 = 22', roll({ struck: true, destroyed: true }), 'errou')).toBe(
      '15 + 7 = 22 · acertou o reflexo, que se desfez',
    );
    expect(rayResultText('4 + 7 = 11', roll({ struck: true }), 'errou')).toBe('4 + 7 = 11 · errou');
  });

  it('asks for the die before the attack d20s', () => {
    expect(duplicateField(false).hint).toBe('Role este d20 antes do d20 do ataque.');
    expect(duplicateField(true).hint).toBe('Role este d20 antes dos d20 do ataque.');
    expect(duplicateField(false)).toMatchObject({ label: 'd20 dos reflexos', faces: 20 });
  });
});
