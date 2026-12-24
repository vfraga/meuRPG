import {
  aidBar,
  aidLabel,
  aidRowLabel,
  aidTag,
  aidTagForMaster,
  armorClassNow,
  armorClassText,
  combatantArmorClass,
  endAidText,
  sheetMaximum,
  shieldEndedForMaster,
  shieldEndedParts,
  shieldEndedSentence,
  shieldLabelForMaster,
  shieldLabelForOwner,
  shieldShownBonus,
  shieldSum,
  vitalsSpeech,
} from './combat-effects';
import { combatant } from './combat-testing';

describe('the Escudo Arcano and Ajuda in words (PM-03a)', () => {
  it('sums the shield into the armor class and writes the small sum', () => {
    expect(armorClassNow(13, 5)).toBe(18);
    expect(armorClassNow(13, 0)).toBe(13);
    expect(shieldSum(13, 5)).toBe('13 + 5');
  });

  it('labels the shield for its owner and for the master', () => {
    expect(shieldLabelForOwner(5, true)).toBe('Escudo Arcano +5 até a sua vez');
    expect(shieldLabelForMaster(5, true)).toBe('Escudo Arcano +5 até a vez dele');
  });

  it('reads a negative bonus with a minus, and only the Escudo Arcano by its name', () => {
    expect(armorClassNow(15, -2)).toBe(13);
    expect(shieldSum(15, -2)).toBe('15 − 2');
    expect(shieldLabelForOwner(-2, false)).toBe('CA −2');
    expect(shieldLabelForMaster(2, false)).toBe('CA +2');
    // Under the Escudo and another effect the sum is not the Escudo's own bonus.
    expect(shieldLabelForOwner(7, true)).toBe('CA +7');
    // A +5 with no Shield reaction spent is not the Escudo either.
    expect(shieldLabelForOwner(5, false)).toBe('CA +5');
  });

  it('says the shield ended, with the armor class that came back', () => {
    expect(shieldEndedSentence(13)).toBe('O Escudo Arcano acabou. A sua CA voltou a 13.');
    expect(shieldEndedParts(13)).toEqual({
      lead: 'O Escudo Arcano acabou.',
      rest: 'A sua CA voltou a 13.',
    });
    expect(shieldEndedSentence(null)).toBe('O Escudo Arcano acabou.');
    expect(shieldEndedForMaster('Pensantus')).toBe('O Escudo Arcano de Pensantus acabou');
  });

  it('labels Ajuda with the bonus the server sent: +5, and +10 for a third-level slot', () => {
    expect(aidTag(5)).toBe('+5 de Ajuda');
    expect(aidTag(10)).toBe('+10 de Ajuda');
    expect(aidTagForMaster(5)).toBe('+5 Ajuda');
    expect(aidRowLabel(5)).toBe('Ajuda +5 PV');
    expect(aidLabel(10)).toBe('Ajuda: +10 nos PV até o mestre encerrar ou um descanso longo');
  });

  it('reads the hit points for a screen reader, with Ajuda only under it', () => {
    expect(vitalsSpeech(43, 43, 5)).toBe('Pontos de vida: 43 de 43, 5 de Ajuda');
    expect(vitalsSpeech(30, 30, 0)).toBe('Pontos de vida: 30 de 30');
  });

  it("splits the bar into the sheet's own part and the striped part of Ajuda", () => {
    expect(aidBar(43, 43, 5).solid).toBeCloseTo((38 / 43) * 100);
    expect(aidBar(43, 43, 5).striped).toBeCloseTo((5 / 43) * 100);
    expect(aidBar(31, 43, 5)).toEqual({ solid: (31 / 43) * 100, striped: 0 });
    expect(aidBar(40, 43, 5).striped).toBeCloseTo((2 / 43) * 100);
    expect(aidBar(0, 0, 0)).toEqual({ solid: 0, striped: 0 });
  });

  it('writes the question of ending Ajuda: the cut when it is above the new maximum, the stay when it is not', () => {
    expect(sheetMaximum(43, 5)).toBe(38);
    expect(endAidText(43, 43, 5)).toBe(
      'O máximo de PV volta a 38. Os PV atuais passam de 43 para 38: o que passa do novo máximo se perde, e isto não se desfaz.',
    );
    expect(endAidText(31, 43, 5)).toBe(
      'O máximo de PV volta a 38. Os PV atuais ficam em 31: só o máximo cai, e isto não se desfaz.',
    );
    expect(endAidText(40, 45, 5)).toContain('Os PV atuais ficam em 40');
  });
});

describe('the armor class under a floor (Pele de Árvore)', () => {
  it('is the larger of the floor and the armor class with the bonus, never the floor plus the bonus', () => {
    expect(armorClassNow(10, 0, 16)).toBe(16);
    expect(armorClassNow(10, 5, 16)).toBe(16);
    expect(armorClassNow(14, 5, 16)).toBe(19);
    expect(armorClassNow(18, 0, 16)).toBe(18);
  });

  it('writes the sum only when the sum is above the floor', () => {
    expect(armorClassText(10, 5, 16)).toBe('16');
    expect(armorClassText(11, 5, 16)).toBe('16');
    expect(armorClassText(14, 5, 16)).toBe('14 + 5');
    expect(armorClassText(13, 5)).toBe('13 + 5');
    expect(armorClassText(13, 0)).toBe('13');
    expect(armorClassText(15, -2)).toBe('15 − 2');
    expect(armorClassText(15, -2, 16)).toBe('16');
    expect(shieldShownBonus(10, 5, 16)).toBe(0);
    expect(shieldShownBonus(14, 5, 16)).toBe(5);
    expect(shieldShownBonus(13, -1)).toBe(-1);
  });

  it("reads a combatant's own numbers, and nothing for one with no armor class", () => {
    expect(
      combatantArmorClass(
        combatant({ id: 'a', label: 'A', armorClass: 10, armorClassBonus: 5, armorClassMin: 16 }),
      ),
    ).toBe(16);
    expect(combatantArmorClass(combatant({ id: 'b', label: 'B' }))).toBeUndefined();
  });
});
