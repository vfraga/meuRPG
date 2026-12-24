import { create } from '@bufbuild/protobuf';
import { describe, expect, it } from 'vitest';

import { CharacterVitalsSchema } from '../../../gen/meurpg/play/v1/play_pb';
import { toVitalsVm } from './live-vitals-map';

describe('toVitalsVm', () => {
  it('keeps the floor an effect puts under the armor class', () => {
    expect(toVitalsVm(create(CharacterVitalsSchema, { armorClassMin: 16 })).armorClassMin).toBe(16);
  });
});
