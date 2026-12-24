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
import { PREPARED_SAVED } from '../../../shared/prepare-spells/prepared-saved';
import { openPrepareSpells } from '../../../shared/prepare-spells/prepare-spells-sheet';

/**
 * "Descanso longo feito" on the player's "Ficha" while the window to prepare spells is open (`prepare_open`), with
 * "Preparar magias"; the button is dashed while `can_prepare_spells` says no (a combat). After a save it says so.
 */
@Component({
  selector: 'app-prepare-notice',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [MatButtonModule, MatIconModule],
  templateUrl: './prepare-notice.html',
  styleUrl: './prepare-notice.scss',
})
export class PrepareNotice {
  private readonly client = inject(PreparedSpellsClient);
  private readonly dialog = inject(MatDialog);
  private readonly bottomSheet = inject(MatBottomSheet);
  private readonly injector = inject(Injector);
  private readonly savedLine = viewChild<ElementRef<HTMLElement>>('savedLine');

  readonly campaignId = input.required<string>();
  readonly characterId = input.required<string>();
  readonly characterName = input.required<string>();
  readonly open = input.required<boolean>();
  /** The combat's status, 0 without one: `can_prepare_spells` is read again when it changes. */
  readonly combatStatus = input(0);
  /** Whether the character is among the combatants: they can enter or leave a running combat. */
  readonly fighting = input(false);

  protected readonly savedWords = PREPARED_SAVED;
  protected readonly saved = signal(false);
  private readonly may = signal<boolean | null>(null);
  protected readonly off = computed(() => this.may() === false);
  private reads = 0;

  constructor() {
    // A window that opens is a new long rest: the last save is old news.
    effect(() => {
      if (this.open()) {
        untracked(() => this.saved.set(false));
      }
    });
    effect(() => {
      const open = this.open();
      this.combatStatus();
      this.fighting();
      const campaignId = this.campaignId();
      const characterId = this.characterId();
      untracked(() => void this.read(open, campaignId, characterId));
    });
  }

  private async read(open: boolean, campaignId: string, characterId: string): Promise<void> {
    const seq = ++this.reads;
    if (!open) {
      this.may.set(null);
      return;
    }
    // A failed read leaves the button on: the sheet itself says why it is refused.
    const may = await this.client.mayPrepare(campaignId, characterId).catch(() => null);
    if (seq === this.reads) {
      this.may.set(may);
    }
  }

  protected prepare(): void {
    if (this.off()) {
      return;
    }
    openPrepareSpells(this.dialog, this.bottomSheet, {
      campaignId: this.campaignId(),
      characterId: this.characterId(),
      characterName: this.characterName(),
      isMaster: false,
    }).subscribe((result) => {
      if (result === 'saved') {
        this.saved.set(true);
        // The button that opened the sheet is gone: the focus goes to what took its place.
        afterNextRender(() => focusWithRing(this.savedLine()?.nativeElement), {
          injector: this.injector,
        });
      }
    });
  }
}
