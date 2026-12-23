import { instantDeathMark } from './instant-death';

describe('instantDeathMark', () => {
  const death = { fromAmount: 19, hitPointsMax: 15 };

  it('says what is left once the amount reaches the one that kills outright', () => {
    expect(instantDeathMark(death, 20)).toEqual({ left: 16, max: 15 });
    expect(instantDeathMark(death, 19)).toEqual({ left: 15, max: 15 });
  });

  it('is nothing under that amount, or when the server sent no mark', () => {
    expect(instantDeathMark(death, 18)).toBeNull();
    expect(instantDeathMark(undefined, 500)).toBeNull();
  });
});
