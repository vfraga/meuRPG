import { ChangeDetectionStrategy, Component, inject } from '@angular/core';
import { MAT_DIALOG_DATA, MatDialog, MatDialogRef } from '@angular/material/dialog';
import { MatIconModule } from '@angular/material/icon';
import type { Observable } from 'rxjs';

import type { MasterRuleWarning } from '../../../gen/meurpg/play/v1/rule_warning_pb';
import { type RuleRow, ruleRows, type RuleSubject } from '../../core/combat/rule-warning';
import { EconomyMark } from '../economy-shapes/economy-shapes';
import { PHONE_QUERY } from '../map-view/media-query';
import { PairFoot } from '../pair-foot/pair-foot';
import { SheetFrame } from '../sheet/sheet-frame/sheet-frame';

export interface RuleWarningData {
  readonly title: string;
  readonly subtitle: string;
  readonly rows: readonly RuleRow[];
  /** "Se você seguir, o registro guarda a regra. Só você vê." */
  readonly quiet: string;
  /** Laid out as a phone's bottom sheet: the frame draws its grab bar. */
  readonly sheet: boolean;
}

/** The dialog's words for a warning. */
export function ruleWarningData(
  warning: MasterRuleWarning,
  subject: RuleSubject,
  sheet: boolean,
): RuleWarningData {
  const many = warning.rules.length > 1;
  const who = subject.actingFor ? `Só você e o dono de ${subject.actingFor} veem.` : 'Só você vê.';
  return {
    title: many ? `Isso quebra ${warning.rules.length} regras` : 'Isso quebra uma regra',
    subtitle: subject.subtitle,
    rows: ruleRows(warning, subject),
    quiet: `Se você seguir, o registro guarda ${many ? 'as regras' : 'a regra'}. ${who}`,
    sheet,
  };
}

/**
 * Opens the master's warning: an alert dialog that only "Cancelar" (and Esc) or "Fazer mesmo assim" close. On a phone it is
 * a dialog laid out as a bottom sheet, because a second bottom sheet would close the one under it and lose its choices.
 * It answers `true` only on a yes; nothing is sent from here.
 */
export function openRuleWarning(
  dialog: MatDialog,
  warning: MasterRuleWarning,
  subject: RuleSubject,
): Observable<boolean | undefined> {
  const phone = typeof matchMedia === 'function' && matchMedia(PHONE_QUERY).matches;
  return dialog
    .open<RuleWarningSheet, RuleWarningData, boolean>(RuleWarningSheet, {
      data: ruleWarningData(warning, subject, phone),
      ...(phone
        ? {
            width: '100vw',
            maxWidth: '100vw',
            maxHeight: 'calc(100dvh - 24px)',
            position: { bottom: '0' },
            panelClass: ['mr-sheet-over', 'mr-sheet-over--framed'],
          }
        : { width: '440px', maxWidth: 'calc(100vw - 32px)', maxHeight: '92dvh' }),
      role: 'alertdialog',
      ariaLabelledBy: 'rule-warning-t',
      ariaDescribedBy: 'rule-warning-list',
      autoFocus: '[data-initial-focus]',
      disableClose: true,
    })
    .afterClosed();
}

/** The warning itself: the rules the call breaks, who will see them in the log, and the two ways out. */
@Component({
  selector: 'app-rule-warning-sheet',
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [EconomyMark, MatIconModule, PairFoot, SheetFrame],
  template: `
    <app-sheet-frame icon="gavel" [title]="data.title" [subtitle]="data.subtitle" titleId="rule-warning-t" [phone]="data.sheet" [closable]="false" [focusableBody]="true">
      <ul class="rules" id="rule-warning-list">
        @for (row of data.rows; track row.rule) {
          <li class="mr-notice mr-notice--warning">
            @if (row.economy) {
              <app-economy-mark class="rules__shape" [kind]="row.economy" [spent]="true" />
            } @else if (row.icon) {
              <mat-icon aria-hidden="true">{{ row.icon }}</mat-icon>
            }
            <div class="rules__said">
              <strong>{{ row.text }}</strong>
              @for (line of row.lines; track $index) {
                <span class="rules__line"><span>{{ line.left }}</span> <b>{{ line.right }}</b></span>
              }
            </div>
          </li>
        }
      </ul>
      <p class="quiet"><mat-icon aria-hidden="true">visibility</mat-icon><span>{{ data.quiet }}</span></p>
      <div foot data-confirm>
        <app-pair-foot [safe]="true" [cancelFirstWhenStacked]="true" cancelLabel="Cancelar" confirmLabel="Fazer mesmo assim" (cancel)="close(false)" (confirm)="close(true)" />
      </div>
    </app-sheet-frame>
  `,
  styleUrl: './rule-warning-sheet.scss',
  host: { '(keydown.escape)': 'close(false)' },
})
export class RuleWarningSheet {
  private readonly ref = inject<MatDialogRef<RuleWarningSheet, boolean>>(MatDialogRef);
  protected readonly data = inject<RuleWarningData>(MAT_DIALOG_DATA);

  protected close(confirmed: boolean): void {
    this.ref.close(confirmed);
  }
}
