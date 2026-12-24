// The master acting for the owner of a creature that acts with the owner's bonus action (#874).
import {
  CombatantKind,
  type CombatLogRound,
  EncounterMode,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { DisabledReasonCode as Code } from '../../../gen/meurpg/rules/v1/rules_pb';
import { commandable, commandView, mayMove, ownerRows, playsNow, undoText } from './commanded';
import { nadia, canhao, fight, goblin } from './commanded-testing';
import { CommandWatch } from './commanded-watch';
import { combatant } from './combat-testing';
import { mineTabs, ownCreatures, tabWord } from './mine';

const wolf = combatant({
  id: 'w',
  label: 'Lobo',
  kind: CombatantKind.CREATURE,
  ownerCharacterId: 'char-b',
});
const list = (over = {}) => fight([nadia(), canhao(over), wolf, goblin()]);

describe('who plays a commanded creature', () => {
  it('is the one who controls it, or the master acting for its owner', () => {
    const e = list();
    expect(playsNow(e, canhao())).toBe(false);
    expect(playsNow(e, canhao({ controlledByMe: true }))).toBe(true);
    expect(playsNow(e, canhao(), 'b')).toBe(true);
    expect(playsNow(e, canhao(), 'g')).toBe(false);
    expect(playsNow(e, wolf, 'b')).toBe(false);
  });

  it('lets the master order past the spent bonus action and the distance, a player not', () => {
    const e = list();
    for (const commandBlock of [Code.BONUS_ACTION_USED, Code.COMMAND_OUT_OF_RANGE]) {
      expect(commandable(canhao({ commandBlock }), e, 'b')).toBe(true);
      expect(mayMove(e, canhao({ commandBlock }), 'b')).toBe(true);
      expect(commandable(canhao({ commandBlock, controlledByMe: true }))).toBe(false);
    }
    for (const commandBlock of [
      Code.NOT_YOUR_TURN,
      Code.COMMAND_OWNER_CANNOT_ACT,
      Code.COMMAND_DONE,
    ]) {
      expect(commandable(canhao({ commandBlock }), e, 'b')).toBe(false);
    }
  });
});

describe("the master's words of a commanded creature", () => {
  it('name the owner, and keep the controls on where the server only warns', () => {
    const e = list();
    const free = commandView(e, canhao(), '', true);
    expect(free.tab).toBe('Com o bônus de Nádia');
    expect(free.title).toBe('O Canhão age com a ação bônus de Nádia');
    expect(free.tileName).toBe('Bônus de Nádia');
    expect(free.line?.text).toBe(
      'Atacar, usar uma ação ou levantar-se gasta a ação bônus de Nádia.',
    );
    expect(free.rowDetail).toBe('Anda e ataca com a ação bônus de Nádia.');
    const spent = commandView(e, canhao({ commandBlock: Code.BONUS_ACTION_USED }), '', true);
    expect(spent.off).toBe(false);
    expect(spent.passes).toBe(true);
    expect(spent.line?.text).toBe('Ação bônus já usada');
    expect(commandView(e, canhao({ commandBlock: Code.COMMAND_DONE }), '', true).off).toBe(true);
    expect(undoText(canhao(), 'walk', 'Nádia')).toBe(
      'O mestre desfez o movimento do Canhão: a ação bônus de Nádia voltou.',
    );
  });

  it('say what spends the bonus action: without a map walking does, on a map the master only places', () => {
    const e = fight([nadia(), canhao()], { mode: EncounterMode.THEATRE });
    expect(commandView(e, canhao(), '', true).line?.text).toBe(
      'Andar ou atacar gasta a ação bônus de Nádia.',
    );
    for (const mode of [EncounterMode.GRID, EncounterMode.THEATRE]) {
      const own = commandView(fight([nadia(), canhao()], { mode }), canhao());
      expect(own.line?.text).toBe('Andar ou atacar gasta a sua ação bônus.');
    }
  });

  it("leaves the owner's page as it was", () => {
    const own = commandView(list(), canhao({ commandBlock: Code.BONUS_ACTION_USED }));
    expect(own.off).toBe(true);
    expect(own.passes).toBe(false);
    expect(own.title).toBe('O Canhão age com a sua ação bônus');
  });
});

describe("the master's tabs while acting for a character", () => {
  it('are the character and its commanded creatures only', () => {
    const tabs = mineTabs(list(), 'b');
    expect(tabs.map((t) => t.label)).toEqual(['Nádia', 'Canhão']);
    expect(tabs[0].id).toBe('character');
    expect(tabWord(tabs[0])).toBe('Vez de Nádia · 12');
    expect(tabWord(tabs[0], true)).toBe('Vez de Nádia');
    expect(tabWord(tabs[1])).toBe('Com o bônus de Nádia');
    expect(ownerRows(tabs)[0].detail).toBe('Anda e ataca com a ação bônus de Nádia.');
    expect(ownCreatures(list(), 'b').map((c) => c.id)).toEqual(['c']);
  });

  it('never say "sua" or "seu", in any state of either tab', () => {
    const codes = Object.values(Code).filter((c): c is Code => typeof c === 'number');
    for (const commandBlock of codes) {
      for (const commanded of [false, true]) {
        const e = list({ commandBlock, commanded });
        for (const tab of mineTabs(e, 'b')) {
          const words = [tabWord(tab), tabWord(tab, true), tab.command?.line?.text ?? ''];
          expect(words.join(' ')).not.toMatch(/\b(sua|seu)\b/i);
        }
      }
    }
    const after = fight([nadia(), canhao(), goblin()], { currentCombatantId: 'g' });
    expect(tabWord(mineTabs(after, 'b')[0])).toBe('Já agiu · 12');
  });

  it('leaves the owner\'s own tab as "Sua vez"', () => {
    const e = fight([nadia({ mine: true }), canhao({ controlledByMe: true })]);
    expect(tabWord(mineTabs(e)[0])).toBe('Sua vez · 12');
  });

  it('are none when the master acts for nobody', () => {
    expect(mineTabs(list())).toEqual([]);
    expect(ownCreatures(list())).toEqual([]);
  });

  it('watches the creature for an undone order, in words that name the owner', () => {
    const watch = new CommandWatch();
    const rounds: CombatLogRound[] = [];
    watch.read(list({ commanded: true }), rounds, 'b');
    watch.read(list(), rounds, 'b');
    expect(watch.undone().get('c')).toBe(
      'O mestre desfez o movimento do Canhão: a ação bônus de Nádia voltou.',
    );
  });
});
