import { Directive } from '@angular/core';
import { classes } from '@spartan-ng/helm/utils';
import { provideScrollbarOptions } from 'ngx-scrollbar';

@Directive({
  selector: 'ng-scrollbar[hlm],ng-scrollbar[hlmScrollbar]',
  exportAs: 'hlmScrollArea',
  providers: [provideScrollbarOptions({ visibility: 'hover' })],
  host: {
    'data-slot': 'scroll-area',
    '[style.--scrollbar-thumb-color]': '"var(--stone-300)"',
    '[style.--scrollbar-thumb-hover-color]': '"var(--stone-400)"',
    '[style.--scrollbar-track-color]': '"transparent"',
    '[style.--scrollbar-track-thickness]': '"0.625rem"',
    '[style.--scrollbar-track-offset]': '"1.5px"',
  },
})
export class HlmScrollArea {
  constructor() {
    // NammaTN re-skin: thumb = the app's slim stone scrollbar (src/styles.css).
    classes(() => 'rounded-ds-sm [--scrollbar-thumb-shape:9999px] block');
  }
}
