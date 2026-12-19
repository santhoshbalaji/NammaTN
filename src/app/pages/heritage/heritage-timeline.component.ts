import { Component, OnInit, computed, inject, signal, ChangeDetectionStrategy } from '@angular/core';
import { RouterLink } from '@angular/router';
import { LucideArrowRight, LucideMap } from '@lucide/angular';
import { HlmBadge } from '@spartan-ng/helm/badge';
import { HlmButton } from '@spartan-ng/helm/button';
import { HlmCard } from '@spartan-ng/helm/card';
import { HeritageService } from '../../core/heritage/heritage.service';
import { HERITAGE_ERAS, HeritageSummary, eraMeta } from '../../core/heritage/heritage.models';
import { MetaService } from '../../core/meta/meta.service';
import { BreadcrumbComponent } from '../../ui/detail/breadcrumb.component';
import { DetailPageComponent } from '../../ui/detail/detail-page.component';
import { injectDetailI18n } from '../../ui/detail/detail.i18n';
import { PageHeaderComponent } from '../../ui/page-header.component';

/** One era's narrative card — curated key moments, bilingual. */
interface EraStory {
  id: string;
  events: { text: string; textTa: string }[];
}

const ERA_STORIES: EraStory[] = [
  {
    id: 'sangam',
    events: [
      {
        text: 'The Sangam anthologies are composed in Madurai — among the oldest secular literature in any Indian language.',
        textTa: 'மதுரையில் சங்க இலக்கியங்கள் தோன்றுகின்றன — இந்திய மொழிகளின் மிகப் பழைமையான உலகியல் இலக்கியங்களில் ஒன்று.',
      },
      {
        text: 'Keeladi\'s brick city rises on the Vaigai; Tamil-Brahmi is scratched onto pots in everyday use.',
        textTa: 'வைகைக் கரையில் கீழடியின் செங்கல் நகரம் — அன்றாடப் பானைகளில் தமிழ்-பிராமி எழுத்து.',
      },
      {
        text: 'Pearl and pepper ships link Korkai and the Chera ports to Rome; Roman coins pile up inland at Karur.',
        textTa: 'கொற்கையும் சேரத் துறைமுகங்களும் ரோமுடன் முத்து-மிளகு வணிகம்; கரூரில் ரோமானிய நாணயங்கள்.',
      },
      {
        text: 'Karikala Chola throws the Kallanai across the Kaveri — it still waters the delta today.',
        textTa: 'கரிகால் சோழன் காவிரிக்கு குறுக்கே கல்லணை கட்டுகிறான் — இன்றும் அது டெல்டாவுக்கு நீரூட்டுகிறது.',
      },
    ],
  },
  {
    id: 'pallava',
    events: [
      {
        text: 'Mahendravarman I cuts the first cave temple at Mandagapattu — "without brick, timber, metal or mortar".',
        textTa: 'மகேந்திரவர்மன் மண்டகப்பட்டில் முதல் குடைவரைக் கோயிலை வெட்டுகிறான் — "செங்கல், மரம், உலோகம், சாந்து இன்றி".',
      },
      {
        text: 'Mamallapuram becomes a port of monuments: the Rathas, Arjuna\'s Penance, then the structural Shore Temple.',
        textTa: 'மாமல்லபுரம் சிற்பத் துறைமுகமாகிறது: ரதங்கள், அர்ச்சுனன் தபசு, பின் கடற்கரைக் கோயில்.',
      },
      {
        text: 'Kanchipuram flourishes as capital and university town — "the best of cities" to visiting scholars.',
        textTa: 'தலைநகரும் கல்வி நகரமுமாக காஞ்சிபுரம் சிறக்கிறது.',
      },
    ],
  },
  {
    id: 'chola',
    events: [
      {
        text: 'At Uthiramerur (c. 920 CE), ballot-pot rules for village elections are carved in stone — eligibility, audit, recall.',
        textTa: 'உத்திரமேரூரில் (சுமார் 920) குடவோலைத் தேர்தல் விதிகள் கல்லில் வெட்டப்படுகின்றன — தகுதி, தணிக்கை, திரும்பப்பெறுதல்.',
      },
      {
        text: 'Rajaraja I completes the Brihadisvara in 1010 CE; his son Rajendra reaches the Ganga and sends fleets to Srivijaya.',
        textTa: '1010-இல் ராஜராஜன் தஞ்சைப் பெருங்கோயிலை நிறைவு செய்கிறான்; ராஜேந்திரன் கங்கை வரை சென்று கடல்கடந்து ஸ்ரீவிஜயம் வரை படையெடுக்கிறான்.',
      },
      {
        text: 'Chola bronze-casting reaches its peak — the Nataraja becomes one of the most celebrated forms in world art.',
        textTa: 'சோழர் வெண்கலச் சிற்பம் உச்சம் தொடுகிறது — நடராஜர் உலகக் கலையின் தலைசிறந்த வடிவங்களில் ஒன்றாகிறது.',
      },
    ],
  },
  {
    id: 'pandya',
    events: [
      {
        text: 'Madurai anchors Pandya power for over a millennium, growing around the Meenakshi shrine.',
        textTa: 'மீனாட்சி கோயிலைச் சுற்றி வளர்ந்த மதுரை, ஆயிரம் ஆண்டுகளுக்கும் மேல் பாண்டியர் ஆட்சியின் மையம்.',
      },
      {
        text: 'The later Pandyas preside over a golden age of trade; Marco Polo, visiting in the 1290s, calls the kingdom among the richest he has seen.',
        textTa: '1290-களில் வந்த மார்க்கோ போலோ, பாண்டிய நாட்டைத் தான் கண்ட மிக வளமான நாடுகளில் ஒன்று என்கிறார்.',
      },
      {
        text: 'Jain monks leave rock-cut beds and murals at Sittanavasal and Kazhugumalai.',
        textTa: 'சித்தன்னவாசலிலும் கழுகுமலையிலும் சமணத் துறவிகளின் படுகைகளும் ஓவியங்களும்.',
      },
    ],
  },
  {
    id: 'nayak',
    events: [
      {
        text: 'Vijayanagara governors become the Nayak dynasties of Madurai, Thanjavur and Gingee.',
        textTa: 'விஜயநகர ஆளுநர்கள் மதுரை, தஞ்சை, செஞ்சி நாயக்கர் அரசுகளாக உருவெடுக்கின்றனர்.',
      },
      {
        text: 'Thirumalai Nayak raises his palace in 1636; Madurai\'s Meenakshi complex takes its present towering form.',
        textTa: '1636-இல் திருமலை நாயக்கர் மகால்; மீனாட்சி கோயில் இன்றைய கோபுர வடிவம் பெறுகிறது.',
      },
      {
        text: 'Thanjavur\'s Maratha court builds the Saraswathi Mahal into one of Asia\'s great manuscript libraries.',
        textTa: 'தஞ்சை மராட்டிய அரசவை சரசுவதி மகாலை ஆசியாவின் தலைசிறந்த சுவடி நூலகங்களில் ஒன்றாக்குகிறது.',
      },
    ],
  },
  {
    id: 'colonial',
    events: [
      {
        text: 'Fort St. George rises in 1644 and Madras grows around it; in 1712 Tranquebar prints the first Tamil books.',
        textTa: '1644-இல் புனித ஜார்ஜ் கோட்டை, அதைச் சுற்றி சென்னை; 1712-இல் தரங்கம்பாடியில் முதல் தமிழ் அச்சு நூல்கள்.',
      },
      {
        text: 'The Vellore Mutiny of 1806 foreshadows 1857; V.O. Chidambaram sails Swadeshi ships; Bharathiyar sings of freedom.',
        textTa: '1806 வேலூர் புரட்சி; வ.உ.சி.யின் சுதேசிக் கப்பல்கள்; பாரதியின் விடுதலைப் பாடல்கள்.',
      },
      {
        text: 'Railways stitch the Presidency together — Chennai Central (1873), the Nilgiri rack railway (1908).',
        textTa: 'இருப்புப்பாதைகள் மாகாணத்தை இணைக்கின்றன — சென்னை சென்ட்ரல் (1873), நீலகிரி மலை இரயில் (1908).',
      },
    ],
  },
  {
    id: 'modern',
    events: [
      {
        text: 'Madras State becomes Tamil Nadu in 1969; the Dravidian decades build a welfare model studied across India.',
        textTa: '1969-இல் சென்னை மாநிலம் தமிழ்நாடாகிறது; திராவிட ஆட்சிக் காலம் நாடு போற்றும் நலத்திட்ட மாதிரியை உருவாக்குகிறது.',
      },
      {
        text: 'Thiruvalluvar rises 133 feet over Kanyakumari (2000) — one foot for each chapter of the Kural.',
        textTa: 'கன்னியாகுமரியில் 133 அடி திருவள்ளுவர் (2000) — குறளின் ஒவ்வோர் அதிகாரத்திற்கும் ஓர் அடி.',
      },
      {
        text: 'Keeladi\'s trenches (2015– ) push Tamil urban history back centuries — the state\'s oldest era becomes its newest discovery.',
        textTa: 'கீழடி அகழ்வுகள் (2015–) தமிழ் நகர வரலாற்றை நூற்றாண்டுகள் பின்னகர்த்துகின்றன.',
      },
    ],
  },
];

@Component({
  selector: 'app-heritage-timeline',
  standalone: true,
  imports: [RouterLink, BreadcrumbComponent, DetailPageComponent, PageHeaderComponent, HlmBadge, HlmButton, HlmCard, LucideArrowRight, LucideMap],
  templateUrl: './heritage-timeline.component.html',
  changeDetection: ChangeDetectionStrategy.OnPush,
  styleUrl: './heritage-timeline.component.css',
})
export class HeritageTimelineComponent implements OnInit {
  private readonly service = inject(HeritageService);
  private readonly meta = inject(MetaService);
  readonly i18n = injectDetailI18n();

  readonly eras = HERITAGE_ERAS.filter((e) => e.id !== 'natural');
  readonly eraMeta = eraMeta;
  readonly stories = ERA_STORIES;

  summary = signal<HeritageSummary | null>(null);

  readonly countByEra = computed(() => {
    const m = new Map<string, number>();
    for (const e of this.summary()?.byEra ?? []) m.set(e.era, e.count);
    return m;
  });

  ngOnInit(): void {
    this.meta.set({
      title: this.i18n.t('Tamil Nadu through time'),
      description: this.i18n.t(
        'Two thousand years in one scroll — the Sangam age, Pallavas, Cholas, Pandyas, Nayaks, the colonial centuries and modern Tamil Nadu, each linked to the monuments it left behind.',
      ),
    });
    this.service.summary().subscribe({ next: (s) => this.summary.set(s), error: () => {} });
  }

  eraLabel(e: { label: string; labelTa: string }): string {
    return this.i18n.lang() === 'ta' ? e.labelTa : e.label;
  }

  storyFor(eraId: string): EraStory | undefined {
    return this.stories.find((s) => s.id === eraId);
  }
}
