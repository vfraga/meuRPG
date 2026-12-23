import { TestBed } from '@angular/core/testing';
import { MatDialog } from '@angular/material/dialog';
import { create } from '@bufbuild/protobuf';
import { Code, ConnectError } from '@connectrpc/connect';
import { of } from 'rxjs';
import { vi } from 'vitest';

import {
  MasterRule,
  type MasterRuleBreak,
  MasterRuleBreakSchema,
  MasterRuleWarningSchema,
} from '../../../gen/meurpg/play/v1/rule_warning_pb';
import type { MasterWarning } from './master-warning';
import type { RuleWarningData } from './rule-warning-sheet';

/** The refusal the server gives a master's call that breaks `rules`: for specs. */
export function warningError(
  rules: readonly MasterRule[],
  breaks: readonly Partial<Omit<MasterRuleBreak, '$typeName' | '$unknown'>>[] = [],
): ConnectError {
  return new ConnectError('rule', Code.FailedPrecondition, undefined, [
    {
      desc: MasterRuleWarningSchema,
      value: create(MasterRuleWarningSchema, {
        rules: [...rules],
        breaks: breaks.map((b) => create(MasterRuleBreakSchema, b)),
      }),
    },
  ]);
}

/** A catch that sends once and never asks, for a spec of a class that takes the service. */
export const UNWARNED = {
  send: <T>(
    _subject: unknown,
    key: string,
    send: (rules: MasterRule[] | undefined, key: string) => Promise<T>,
  ) => send(undefined, key),
} as unknown as MasterWarning;

/** What the dialog is answered, one per warning, for a spec of a caller: `opened` has what each dialog drew. */
export function answerWarnings(...answers: boolean[]) {
  const opened: RuleWarningData[] = [];
  const open = vi.spyOn(TestBed.inject(MatDialog), 'open').mockImplementation((_c, config) => {
    opened.push(config!.data as RuleWarningData);
    return { afterClosed: () => of(answers.shift() ?? false) } as never;
  });
  return { open, opened };
}
