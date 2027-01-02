import { OptionsReads, askAgain } from './options-reads';

/**
 * The read a sheet makes when the combat changes while it waits: one that fails is made again after a growing wait, since
 * nothing else asks until the next change, and only the last one asked. An answer is taken unless a newer one already
 * was, so a newer read that hangs holds nothing back. `clear` ends it with the sheet.
 */
export class SheetReread extends OptionsReads {
  async read<T>(ask: () => Promise<T>, take: (res: T) => void): Promise<void> {
    const mine = this.ask();
    try {
      const res = await ask();
      if (mine > this.shown()) {
        this.settle(mine);
        take(res);
      }
    } catch (err) {
      if (this.latest(mine) && askAgain(err)) {
        this.askLater(() => void this.read(ask, take));
      }
    }
  }
}
