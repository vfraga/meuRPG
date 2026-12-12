import { CombatReread } from './combat-reread';

describe('CombatReread', () => {
  it('answers true with no page, and the plugged reader otherwise', async () => {
    const reread = new CombatReread();
    expect(await reread.run()).toBe(true);
    reread.plug(() => Promise.resolve(false));
    expect(await reread.run()).toBe(false);
  });

  it('unplugs only its own reader', async () => {
    const reread = new CombatReread();
    const unplugOld = reread.plug(() => Promise.resolve(false));
    reread.plug(() => Promise.resolve(false));
    unplugOld();
    expect(await reread.run()).toBe(false);
    const unplugNew = reread.plug(() => Promise.resolve(false));
    unplugNew();
    expect(await reread.run()).toBe(true);
  });
});
