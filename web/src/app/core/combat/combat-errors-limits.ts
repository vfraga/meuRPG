import {
  EncounterBlockedReason,
  type EncounterBlocked,
} from '../../../gen/meurpg/play/v1/combat_pb';
import { MasterRule } from '../../../gen/meurpg/play/v1/rule_warning_pb';

/** The rules a grapple breaks, in the master's warning: too big for a grapple by hand or for the attack that grapples, and an attack that already holds as many as it takes. */
export const GRIP_RULE_TEXT: readonly (readonly [MasterRule, string])[] = [
  [MasterRule.GRAPPLE_SIZE, 'Grande demais: no máximo um tamanho acima'],
  [MasterRule.ATTACK_GRAPPLE_SIZE, 'Grande demais para este ataque'],
  [MasterRule.ATTACK_ALREADY_HOLDS, 'Já segura outra criatura com este ataque'],
];

/** The refusals of an action of a stat block that is spent (the master and the controller of the creature read them), of armour changed in combat, of a mount that cannot be marked, mounted or dismounted now, of a feature whose target or choice is no longer valid and of a spell that lacks the duplicates' d20 or cannot go on a weapon, and of an attack that already holds as many as it takes: what is wrong and, but for the last, that nothing was spent. The refusal of an undo when something changed since the action is here too: nothing was undone. */
export const LIMITED_ACTION_BLOCKED_TEXT: ReadonlyMap<EncounterBlockedReason, string> = new Map([
  [
    EncounterBlockedReason.CREATURE_ACTION_RECHARGING,
    'Essa ação da criatura ainda não recarregou. Nada foi gasto.',
  ],
  [
    EncounterBlockedReason.CREATURE_ACTION_NO_USES_LEFT,
    'Essa ação da criatura não tem mais usos. Nada foi gasto.',
  ],
  [
    EncounterBlockedReason.UNDO_TARGET_CHANGED,
    'Não dá para desfazer: algo mudou em alguém depois dessa ação (os pontos de vida, ou um ajuste seu), e desfazer apagaria essa mudança. Nada foi desfeito.',
  ],
  [
    EncounterBlockedReason.ARMOR_IN_COMBAT,
    'Vestir ou tirar armadura leva minutos: não dá em pleno combate. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.ALREADY_MOUNTED,
    'Quem já está montado não monta de novo nem serve de montaria. Desmonte antes. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.MOUNT_TAKEN,
    'Essa montaria está carregando alguém. O cavaleiro desmonta antes. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.NOT_A_MOUNT,
    'Essa criatura não aceita ser montada. Peça ao mestre para marcá-la como montaria. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.MOUNT_TOO_SMALL,
    'A montaria precisa ser maior que quem monta. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.MOUNT_TOO_FAR,
    'A montaria está longe: monte até 1,5 m (um quadrado, na diagonal também). Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.MOUNT_MOVE_USED,
    'Só dá para montar ou desmontar uma vez por movimento. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.STAND_UP_FIRST,
    'Quem está derrubado só rasteja. Levante-se antes de saltar ou voar. Nada foi mudado.',
  ],
  [EncounterBlockedReason.HIT_RIDER_OVER, 'Esse efeito do acerto não vale mais. Nada foi mudado.'],
  [
    EncounterBlockedReason.MOUNTED,
    'Quem está montado anda com a montaria. Desmonte antes de andar sozinho. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.NO_ROOM_TO_DISMOUNT,
    'Não há quadrado livre ao lado da montaria para desmontar ali. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.MOUNT_ACTION_LIMITED,
    'Uma montaria que leva alguém só pode usar Disparada, Desengajar ou Esquivar. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.MOUNT_SAVE_PENDING,
    'O cavaleiro precisa do teste de Destreza para ficar na montaria. Nada foi mudado.',
  ],
  [
    EncounterBlockedReason.AMMUNITION_EMPTY,
    'Sem munição. Não sobrou munição desse tipo: o tiro não sai. Nada foi gasto.',
  ],
  [
    EncounterBlockedReason.TARGET_NOT_ADJACENT,
    'Quem recebe o item precisa estar a até 1,5 m de quem o dá, e os dois na luta ou os dois fora dela. Nada foi gasto.',
  ],
  [
    EncounterBlockedReason.ITEM_GONE,
    'Esse item não está mais na ficha: alguém já o usou ou o tirou. Nada foi gasto.',
  ],
  [EncounterBlockedReason.FEATURE_TARGET, 'O alvo saiu do alcance. Escolha outro alvo.'],
  [EncounterBlockedReason.FEATURE_CHOICE, 'Essa opção não vale mais. Escolha outra.'],
  [
    EncounterBlockedReason.DUPLICATE_ROLL_NEEDED,
    'O alvo tem reflexos: digite também o d20 dos reflexos. Nada foi gasto.',
  ],
  [
    EncounterBlockedReason.WEAPON_NOT_ELIGIBLE,
    'Esta arma não pode receber a magia. Nada foi gasto.',
  ],
  [
    EncounterBlockedReason.ATTACK_ALREADY_HOLDS,
    'Você já segura quem este ataque consegue segurar. Solte antes de atacar outra criatura.',
  ],
]);

/** The same refusal naming who changed (`labelOf` gives the name of a combatant on screen). */
export function undoChangedText(
  blocked: EncounterBlocked,
  labelOf: (id: string) => string | undefined,
): string {
  const names = [...new Set(blocked.combatantIds.map(labelOf))].filter((n): n is string => !!n);
  return names.length === 0
    ? (LIMITED_ACTION_BLOCKED_TEXT.get(blocked.reason) ?? '')
    : `Não dá para desfazer: algo mudou em ${names.join(', ')} depois dessa ação (os pontos de vida, ou um ajuste seu), e desfazer apagaria essa mudança. Nada foi desfeito.`;
}
