import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  inject,
  signal,
  viewChild,
} from '@angular/core';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';

import {
  type AlwaysPreparedVm,
  PREPARED_LOST,
  PREPARED_UNKNOWN,
  type PreparedOptionVm,
  type PreparedRefusal,
  type PreparedSheetVm,
  PreparedSpellsClient,
  lostListVerdict,
  preparedRefusal,
  unansweredSave,
} from '../../core/characters/prepared-spells';
import type { PickItem } from '../../core/levelup/levelup-flow';
import { slotLevelLabel } from '../../core/play/vitals';
import { ChoiceList } from '../choice-list/choice-list';
import { SheetFrame } from '../sheet/sheet-frame/sheet-frame';
import { injectSheet, openSheet } from '../sheet/sheet-host';
import { openSpellDetails } from '../spell-details/open-spell-details';

export { PREPARED_SAVED } from './prepared-saved';

export interface PrepareSpellsData {
  readonly campaignId: string;
  readonly characterId: string;
  readonly characterName: string;
  /** The master changes another's list at any time, and the foot says it spends no window. */
  readonly isMaster: boolean;
}

/**
 * Opens "Preparar magias" (the master's: "Preparar magias · Folhaverde"): a bottom sheet on a phone, a 480 px dialog from a
 * tablet up. It answers `'saved'` once the list was saved. Who may open it is `Character.can_prepare_spells`.
 */
export function openPrepareSpells(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  data: PrepareSpellsData,
) {
  return openSheet<PrepareSpellsSheet, PrepareSpellsData, 'saved'>(
    dialog,
    bottomSheet,
    PrepareSpellsSheet,
    {
      data,
      ariaLabel: titleOf(data),
      labelledBy: 'sheet-t',
      width: '480px',
      panelClass: 'mr-sheet-fit',
    },
  );
}

const titleOf = (data: PrepareSpellsData) =>
  // The "·" stays with the word before it when the title breaks.
  data.isMaster ? `Preparar magias\u00a0· ${data.characterName}` : 'Preparar magias';

/** Without case and accents, as the server's own search ("constricao" finds "Constrição"). */
const fold = (text: string) =>
  text.normalize('NFD').replace(/\p{M}/gu, '').toLocaleLowerCase('pt-BR');

/** How many rows a level shows while there is room, besides the marked ones. */
const FIRST_ROWS = 4;

/** The subclass kinds that read "do Círculo da Terra"; any other name goes in parentheses. */
const WITH_DO = /^(Círculo|Domínio|Juramento|Colégio)\b/;

/** "Do Círculo da Terra." or "(Caçador)." */
export function alwaysSourceWords(sources: readonly string[]): string {
  const names = [...new Set(sources.filter((s) => s !== ''))];
  if (names.length === 0) {
    return '';
  }
  return names.every((n) => WITH_DO.test(n))
    ? `Do ${names.join(' e do ')}.`
    : `(${names.join(', ')}).`;
}

interface Level {
  readonly level: number;
  readonly title: string;
  readonly count: number;
  readonly items: readonly PickItem[];
  /** "Ver as outras N magias de 1º nível"; empty when nothing is hidden. */
  readonly more: string;
  readonly goesOn: string;
}

/**
 * The sheet "Preparar magias" (SRD 5.1: a class that prepares changes its list after a long rest): one list per spell
 * level with what is prepared, one search over all of them, the always-prepared spells folded and locked, and one save.
 */
@Component({
  selector: 'app-prepare-spells-sheet',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ChoiceList, MatButtonModule, MatIconModule, SheetFrame],
  templateUrl: './prepare-spells-sheet.html',
  styleUrl: './prepare-spells-sheet.scss',
})
export class PrepareSpellsSheet {
  private readonly client = inject(PreparedSpellsClient);
  private readonly dialog = inject(MatDialog);
  private readonly bottomSheet = inject(MatBottomSheet);
  private readonly sheet = injectSheet<PrepareSpellsData, 'saved'>();
  protected readonly data = this.sheet.data;
  protected readonly inSheet = this.sheet.inSheet;
  protected readonly title = titleOf(this.data);
  private readonly frame = viewChild.required(SheetFrame);
  private readonly host = inject<ElementRef<HTMLElement>>(ElementRef);
  private readonly injector = inject(Injector);
  /** The frame keeps its height while there is a search, so the sheet does not shrink to the results. */
  protected readonly height = signal('');

  protected readonly vm = signal<PreparedSheetVm | null>(null);
  protected readonly loadFailure = signal('');
  protected readonly saving = signal(false);
  /** The lists sent whose answer did not come: any of them may be the stored one. */
  private unanswered: (readonly string[])[] = [];
  protected readonly refusal = signal<PreparedRefusal | null>(null);
  /** The marked spells, never the always-prepared ones; in the order they were marked. */
  protected readonly marked = signal<ReadonlySet<string>>(new Set());
  /** What was marked at the start: those rows stay when unmarked, so nothing leaves from under the finger. */
  private readonly initial = signal<ReadonlySet<string>>(new Set());
  /** There is (or was) a free place: each level then also shows its first rows. */
  private readonly roomy = signal(false);
  private readonly expanded = signal<ReadonlySet<number>>(new Set());
  protected readonly alwaysOpen = signal(false);
  protected readonly query = signal('');
  private readonly concentratingKey = signal('');

  protected readonly subtitle = computed(() => {
    const vm = this.vm();
    if (!vm) {
      return '';
    }
    if (this.data.isMaster) {
      return `${vm.classLine} · o mestre troca a qualquer momento`;
    }
    const who = `${vm.characterName} · ${vm.classLine}`;
    return vm.canEdit ? who : `${who} · depois do descanso longo`;
  });

  /** What the foot says of when the list changes; nothing to who can edit the sheet, or before the sheet is read. */
  protected readonly footnote = computed(() => {
    if (this.data.isMaster) {
      return `Não gasta a troca de ${this.data.characterName} depois do descanso longo.`;
    }
    const vm = this.vm();
    return vm && !vm.canEdit ? 'Depois de salvar, só no próximo descanso longo.' : '';
  });

  protected readonly count = computed(() => {
    const limit = this.vm()?.limit ?? 0;
    const n = this.marked().size;
    const left = limit - n;
    return {
      strong: `${n} de ${limit} ${limit === 1 ? 'preparada' : 'preparadas'}.`,
      rest:
        left > 0
          ? `${left === 1 ? 'Falta' : 'Faltam'} ${left}.`
          : `Limite de ${limit}: desmarque uma para pôr outra.`,
      missing: left !== 0,
    };
  });

  protected readonly limit = computed(() => this.vm()?.limit ?? 0);
  protected readonly fullNote = computed(
    () => `Limite de ${this.limit()} ${this.limit() === 1 ? 'preparada' : 'preparadas'}`,
  );

  protected readonly always = computed(() => {
    const all = this.vm()?.always ?? [];
    return {
      n: all.length,
      source: alwaysSourceWords(all.map((a) => a.sourcePt)),
      items: all.map((a) => this.lockedItem(a)),
    };
  });

  protected readonly levels = computed<readonly Level[]>(() => {
    const options = this.vm()?.options ?? [];
    const marked = this.marked();
    const initial = this.initial();
    const roomy = this.roomy();
    const levels = [...new Set(options.map((o) => o.level))];
    return levels.map((level) => {
      const all = options.filter((o) => o.level === level);
      const shown = this.expanded().has(level)
        ? all
        : all.filter(
            (o, i) =>
              marked.has(o.key) ||
              initial.has(o.key) ||
              (roomy && (i < FIRST_ROWS || all.length <= FIRST_ROWS + 1)),
          );
      const n = all.filter((o) => marked.has(o.key)).length;
      const hidden = all.length - shown.length;
      const name = slotLevelLabel(level);
      return {
        level,
        title: name,
        count: n,
        items: shown.map((o) => this.item(o, o.schoolPt)),
        more:
          hidden === 0
            ? ''
            : hidden === 1
              ? `Ver a outra magia de ${name}`
              : `Ver as outras ${hidden} magias de ${name}`,
        goesOn: this.goesOn(all),
      };
    });
  });

  /** The matches of the search over every level, the always-prepared ones locked; `null` while there is no search. */
  protected readonly results = computed(() => {
    const q = fold(this.query().trim());
    const vm = this.vm();
    if (q === '' || !vm) {
      return null;
    }
    const always = new Set(vm.always.map((a) => a.key));
    const found = [...vm.options, ...vm.always]
      .filter((o) => fold(o.namePt).includes(q))
      .sort((a, b) => a.level - b.level || a.namePt.localeCompare(b.namePt, 'pt-BR'));
    return {
      items: found.map((o) =>
        always.has(o.key)
          ? this.lockedItem(o as AlwaysPreparedVm)
          : this.item(o, `${slotLevelLabel(o.level)} · ${o.schoolPt}`),
      ),
      goesOn: this.goesOn(found),
    };
  });

  /** What a screen reader hears of the search. */
  protected readonly found = computed(() => {
    const n = this.results()?.items.length;
    if (n === undefined) {
      return '';
    }
    return n === 0
      ? 'Nenhuma magia encontrada.'
      : `${n} ${n === 1 ? 'magia encontrada' : 'magias encontradas'}.`;
  });

  constructor() {
    void this.load();
  }

  private item(o: PreparedOptionVm, lead: string): PickItem {
    return {
      key: o.key,
      name: o.namePt,
      sub: [lead, o.concentration ? 'concentração' : ''].filter(Boolean).join(' · '),
      ...(o.key === this.concentratingKey() ? { tag: 'Concentrando' } : {}),
    };
  }

  private lockedItem(a: AlwaysPreparedVm): PickItem {
    const item = this.item(a, `${slotLevelLabel(a.level)} · ${a.schoolPt}`);
    const tags = ['Sempre preparada', item.tag].filter(Boolean).join(' · ');
    return { ...item, tag: tags, locked: true };
  }

  /** "Raio Lunar continua até a concentração acabar.", when the spell concentrated on was taken out of the list. */
  private goesOn(shown: readonly PreparedOptionVm[]): string {
    const key = this.concentratingKey();
    const spell = shown.find((o) => o.key === key);
    return spell && this.initial().has(key) && !this.marked().has(key)
      ? `${spell.namePt} continua até a concentração acabar.`
      : '';
  }

  protected async load(): Promise<void> {
    const { campaignId, characterId } = this.data;
    this.loadFailure.set('');
    try {
      const [vm, concentrating] = await Promise.all([
        this.client.load(campaignId, characterId),
        this.client.concentrating(campaignId, characterId),
      ]);
      const locked = new Set(vm.always.map((a) => a.key));
      const marked = new Set(vm.stored.filter((k) => !locked.has(k)));
      this.concentratingKey.set(concentrating);
      this.initial.set(marked);
      this.marked.set(marked);
      this.roomy.set(marked.size < vm.limit);
      this.vm.set(vm);
    } catch (err) {
      this.loadFailure.set(preparedRefusal(err).text);
    }
  }

  protected toggle(key: string): void {
    const next = new Set(this.marked());
    if (next.delete(key)) {
      this.roomy.set(true);
    } else if (next.size < this.limit()) {
      next.add(key);
    }
    this.marked.set(next);
  }

  protected async retry(): Promise<void> {
    // The button goes away with the failure: the focus stays in the sheet, on its title.
    this.host.nativeElement.querySelector<HTMLElement>('#sheet-t')?.focus();
    await this.load();
  }

  /** Unmarking in a full list brings rows in above the tapped one: the body scrolls with them, so it stays put. */
  protected hold(event: Event): void {
    const row = (event.target as HTMLElement).closest<HTMLElement>('.row');
    if (!row) {
      return;
    }
    const top = row.getBoundingClientRect().top;
    afterNextRender(() => this.frame().scrollBy(row.getBoundingClientRect().top - top), {
      injector: this.injector,
    });
  }

  protected openLevel(level: number): void {
    this.expanded.update((e) => new Set(e).add(level));
  }

  protected search(event: Event): void {
    const value = (event.target as HTMLInputElement).value;
    if (value.trim() === '') {
      this.height.set('');
    } else if (this.query().trim() === '') {
      const frame = this.host.nativeElement.querySelector<HTMLElement>('.frame');
      this.height.set(frame?.offsetHeight ? `${frame.offsetHeight}px` : '');
    }
    this.query.set(value);
  }

  protected describe(item: PickItem): void {
    openSpellDetails(
      this.dialog,
      this.bottomSheet,
      { namePt: item.name, load: () => this.client.details(this.data.campaignId, item.key) },
      true,
    );
  }

  protected close(): void {
    if (!this.saving()) {
      this.sheet.close();
    }
  }

  protected async save(): Promise<void> {
    const vm = this.vm();
    if (!vm || this.saving()) {
      return;
    }
    // The stored order is kept (the always-prepared stored ones too); what was added comes after.
    const marked = this.marked();
    const locked = new Set(vm.always.map((a) => a.key));
    const keys = [
      ...vm.stored.filter((k) => marked.has(k) || locked.has(k)),
      ...[...marked].filter((k) => !vm.stored.includes(k)),
    ];
    this.saving.set(true);
    this.refusal.set(null);
    this.sheet.lock(true);
    try {
      await this.client.save(this.data.campaignId, this.data.characterId, keys, vm.revision);
      this.sheet.lock(false);
      this.sheet.close('saved');
    } catch (err) {
      const answer = await this.afterFailure(err, vm, keys);
      this.sheet.lock(false);
      if (answer === 'saved') {
        this.sheet.close('saved');
        return;
      }
      this.saving.set(false);
      this.refusal.set(answer);
      this.frame().scrollToTop();
    }
  }

  /** What a failed save says, or `'saved'` when the sheet read again shows that this very list was stored. */
  private async afterFailure(
    err: unknown,
    before: PreparedSheetVm,
    sent: readonly string[],
  ): Promise<PreparedRefusal | 'saved'> {
    if (unansweredSave(err)) {
      this.unanswered.push(sent);
      return PREPARED_LOST;
    }
    const refusal = preparedRefusal(
      err,
      (key) => before.options.find((o) => o.key === key)?.namePt,
    );
    const pending = this.unanswered.length > 0;
    // A window already used may be the lost save's own: the stored list tells.
    if (refusal.kind !== 'stale' && !(refusal.kind === 'used' && pending)) {
      return refusal;
    }
    const now = await this.reread(before);
    if (!pending) {
      return refusal;
    }
    if (!now) {
      return PREPARED_UNKNOWN;
    }
    const verdict = lostListVerdict(now, before, sent, this.unanswered);
    if (verdict) {
      this.unanswered = [];
    }
    return verdict ?? refusal;
  }

  /** The sheet is read again and the marks stay, to check and save once more; `null` when it cannot be read. */
  private async reread(before: PreparedSheetVm): Promise<PreparedSheetVm | null> {
    try {
      const vm = await this.client.load(this.data.campaignId, this.data.characterId);
      const offered = new Set(vm.options.map((o) => o.key));
      const was = new Set(before.options.map((o) => o.key));
      this.marked.update((m) => new Set([...m].filter((k) => offered.has(k) || !was.has(k))));
      // What was stored meanwhile shows in its level, unmarked: the next save drops nothing unseen.
      const locked = new Set(vm.always.map((a) => a.key));
      const fresh = vm.stored.filter((k) => !before.stored.includes(k) && !locked.has(k));
      this.initial.update((i) => new Set([...i, ...fresh]));
      if (this.marked().size < vm.limit) {
        this.roomy.set(true);
      }
      this.vm.set(vm);
      return vm;
    } catch {
      // The sheet keeps what it had; saving again answers the same and tries again.
      return null;
    }
  }
}
