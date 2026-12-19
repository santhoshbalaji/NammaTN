import { ChangeDetectionStrategy, Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { afterEach, describe, expect, it } from 'vitest';
import { StatTileComponent } from './stat-tile.component';

// Step 3a: district-profile tiles sit in a fixed grid, where long (Tamil)
// labels must wrap instead of overflowing the tile.

@Component({
  imports: [StatTileComponent],
  changeDetection: ChangeDetectionStrategy.OnPush,
  template: `
    <ui-stat-tile id="plain" [value]="4" label="Taluks" />
    <ui-stat-tile id="wrap" wrap [value]="2" label="வருவாய் கோட்டங்கள்" />
  `,
})
class WrapHost {}

afterEach(() => TestBed.resetTestingModule());

describe('ui-stat-tile wrap', () => {
  it('opts a tile into wrapping labels; the default stays nowrap', () => {
    const f = TestBed.createComponent(WrapHost);
    f.detectChanges();
    const el = f.nativeElement as HTMLElement;
    expect(el.querySelector('#plain')!.classList.contains('ui-st--wrap')).toBe(false);
    expect(el.querySelector('#wrap')!.classList.contains('ui-st--wrap')).toBe(true);
    expect(el.querySelector('#wrap .ui-st-lbl')!.textContent).toBe('வருவாய் கோட்டங்கள்');
  });
});
