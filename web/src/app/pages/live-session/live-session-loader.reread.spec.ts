import { vi } from 'vitest';

import { LiveSessionLoader } from './live-session-loader';
import type { LiveSessionParts, LiveSessionServices } from './live-session-deps';
import type { LiveSessionState } from './live-session-state';

describe('LiveSessionLoader.rereadCombat: the read after a call of the page', () => {
  function loader() {
    const get = vi.fn();
    const combat = {
      beginRead: vi.fn(() => ({ seq: 1 })),
      applyRead: vi.fn(),
      changedSince: vi.fn(() => true),
      readFailed: vi.fn(),
    };
    const services = { combatApi: { turn: { get } } } as unknown as LiveSessionServices;
    const state = { campaignId: () => 'camp' } as unknown as LiveSessionState;
    const parts = { combat } as unknown as LiveSessionParts;
    return { get, combat, subject: new LiveSessionLoader(services, state, parts) };
  }

  it('answers true when the first read is applied', async () => {
    const { get, combat, subject } = loader();
    get.mockResolvedValue({});
    combat.applyRead.mockReturnValue(true);
    expect(await subject.rereadCombat()).toBe(true);
    expect(get).toHaveBeenCalledTimes(1);
  });

  it('asks again when a read was dropped because the copy changed, and answers true once one is applied', async () => {
    const { get, combat, subject } = loader();
    get.mockResolvedValue({});
    combat.applyRead.mockReturnValueOnce(false).mockReturnValueOnce(true);
    expect(await subject.rereadCombat()).toBe(true);
    expect(get).toHaveBeenCalledTimes(2);
  });

  it('answers false at once when a read was dropped with nothing changed since it began', async () => {
    const { get, combat, subject } = loader();
    get.mockResolvedValue({});
    combat.applyRead.mockReturnValue(false);
    combat.changedSince.mockReturnValue(false);
    expect(await subject.rereadCombat()).toBe(false);
    expect(get).toHaveBeenCalledTimes(1);
  });

  it('answers false when the read fails', async () => {
    const { get, subject } = loader();
    get.mockRejectedValue(new Error('down'));
    expect(await subject.rereadCombat()).toBe(false);
    expect(get).toHaveBeenCalledTimes(1);
  });

  it('answers false when every attempt is dropped, after the bounded number of reads', async () => {
    const { get, combat, subject } = loader();
    get.mockResolvedValue({});
    combat.applyRead.mockReturnValue(false);
    expect(await subject.rereadCombat()).toBe(false);
    expect(get).toHaveBeenCalledTimes(4);
  });
});
