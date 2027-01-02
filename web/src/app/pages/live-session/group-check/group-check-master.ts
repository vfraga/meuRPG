import {
  ChangeDetectionStrategy,
  Component,
  computed,
  effect,
  inject,
  input,
  model,
  signal,
  untracked,
  output,
} from '@angular/core';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';

import type { DiceMode, DicePreference } from '../../../../gen/meurpg/campaigns/v1/campaigns_pb';
import {
  type GroupCheckMemberView,
  type RollNote,
  RollModeKind,
} from '../../../../gen/meurpg/play/v1/contest_types_pb';
import { RollAnimator, showOfCheck } from '../../../shared/roll-overlay/roll-animator';
import { combatErrorMessage } from '../../../core/combat/combat-errors';
import { isPendingQuestionText } from '../../../core/combat/combat-errors-question';
import { type CheckDie, ContestClient } from '../../../core/combat/contest-client';
import {
  autoFailReason,
  autoFailSaid,
  groupProgress,
  groupTitle,
  groupVerdict,
  memberBonus,
  memberResult,
} from '../../../core/combat/contest-master';
import { checkNaturalMark } from '../../../core/combat/contest-view';
import { luckyText } from '../../../core/combat/lucky';
import { askedWho, askTaskGroups } from '../../../core/combat/ask-roll';
import { GroupCheckState } from '../../../core/combat/group-check-state';
import { HELP_TASKS } from '../../../core/combat/help-view';
import { ActionKey } from '../../../core/connect/idempotency';
import { ExtraDiceState } from '../../../core/effects/extra-dice-state';
import { PERCEPTION_KEY } from '../../../core/maps/scene-actions';
import { CheckRollForm } from '../combat/check-roll-form/check-roll-form';
import { DC_MAX, DC_MIN, dcOf } from './group-check-dc';

let nextId = 0;

/** A character the master can ask: the living player characters of the table, with the player under the name. */
export interface AskPerson {
  readonly id: string;
  readonly name: string;
  readonly sub?: string;
}

/**
 * "Pedir um teste" on the master's page (W7-X; SRD 5.1, ability checks, saving throws and Group Checks). Asking: who rolls ("Todos" or
 * the characters ticked), the test (a skill, an ability check or a saving throw), "Teste em grupo" (the group passes if at least half
 * pass; two characters or more), the DC (empty for none) and "Mostrar a CD aos jogadores" (the players read passou or falhou, never
 * the DC). Waiting: who answered ("4 de 5 responderam"), each bonus, total and "Passou" or "Falhou", "Rolar por Ragna" for one who
 * did not, and "Encerrar o teste" (who did not answer counts as failed). The verdict is only the master's until the DC is shown.
 * A member whose save fails by itself reads "Falha automática" with the reason, counts as answered and has no "Rolar por". It
 * reads the check again on each `group_check_changed` (the page bumps `tick`); every write carries its own key. With `collapsible`
 * only a button "Pedir teste em grupo" shows until the master asks (the scene's own button, C3-01).
 */
@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  selector: 'app-group-check-master',
  imports: [CheckRollForm, MatButtonModule, MatIconModule],
  styleUrl: '../combat/contest-master/master-card.scss',
  templateUrl: './group-check-master.html',
})
export class GroupCheckMaster {
  private readonly api = inject(ContestClient);
  private readonly animator = inject(RollAnimator);
  private readonly keys = new ActionKey();

  readonly campaignId = input.required<string>();
  /** Goes up on every `group_check_changed` and every (re)connection of the stream. */
  readonly tick = input(0);
  readonly diceMode = input.required<DiceMode>();
  readonly preference = input.required<DicePreference>();
  /** The characters the master can pick ("Quem rola"). */
  readonly people = input<readonly AskPerson[]>([]);
  /** Idle, only a button "Pedir teste em grupo" shows, and the asking form opens under it (the scene's own button). */
  readonly collapsible = input(false);

  protected readonly uid = `gm-${nextId++}-`;
  protected readonly taskGroups = askTaskGroups(HELP_TASKS);
  protected readonly dcMin = DC_MIN;
  protected readonly dcMax = DC_MAX;
  protected readonly checks = new GroupCheckState();
  protected readonly busy = signal(false);
  protected readonly error = signal('');
  protected readonly said = signal('');
  protected readonly skillKey = signal<string>(HELP_TASKS[0].key);
  /** The characters ticked; none is "Todos". */
  protected readonly picked = signal<ReadonlySet<string>>(new Set());
  protected readonly everyone = computed(() => this.picked().size === 0);
  protected readonly wantGroup = signal(true);
  /** "Pela audição ou pelo olfato": only a Perception check has it; another test takes it off. */
  protected readonly notBySight = signal(false);
  protected readonly perception = computed(() => this.skillKey() === PERCEPTION_KEY);
  /** The asking form is open (only when `collapsible`). */
  readonly asking = model(false);
  /** The check as last read and how many of its characters answered (`id` empty with no check): the board counts them. */
  readonly answered = output<{ readonly id: string; readonly count: number }>();
  /** The scene draws its own "Teste em grupo" button: with this off, idle draws nothing. */
  readonly askButton = input(true);
  /** How many characters would roll; "Teste em grupo" needs two or more. */
  protected readonly askedCount = computed(() =>
    this.picked().size > 0 ? this.picked().size : this.people().length,
  );
  protected readonly canGroup = computed(() => this.askedCount() >= 2);
  protected readonly dcText = signal('');
  protected readonly showDc = signal(false);
  /** The character the master is rolling for. */
  protected readonly rolling = signal('');
  private readonly rollingFor = computed(() => `${this.open()?.id}/${this.rolling()}`);
  /** The d4 an effect adds to the roll typed for that character, and what the row says about it: another character or
   * check starts with none. */
  protected readonly extra = computed(() => {
    this.rollingFor();
    return new ExtraDiceState();
  });
  /** The roll refused because a question about it waits for the character's player ("Responda primeiro à pergunta..."):
   * that alert goes once the character has the roll or the check is gone. */
  private readonly waiting = signal<{ check: string; member: string } | null>(null);
  /** The closed check the master put away. */
  protected readonly dismissed = signal('');

  protected readonly open = computed(() => {
    const g = this.checks.view();
    return g?.open ? g : null;
  });
  protected readonly last = computed(() => {
    const g = this.checks.view();
    return g && !g.open && g.id !== this.dismissed() ? g : null;
  });
  protected readonly title = computed(() => {
    const g = this.open();
    return g ? groupTitle(g) : '';
  });
  protected readonly progress = computed(() => {
    const g = this.open();
    return g ? groupProgress(g) : '';
  });
  protected readonly verdict = computed(() => {
    const g = this.open();
    return g ? groupVerdict(g) : '';
  });
  protected readonly lastTitle = computed(() => {
    const g = this.last();
    return g ? groupTitle(g) : '';
  });
  protected readonly lastVerdict = computed(() => {
    const g = this.last();
    return g ? groupVerdict(g) || 'Encerrado.' : '';
  });
  protected readonly dc = computed(() => dcOf(this.dcText()));
  protected readonly result = memberResult;
  protected readonly noDie = (m: GroupCheckMemberView): boolean => autoFailReason(m) !== null;
  protected readonly failing = computed(() => {
    const g = this.open();
    return g ? autoFailSaid(g) : '';
  });
  /** The tags beside the member's result: "20 natural" / "1 natural" (information only, the verdict is the total against
   * the DC) and "Sortudo: 1 → 14", a halfling's d20 that showed a 1 and was rolled again. */
  protected marks(
    m: GroupCheckMemberView,
  ): readonly { readonly id: string; readonly text: string }[] {
    return [
      { id: 'natural-mark', text: checkNaturalMark(m.roll) },
      { id: 'lucky', text: luckyText(m.roll) },
    ].filter((t) => t.text !== '');
  }

  constructor() {
    effect(() => {
      const campaignId = this.campaignId();
      this.tick();
      untracked(() => void this.checks.load(this.api, campaignId));
    });
    effect(() => {
      if (!this.checks.loaded()) {
        return;
      }
      const g = this.checks.view();
      const count = g?.members.filter((m) => m.answered).length ?? 0;
      untracked(() => this.answered.emit({ id: g?.id ?? '', count }));
    });
    // The form goes with its question: the check closed, or the character got the roll from somebody else.
    effect(() => {
      const member = this.open()?.members.find((m) => m.characterId === this.rolling());
      if (!member || member.answered) {
        this.rolling.set('');
      }
    });
    effect(() => {
      const waiting = this.waiting();
      if (!waiting) {
        return;
      }
      const g = this.open();
      const member =
        g?.id === waiting.check
          ? g.members.find((m) => m.characterId === waiting.member)
          : undefined;
      if (!member || member.answered) {
        this.waiting.set(null);
        this.error.set('');
      }
    });
  }

  protected bonus(m: GroupCheckMemberView): string {
    const g = this.checks.view();
    return g ? memberBonus(g, m) : '';
  }

  /** How the member's d20 is rolled (the server's word on it, for the master alone): two d20 when the mode asks. */
  protected modeOf(m: GroupCheckMemberView): RollModeKind {
    return m.masterOption?.mode ?? RollModeKind.UNSPECIFIED;
  }

  /** Why, as the player's own sheet reads it. */
  protected notesOf(m: GroupCheckMemberView): readonly RollNote[] {
    return m.masterOption?.notes ?? [];
  }

  /** What the effects added to the member's roll ("Orientação +1d4: 3"). */
  protected effectLines(m: GroupCheckMemberView): readonly string[] {
    return (m.roll?.notes ?? []).filter((n) => n.kind === 'effect_bonus').map((n) => n.labelPt);
  }

  /** "Rolar por <nome>": opens that character's form, or closes it; an error of another form goes with it. */
  protected toggleRolling(characterId: string): void {
    this.rolling.set(this.rolling() === characterId ? '' : characterId);
    this.error.set('');
    this.waiting.set(null);
  }

  protected pickEveryone(): void {
    this.picked.set(new Set());
  }

  protected togglePerson(id: string): void {
    const next = new Set(this.picked());
    if (!next.delete(id)) {
      next.add(id);
    }
    this.picked.set(next);
  }

  protected pickSkill(event: Event): void {
    this.skillKey.set((event.target as HTMLSelectElement).value);
    if (!this.perception()) {
      this.notBySight.set(false);
    }
  }

  protected typeDc(event: Event): void {
    this.dcText.set((event.target as HTMLInputElement).value);
    this.error.set('');
  }

  protected async request(): Promise<void> {
    const dc = this.dc();
    if (dc === null) {
      return;
    }
    const who = askedWho([...this.picked()], this.people().length, this.wantGroup());
    const request = {
      skillKey: this.skillKey(),
      dc,
      showDc: dc > 0 && this.showDc(),
      ...(this.notBySight() ? { notBySight: true } : {}),
      ...who,
    };
    await this.run('pedir o teste', async () => {
      const view = await this.api.requestGroupCheck(
        this.campaignId(),
        request,
        this.keys.keyFor(request),
      );
      this.checks.apply(view);
      this.keys.renew();
      this.asking.set(false);
      this.said.set(`${view.group ? 'Teste em grupo' : 'Teste'} pedido: ${view.skillNamePt}.`);
    });
  }

  protected async rollFor(m: GroupCheckMemberView, die: CheckDie): Promise<void> {
    const g = this.open();
    if (!g || this.busy()) {
      return;
    }
    const dice = this.extra();
    const extra = dice.take(!('inApp' in die));
    if (extra === null) {
      this.error.set('');
      dice.alert.set(dice.missingText());
      return;
    }
    dice.alert.set('');
    await this.run(`rolar por ${m.name}`, async () => {
      let view: Awaited<ReturnType<ContestClient['rollForPlayer']>>;
      try {
        view = await this.api.rollForPlayer(
          this.campaignId(),
          g.id,
          m.characterId,
          die,
          this.keys.keyFor({ g: g.id, c: m.characterId, die, extra }),
          extra,
        );
      } catch (err) {
        const more = dice.fromRefusal(err);
        if (!more) {
          throw err;
        }
        dice.alert.set(more);
        return;
      }
      if (view.$typeName === 'meurpg.play.v1.HeldRollOffer') {
        // The roll waits for an answer about it: nothing is written yet, and the held rolls' panel asks the master.
        this.rolling.set('');
        return;
      }
      this.checks.apply(view);
      // The master's roll for a player who has not answered, as the panel lists it.
      const show = showOfCheck(
        `Teste de ${view.skillNamePt}: ${m.name}`,
        view.members.find((x) => x.characterId === m.characterId)?.roll,
        { withTotal: true },
      );
      if (show) {
        this.animator.play(show);
      }
      this.rolling.set('');
      this.said.set(`Rolado por ${m.name}.`);
    });
    if (isPendingQuestionText(this.error())) {
      this.waiting.set({ check: g.id, member: m.characterId });
    }
  }

  protected async close(id: string): Promise<void> {
    await this.run('encerrar o teste', async () => {
      const view = await this.api.closeGroupCheck(
        this.campaignId(),
        id,
        this.keys.keyFor({ close: id }),
      );
      this.checks.apply(view);
      this.said.set(`${view.group ? 'Teste em grupo' : 'Teste'} encerrado.`);
    });
  }

  private async run(what: string, call: () => Promise<void>): Promise<void> {
    if (this.busy()) {
      return;
    }
    this.busy.set(true);
    this.error.set('');
    this.waiting.set(null);
    try {
      await call();
    } catch (err) {
      this.error.set(combatErrorMessage(err, what));
      void this.checks.load(this.api, this.campaignId());
    } finally {
      this.busy.set(false);
    }
  }
}
