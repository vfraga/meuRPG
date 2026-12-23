import { type MessageInitShape, create } from '@bufbuild/protobuf';
import { timestampFromDate } from '@bufbuild/protobuf/wkt';

import {
  type OpenSceneInfo,
  OpenSceneInfoSchema,
  type SceneActionView,
  SceneActionViewSchema,
  type SceneAudienceView,
  SceneAudienceViewSchema,
  type SceneRoll,
  SceneRollSchema,
  type StageNpc,
  StageNpcSchema,
} from '../../../gen/meurpg/play/v1/scene_pb';
import {
  BonusDieSchema,
  DiceRollSchema,
  type HeldRollOffer,
  type LuckyOffer,
  LuckyOfferSchema,
} from '../../../gen/meurpg/play/v1/combat_pb';
import type { SceneDie } from './scene-client';

/**
 * Builders and a stand-in for the scene specs (never imported by the app
 * itself, so never bundled): the messages as the server sends them, and a
 * `SceneClient` that remembers its calls. Always built with `create`, so a new
 * field of the proto never leaves a spec with a hand-built object missing it.
 */
export function sceneAction(
  id: string,
  checkName: string,
  partial: MessageInitShape<typeof SceneActionViewSchema> = {},
): SceneActionView {
  return create(SceneActionViewSchema, { id, key: 'skill:x', checkName, ...partial });
}

export function sceneRoll(
  id: string,
  actionId: string,
  characterName: string,
  total: number,
  partial: {
    roll?: MessageInitShape<typeof DiceRollSchema>;
    passed?: boolean;
    attemptsLeft?: number;
    rolledAt?: Date;
    characterId?: string;
    bonusDice?: MessageInitShape<typeof BonusDieSchema>[];
    autoFailed?: boolean;
    autoFailReasonPt?: string;
  } = {},
): SceneRoll {
  const init: MessageInitShape<typeof SceneRollSchema> = {
    id,
    actionId,
    characterId: characterName.toLowerCase(),
    characterName,
    roll: { diceCount: 1, diceSides: 20, faces: [total - 1], modifier: 1, total },
    ...partial,
    rolledAt: timestampFromDate(partial.rolledAt ?? new Date(2026, 9, 3, 21, 14)),
  };
  return create(SceneRollSchema, init);
}

/**
 * An NPC on the stage as the server sends it. A player's entry has no
 * `characterId` (RN-20); the master's has one (`ch-<id>` unless given).
 */
export function stageNpc(
  id: string,
  name: string,
  partial: MessageInitShape<typeof StageNpcSchema> & { master?: boolean } = {},
): StageNpc {
  const { master, ...rest } = partial;
  return create(StageNpcSchema, {
    id,
    name,
    characterId: master ? `ch-${id}` : '',
    portraitUrl: '',
    speaking: false,
    ...rest,
  });
}

/** Who is in and out of the open scene as the master reads it: the names are the characters', the accounts `u-<name>`. */
export function sceneAudienceView(
  inside: readonly string[],
  outside: readonly string[] = [],
  everyone = false,
  joinedBySelf: readonly string[] = [],
): SceneAudienceView {
  const player = (name: string) => ({
    userId: `u-${name.toLowerCase()}`,
    characterId: `c-${name.toLowerCase()}`,
    characterName: name,
    joinedBySelf: joinedBySelf.includes(name),
  });
  return create(SceneAudienceViewSchema, {
    everyone,
    inside: inside.map(player),
    outside: outside.map(player),
  });
}

/** "A carroça tombada" as the master sees it: five actions with their DCs. */
export function masterScene(
  rolls: SceneRoll[] = [],
  stage: StageNpc[] = [],
  extra: MessageInitShape<typeof OpenSceneInfoSchema> = {},
): OpenSceneInfo {
  return create(OpenSceneInfoSchema, {
    stage,
    pointId: 'p1',
    name: 'A carroça tombada',
    description: 'Uma carroça de mercador tombada na estrada.',
    actions: [
      sceneAction('a1', 'Investigação', {
        name: 'Procurar pistas na carroça',
        dc: 12,
        maxAttempts: 1,
        key: 'skill:investigation',
      }),
      sceneAction('a2', 'Sobrevivência', {
        name: 'Seguir os rastros dos goblins',
        dc: 13,
        maxAttempts: 1,
      }),
      sceneAction('a3', 'Adestrar Animais', { name: 'Acalmar os cavalos', maxAttempts: 0 }),
      sceneAction('a4', 'Percepção', { maxAttempts: 3 }),
      sceneAction('a5', 'Teste de resistência de Constituição', {
        name: 'Resistir ao cheiro de fumaça',
        dc: 10,
        maxAttempts: 1,
        key: 'save:con',
      }),
    ],
    rolls,
    openedAt: timestampFromDate(new Date(2026, 9, 3, 21, 10)),
    ...extra,
  });
}

/** The same scene as Pensantus sees it: his bonuses, his attempts and, by default, no DC. */
/** The scene as a player out of it reads it when the master lets players join (C7-06): the name and `joinable`, nothing else. */
export function joinableScene(name = 'A taverna do Javali Cego'): OpenSceneInfo {
  return create(OpenSceneInfoSchema, { name, joinable: true });
}

export function playerScene(
  rolls: SceneRoll[] = [],
  stage: StageNpc[] = [],
  extra: MessageInitShape<typeof OpenSceneInfoSchema> = {},
): OpenSceneInfo {
  return create(OpenSceneInfoSchema, {
    stage,
    pointId: 'p1',
    name: 'A carroça tombada',
    description: 'Uma carroça de mercador tombada na estrada.',
    actions: [
      sceneAction('a1', 'Investigação', {
        name: 'Procurar pistas na carroça',
        bonus: 6,
        passive: 16,
        maxAttempts: 1,
        attemptsLeft: 1,
        key: 'skill:investigation',
      }),
      sceneAction('a2', 'Sobrevivência', {
        name: 'Seguir os rastros dos goblins',
        bonus: 1,
        maxAttempts: 1,
        attemptsLeft: 1,
      }),
      sceneAction('a3', 'Adestrar Animais', { name: 'Acalmar os cavalos', bonus: 1 }),
      sceneAction('a4', 'Percepção', {
        bonus: 1,
        passive: 11,
        maxAttempts: 3,
        attemptsLeft: 3,
        key: 'skill:perception',
      }),
      sceneAction('a5', 'Teste de resistência de Constituição', {
        name: 'Resistir ao cheiro de fumaça',
        bonus: 3,
        maxAttempts: 1,
        attemptsLeft: 1,
        key: 'save:con',
      }),
    ],
    rolls,
    openedAt: timestampFromDate(new Date(2026, 9, 3, 21, 10)),
    ...extra,
  });
}

/** A `SceneClient` over one scene: every call is recorded in `calls`. */
export class FakeSceneClient {
  scene: OpenSceneInfo | null = null;
  calls: string[] = [];
  failWith: unknown = null;
  /** The question `roll` answers with instead: the halfling's Lucky about a 1, or the Bardic Inspiration die's. */
  held: HeldRollOffer | null = null;
  /** The roll `roll` answers with. */
  made: SceneRoll = sceneRoll('r1', 'a1', 'Pensantus', 17, {
    roll: { diceCount: 1, diceSides: 20, faces: [11], modifier: 6, total: 17 },
  });

  /** The stage the stage calls answer with; `names` says who each NPC is. */
  stage: StageNpc[] = [];
  names: Record<string, string> = {};
  /** Holds the next stage call until `release` runs, to prove one write per NPC. */
  hold: Promise<void> | null = null;

  private record(call: string): void {
    this.calls.push(call);
    if (this.failWith) {
      throw this.failWith;
    }
  }

  async open(_campaignId: string, pointId: string): Promise<OpenSceneInfo> {
    this.record(`open ${pointId}`);
    return this.scene ?? masterScene();
  }

  async close(): Promise<void> {
    this.record('close');
  }

  async get(): Promise<OpenSceneInfo | null> {
    this.record('get');
    return this.scene;
  }

  /** What `join` answers with: the scene as the player who joined reads it. */
  joined: OpenSceneInfo | null = null;

  async join(): Promise<OpenSceneInfo> {
    this.record('join');
    return this.joined ?? playerScene();
  }

  async putOnStage(_campaignId: string, characterId: string): Promise<readonly StageNpc[]> {
    this.record(`put ${characterId}`);
    await this.hold;
    if (!this.stage.some((n) => n.characterId === characterId)) {
      this.stage = [
        ...this.stage,
        stageNpc(`s-${characterId}`, this.names[characterId] ?? characterId, {
          master: true,
          characterId,
        }),
      ];
    }
    return this.stage;
  }

  async takeOffStage(_campaignId: string, characterId: string): Promise<readonly StageNpc[]> {
    this.record(`take ${characterId}`);
    await this.hold;
    this.stage = this.stage.filter((n) => n.characterId !== characterId);
    return this.stage;
  }

  async setSpeaker(_campaignId: string, characterId: string): Promise<readonly StageNpc[]> {
    this.record(`speaker ${characterId || 'nobody'}`);
    await this.hold;
    this.stage = this.stage.map((n) => ({ ...n, speaking: n.characterId === characterId }));
    return this.stage;
  }

  async setStageNpcHidden(
    _campaignId: string,
    characterId: string,
    hidden: boolean,
  ): Promise<readonly StageNpc[]> {
    this.record(`${hidden ? 'hide' : 'show'} ${characterId}`);
    await this.hold;
    this.stage = this.stage.map((n) =>
      n.characterId === characterId ? { ...n, hidden, speaking: hidden ? false : n.speaking } : n,
    );
    return this.stage;
  }

  async setAudience(
    _campaignId: string,
    audience: { readonly everyone: true } | { readonly userIds: readonly string[] },
  ): Promise<OpenSceneInfo> {
    this.record(`audience ${'everyone' in audience ? 'everyone' : audience.userIds.join(',')}`);
    return this.scene ?? masterScene();
  }

  async setPlayersMayJoin(_campaignId: string, playersMayJoin: boolean): Promise<OpenSceneInfo> {
    this.record(`may-join ${playersMayJoin}`);
    return this.scene ?? masterScene();
  }

  async roll(
    _campaignId: string,
    actionId: string,
    die: SceneDie,
    key: string,
  ): Promise<SceneRoll | HeldRollOffer> {
    this.record(
      `roll ${actionId} ${'inApp' in die ? 'app' : 'face' in die ? die.face : die.faces.join(',')} ${key}`,
    );
    return this.held ?? this.made;
  }

  /** The scene `grantAttempt` answers with. */
  granted: OpenSceneInfo | null = null;

  async grantAttempt(
    _campaignId: string,
    actionId: string,
    characterId: string,
    key: string,
  ): Promise<OpenSceneInfo> {
    this.record(`grant ${actionId} ${characterId} ${key}`);
    return this.granted ?? masterScene();
  }
}

/** The question a roll asks when a halfling's d20 shows a 1 (Sortudo): the d20 rolled (both faces with advantage or
 * disadvantage), the die that shows the 1, the result not yet told. */
export function luckyOffer(faces: readonly number[] = [1], modifier = 6, counted = 0): LuckyOffer {
  return create(LuckyOfferSchema, {
    holdId: 'h1',
    luckyIndex: Math.max(0, faces.indexOf(1)),
    d20: {
      diceCount: faces.length,
      diceSides: 20,
      faces: [...faces],
      countedIndex: counted,
      modifier,
      total: (faces[counted] ?? 0) + modifier,
    },
  });
}
