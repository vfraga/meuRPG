import { type ComponentType } from '@angular/cdk/portal';
import { inject, type WritableSignal } from '@angular/core';
import {
  MAT_BOTTOM_SHEET_DATA,
  MatBottomSheet,
  type MatBottomSheetConfig,
  MatBottomSheetRef,
} from '@angular/material/bottom-sheet';
import { MAT_DIALOG_DATA, MatDialog, MatDialogRef } from '@angular/material/dialog';
import type { Observable, Observer } from 'rxjs';

import { PHONE_QUERY } from '../map-view/media-query';

/** What a sheet or dialog is opened with: one config for both containers. */
export interface SheetConfig<D> {
  data: D;
  ariaLabel: string;
  labelledBy?: string;
  /** `openSheet` on a phone is named by `labelledBy` too (by default it keeps `ariaLabel` there). */
  titleOnPhone?: boolean;
  width?: string;
  tall?: boolean;
  /** The bottom sheet's own panel class, instead of `mr-sheet` / `mr-sheet-tall` (a sheet with its own distance from the top). */
  panelClass?: string;
  /** An alert that must be answered (Escudo): Esc and the backdrop do not close it. */
  alert?: boolean;
  /** A form's first field (a CSS selector inside the sheet), instead of the title. */
  focus?: string;
  /** `false`: the sheet does not put the focus back on its opener when it closes (the opener does it,
   * with the focus ring: the browser draws none for a focus a dialog restores). */
  restoreFocus?: boolean;
  /** `false`: the sheet closes itself after a navigation, so it can ask first (`asksInSheet`). */
  closeOnNavigation?: boolean;
}

/**
 * The phone's half of `openSheet`: the bottom sheet, its reference returned (a caller that must close it from outside needs it).
 * With `labelledBy` the sheet is named by that element's id (its title) and not by `ariaLabel`.
 */
export function openBottomSheet<C, D, R>(
  bottomSheet: MatBottomSheet,
  component: ComponentType<C>,
  config: SheetConfig<D>,
): MatBottomSheetRef<C, R> {
  return bottomSheet.open<C, D, R>(component, {
    data: config.data,
    ariaLabel: config.labelledBy ? undefined : config.ariaLabel,
    // The title first (README-A): a stray Enter can't roll or confirm.
    // An alert starts on its safe button (`data-initial-focus`), the others on the title.
    autoFocus: config.alert ? '[data-initial-focus]' : (config.focus ?? 'first-heading'),
    panelClass: config.panelClass ?? (config.tall ? 'mr-sheet-tall' : 'mr-sheet'),
    disableClose: config.alert,
    restoreFocus: config.restoreFocus ?? true,
    closeOnNavigation: config.closeOnNavigation ?? true,
    // MatBottomSheet hands its whole config to the CDK dialog, which knows `role` and `ariaLabelledBy`;
    // the sheet's own type does not list them.
    ...(config.labelledBy ? { ariaLabelledBy: config.labelledBy } : {}),
    ...(config.alert ? { role: 'alertdialog' } : {}),
  } as MatBottomSheetConfig<D>);
}

/** The other half of `openSheet`: the dialog. A sheet asks its own question with it, on a phone too: only one bottom sheet is open at a time. */
export function openDialog<C, D, R>(
  dialog: MatDialog,
  component: ComponentType<C>,
  config: SheetConfig<D>,
): Observable<R | undefined> {
  return dialog
    .open<C, D, R>(component, {
      data: config.data,
      width: config.width ?? '480px',
      maxWidth: 'calc(100vw - 32px)',
      maxHeight: '92dvh',
      ariaLabelledBy: config.labelledBy,
      ariaLabel: config.labelledBy ? undefined : config.ariaLabel,
      autoFocus: config.alert ? '[data-initial-focus]' : (config.focus ?? 'first-heading'),
      disableClose: config.alert,
      restoreFocus: config.restoreFocus ?? true,
      closeOnNavigation: config.closeOnNavigation ?? true,
      role: config.alert ? 'alertdialog' : 'dialog',
    })
    .afterClosed();
}

/**
 * One component, two containers (the pattern of "Ajustar", E5-05): the
 * attack sheet, the NPC's "Dano/Cura" and the log are a bottom sheet on a
 * phone and a dialog from a tablet up. `openSheet` picks the container;
 * `injectSheet` is what the component asks inside it, for its data and for
 * closing, without caring which one it is in.
 */
export function openSheet<C, D, R>(
  dialog: MatDialog,
  bottomSheet: MatBottomSheet,
  component: ComponentType<C>,
  config: SheetConfig<D>,
): Observable<R | undefined> {
  const phone = typeof matchMedia === 'function' && matchMedia(PHONE_QUERY).matches;
  if (phone) {
    // The existing sheets keep their aria-label on a phone; a sheet that asks for it calls `openBottomSheet` itself.
    return openBottomSheet<C, D, R>(bottomSheet, component, {
      ...config,
      labelledBy: config.titleOnPhone ? config.labelledBy : undefined,
    }).afterDismissed();
  }
  return openDialog<C, D, R>(dialog, component, config);
}

/**
 * Raises `open` while a sheet is up and lowers it when the sheet closes or fails: a flag left up by a failed sheet
 * would keep every later sheet of its kind from opening. `observer` hears the same events after the flag is lowered.
 */
export function trackOpen<R>(
  open: WritableSignal<boolean>,
  sheet: Observable<R | undefined>,
  observer: Partial<Observer<R | undefined>> = {},
): void {
  open.set(true);
  sheet.subscribe({
    next: (result) => observer.next?.(result),
    complete: () => {
      open.set(false);
      observer.complete?.();
    },
    error: (err: unknown) => {
      open.set(false);
      observer.error?.(err);
    },
  });
}

export interface SheetHandle<D, R> {
  readonly data: D;
  /** True in the phone's bottom sheet: it draws its grab bar. */
  readonly inSheet: boolean;
  close(result?: R): void;
  /** While locked, Esc and a click on the backdrop do not dismiss the sheet (a request is in the air). Unlocking puts back what the
   * sheet was opened with: an alert that must be answered stays so. */
  lock(locked: boolean): void;
  /** An alert whose question was answered: from now on Esc and the backdrop close it (a lock still holds them back). */
  allowDismiss(): void;
  /** The question is back: the sheet dismisses again only as it was opened. */
  restoreDismiss(): void;
}

export function injectSheet<D, R = void>(): SheetHandle<D, R> {
  const dialogRef = inject<MatDialogRef<unknown, R>>(MatDialogRef, { optional: true });
  const sheetRef = inject<MatBottomSheetRef<unknown, R>>(MatBottomSheetRef, { optional: true });
  const data =
    inject<D | null>(MAT_DIALOG_DATA, { optional: true }) ?? inject<D>(MAT_BOTTOM_SHEET_DATA);
  const asOpened = dialogRef?.disableClose ?? sheetRef?.disableClose ?? false;
  let opened = asOpened;
  let locked = false;
  const hold = () => {
    const off = locked || opened;
    if (dialogRef) {
      dialogRef.disableClose = off;
    }
    if (sheetRef) {
      sheetRef.disableClose = off;
    }
  };
  return {
    data,
    inSheet: sheetRef !== null,
    close: (result) => {
      dialogRef?.close(result);
      sheetRef?.dismiss(result);
    },
    allowDismiss: () => {
      opened = false;
      hold();
    },
    restoreDismiss: () => {
      opened = asOpened;
      hold();
    },
    lock: (value) => {
      locked = value;
      hold();
    },
  };
}
