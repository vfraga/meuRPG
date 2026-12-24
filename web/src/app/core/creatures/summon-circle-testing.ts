import { type MessageInitShape, create } from '@bufbuild/protobuf';

import {
  type SummonCircle,
  SummonCircleSchema,
  type SummonOptionSchema,
} from '../../../gen/meurpg/characters/v1/characters_pb';

/** One circle of a spell's summon options, with what it may bring. */
export function summonCircle(
  circle: number,
  options: MessageInitShape<typeof SummonOptionSchema>[] = [],
): SummonCircle {
  return create(SummonCircleSchema, { circle, options });
}
