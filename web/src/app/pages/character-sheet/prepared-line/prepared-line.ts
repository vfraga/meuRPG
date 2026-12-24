import {
  ChangeDetectionStrategy,
  Component,
  ElementRef,
  Injector,
  afterNextRender,
  computed,
  effect,
  inject,
  input,
  output,
  signal,
  untracked,
  viewChild,
} from '@angular/core';
import { MatBottomSheet } from '@angular/material/bottom-sheet';
import { MatButtonModule } from '@angular/material/button';
import { MatDialog } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';

import { PreparedSpellsClient } from '../../../core/characters/prepared-spells';
import { focusWithRing } from '../../../core/creatures/focus-ring';
import type { VitalsVm } from '../../../core/play/live-session.types';
import { PREPARED_SAVED } from '../../../shared/prepare-spells/prepared-saved';
import { openPrepareSpells } from '../../../shared/prepare-spells/prepare-spells-sheet';
import type { CharacterSheetVm, FullSheetVm } from '../character-sheet.types';
import { spellGroups, spellRestSummary } from '../sheet-format';

/** "Mudar", the button dashed in a combat, "Muda num descanso longo", or the count alone (`none`). */
type PrepareMode = 'change' | 'combat' | 'later' | 'none';

/**
 * The "Magias" panel's line for a class that prepares: "9 de 9 preparadas" with "Mudar", which opens "Preparar magias",
 * and under it what stays out of the count. Nothing for a character that prepares no spells.
 */
@Component({
  selector: 'app-prepared-line',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './prepared-line.html',
  styleUrl: './prepared-line.scss',
})
export class PreparedLine {
  private readonly dialog = inject(MatDialog);
  private readonly bottomSheet = inject(MatBottomSheet);
  private readonly injector = inject(Injector);
  private readonly savedLine = viewChild<ElementRef<HTMLElement>>('savedLine');

  readonly vm = input.required<CharacterSheetVm>();
  readonly sheet = input.required<FullSheetVm>();
  /** The character's live numbers while the campaign has an open session; `null` otherwise. */
  readonly vitals = input<VitalsVm | null>(null);
  /** Moves when the stream says this character's vitals or the combat changed. */
  readonly news = input(0);
  /** The sheet must be read again: the list, the window or whether the player may use it changed. */
  readonly changed = output<void>();

  protected readonly savedWords = PREPARED_SAVED;
  /** "Magias preparadas salvas." is under the line. */
  protected readonly saved = signal(false);

  /** How many spells the classes prepare, together; 0 when none does. */
  protected readonly limit = computed(() =>
    this.sheet().spellcasting.reduce((sum, c) => sum + c.spellsPreparedMax, 0),
  );
  protected readonly rest = computed(() =>
    spellRestSummary(spellGroups(this.sheet().spells, this.sheet().spellcasting)),
  );

  /**
   * The master may always change the list. A player may while the window is open: the session says so
   * (`prepare_open`) and, outside one, `can_prepare_spells` does; an open window the player cannot use is a combat.
   */
  protected readonly mode = computed<PrepareMode>(() => {
    const vm = this.vm();
    if (vm.isMaster) {
      return vm.canPrepareSpells ? 'change' : 'none';
    }
    if (vm.state === 'dead') {
      return 'none';
    }
    if (!this.window()) {
      // Who can edit the sheet changes the list there at any time: the count stands alone.
      return vm.canEdit ? 'none' : 'later';
    }
    if (vm.canPrepareSpells) {
      return 'change';
    }
    // A sheet read before the window opened says no too: only a combat is named.
    return this.fighting() ? 'combat' : 'none';
  });

  /** Whether the player's window is open: the session's word, else the sheet's. */
  private readonly window = computed(() => {
    const live = this.vitals();
    return live ? !!live.prepareOpen : this.vm().canPrepareSpells;
  });
  private readonly fighting = signal(false);

  private readonly characterId = computed(() => this.vm().id);

  constructor() {
    effect(() => {
      this.characterId();
      untracked(() => this.saved.set(false));
    });
    // A window that opens again is a new long rest: "salvas" is old news.
    let wasOpen: boolean | null = null;
    effect(() => {
      const open = this.window();
      if (open && wasOpen === false) {
        untracked(() => this.saved.set(false));
      }
      wasOpen = open;
    });
    // Why the player may not use an open window is read, not guessed.
    let asked = 0;
    effect(() => {
      const vm = this.vm();
      const open = !!this.vitals()?.prepareOpen;
      this.news();
      const seq = ++asked;
      if (vm.isMaster || vm.canPrepareSpells || !open) {
        this.fighting.set(false);
        return;
      }
      untracked(
        () =>
          void this.injector
            .get(PreparedSpellsClient)
            .fighting(vm.campaignId, vm.id)
            .then((fighting) => seq === asked && this.fighting.set(fighting)),
      );
    });
    // A save pushes the vitals, whoever made it, and a combat that starts or ends changes who may use the window.
    let seen = 0;
    effect(() => {
      const news = this.news();
      if (news !== seen) {
        seen = news;
        untracked(() => this.limit() > 0 && this.changed.emit());
      }
    });
  }

  protected change(): void {
    if (this.mode() !== 'change') {
      return;
    }
    const vm = this.vm();
    this.saved.set(false);
    openPrepareSpells(this.dialog, this.bottomSheet, {
      campaignId: vm.campaignId,
      characterId: vm.id,
      characterName: vm.name,
      isMaster: vm.isMaster,
    }).subscribe((result) => {
      if (result === 'saved') {
        this.saved.set(true);
        this.changed.emit();
        // "Mudar" may give way to "Muda num descanso longo": the focus goes to what was said.
        afterNextRender(() => focusWithRing(this.savedLine()?.nativeElement), {
          injector: this.injector,
        });
      }
    });
  }
}
