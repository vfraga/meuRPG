import { signal } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { By } from '@angular/platform-browser';
import { describe, expect, it } from 'vitest';

import { encounter } from '../../../core/combat/combat-testing';
import { CombatMapCard } from './combat-map-card/combat-map-card';
import { CombatMasterMap, type CombatMasterMapReads } from './combat-master-map';

describe('CombatMasterMap', () => {
  it('hands the grapples in force to the map', () => {
    const grapples = [{ grapplerId: 'h', grappledId: 't' }];
    const none = () => null;
    const empty = () => [];
    const reads = {
      image: () => ({ url: '', width: 100, height: 100 }),
      mapName: () => 'A caverna',
      layers: none,
      moves: {
        masterReach: none,
        reachSwitch: () => false,
        ways: { ofMaster: empty },
        forcedMove: () => false,
        forcedNote: () => '',
        overAsk: none,
        space: { refused: none, squeezed: () => '', grapples: () => grapples },
      },
      offerMarks: empty,
      offers: { marks: none },
      targeting: { mode: { marks: none, mapNote: none } },
      acting: none,
      sunPainting: signal(false),
      mapAim: signal(null),
      unplaced: empty,
    } as unknown as CombatMasterMapReads;
    const fixture = TestBed.createComponent(CombatMasterMap);
    fixture.componentRef.setInput('reads', reads);
    fixture.componentRef.setInput('encounter', encounter());
    fixture.detectChanges();
    const card = fixture.debugElement.query(By.directive(CombatMapCard));
    expect(card.componentInstance.grapples()).toEqual(grapples);
  });
});
