import { formatMeters, squaresToMeters } from '../units';
import type { SpaceState } from './space';

/** The line under the master's map about the space of a big creature: its icon, its look and its words (the bold start, then the rest). */
export interface SpaceLine {
  readonly icon: 'check' | 'block' | 'compress';
  readonly look: 'neutral' | 'danger' | 'warning';
  readonly strong: string;
  readonly rest: string;
}

/** "3 m por 3 m": the space of a side, in the table's meters. */
function sizeText(side: number): string {
  const metres = formatMeters(squaresToMeters(side));
  return `${metres} por ${metres}`;
}

/** "Ubaldo está", "A e B estão", "A, B e C estão". */
function areThere(who: readonly string[]): string {
  if (who.length === 1) {
    return `${who[0]} está`;
  }
  return `${who.slice(0, -1).join(', ')} e ${who[who.length - 1]} estão`;
}

function refused(why: string, name: string, side: number): SpaceLine {
  return {
    icon: 'block',
    look: 'danger',
    strong: `Não cabe aqui: ${why}.`,
    rest: ` ${name} ocupa ${sizeText(side)}.`,
  };
}

export function spaceLine(
  state: SpaceState,
  name: string,
  side: number,
  who: readonly string[],
): SpaceLine {
  const takes = `${name} ocupa ${sizeText(side)}`;
  switch (state) {
    case 'free':
      return {
        icon: 'check',
        look: 'neutral',
        strong: `${takes}.`,
        rest: ' Solte para colocar aqui.',
      };
    case 'edge':
      return {
        icon: 'check',
        look: 'neutral',
        strong: takes,
        rest: ' e encosta na borda do mapa. Solte para colocar aqui.',
      };
    case 'taken':
      // A refusal that names nobody keeps the sentence of a square that is taken.
      return who.length > 0
        ? refused(`${areThere(who)} nesse espaço`, name, side)
        : { icon: 'block', look: 'danger', strong: 'Ocupado: escolha outro quadrado.', rest: '' };
    case 'wall':
      return refused('há uma parede nesse espaço', name, side);
    case 'offMap':
      return refused('o espaço passa da borda do mapa', name, side);
    case 'squeezed':
      return {
        icon: 'compress',
        look: 'warning',
        strong: 'Aqui só cabe espremendo-se.',
        rest: ` ${takes}. Solte para colocar.`,
      };
  }
}

/** What the line says after a drop that ends squeezed. */
export function squeezedLine(name: string): SpaceLine {
  return {
    icon: 'compress',
    look: 'warning',
    strong: `${name}: Espremido.`,
    rest: ' Move-se pelo dobro, ataca com desvantagem e sofre ataques com vantagem.',
  };
}
