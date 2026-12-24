import { NgTemplateOutlet } from '@angular/common';
import { MatButtonModule } from '@angular/material/button';
import { MatIconModule } from '@angular/material/icon';
import { InspirationCard } from './inspiration-card/inspiration-card';
import { CombatSummary } from './combat-summary/combat-summary';
import { MovePage } from './move-page/move-page';
import { CombatMasterPage } from './combat-master-page';
import { CombatPlayerBoard } from './combat-player-board';
import { CombatPlayerTurn } from './combat-player-turn';
import { PlayerInitiative } from './player-initiative/player-initiative';
import { MapTab } from './map-tabs/map-tab';

/** The components, directives and pipes the combat screen's template uses. */
export const COMBAT_VIEW_IMPORTS = [
  NgTemplateOutlet,
  MapTab,
  InspirationCard,
  CombatSummary,
  MatButtonModule,
  MatIconModule,
  MovePage,
  CombatMasterPage,
  CombatPlayerBoard,
  CombatPlayerTurn,
  PlayerInitiative,
];
