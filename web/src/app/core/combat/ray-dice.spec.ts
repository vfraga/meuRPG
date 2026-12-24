import { signal } from '@angular/core';
import { Code, ConnectError } from '@connectrpc/connect';

import { RayDiceState, rayDiceRefusal } from './ray-dice';

/** The server's words (`d20With`, backend/internal/play/combat_advantage.go). */
const refusal = (ray: number, n: number) =>
  new ConnectError(
    `ray_rolls[${ray}]: the roll takes ${n} d20: type ${n} face(s) in d20_faces`,
    Code.InvalidArgument,
  );

describe('rayDiceRefusal', () => {
  it('reads the ray and the d20 it takes, and nothing from another message', () => {
    expect(rayDiceRefusal(refusal(1, 1).rawMessage)).toEqual({ ray: 1, count: 1 });
    expect(rayDiceRefusal('the roll takes 1 d20: type 1 face(s) in d20_faces')).toBeNull();
    expect(rayDiceRefusal('ray_rolls[1]: d20_face must be 1 to 20')).toBeNull();
  });
});

describe('RayDiceState', () => {
  const state = () => {
    const key = signal('a');
    return { key, dice: new RayDiceState(() => key()) };
  };

  it('gives the named ray and every ray after it the number, and names the ones that changed', () => {
    const { dice } = state();
    expect(dice.fromRefusal(refusal(1, 1), 3, 2)).toBe(true);
    expect(dice.ask()).toEqual({
      counts: [2, 1, 1],
      from: 1,
      alert: 'Os raios 2 e 3 levam só um d20 cada: digite de novo.',
    });
    expect(dice.fromRefusal(refusal(2, 2), 3, 2)).toBe(true);
    expect(dice.ask()).toEqual({
      counts: [2, 1, 2],
      from: 2,
      alert: 'Este raio leva dois d20: digite os dois.',
    });
  });

  it('leaves alone a refusal that changes nothing, or is about something else', () => {
    const { dice } = state();
    expect(dice.fromRefusal(refusal(1, 1), 3, 1)).toBe(false);
    expect(dice.fromRefusal(refusal(3, 2), 3, 1)).toBe(false);
    expect(dice.fromRefusal(new Error('recusado'), 3, 1)).toBe(false);
    expect(dice.ask()).toBeNull();
  });

  it('forgets the refusal when what it was about changes', () => {
    const { key, dice } = state();
    dice.fromRefusal(refusal(0, 2), 2, 1);
    expect(dice.ask()?.counts).toEqual([2, 2]);
    key.set('b');
    expect(dice.ask()).toBeNull();
  });

  it('keeps the refusal when the key is worked out again to the same text', () => {
    const rays = signal(['a', 'b']);
    const dice = new RayDiceState(() => rays().join());
    dice.fromRefusal(refusal(0, 2), 2, 1);
    expect(dice.ask()?.counts).toEqual([2, 2]);
    rays.set(['a', 'b']);
    expect(dice.ask()?.counts).toEqual([2, 2]);
    rays.set(['a', 'c']);
    expect(dice.ask()).toBeNull();
  });
});
