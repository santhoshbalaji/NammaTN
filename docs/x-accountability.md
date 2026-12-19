# X accountability: citizen-posted, official-tagged threads

Department officials, ministers and MLAs have not onboarded to NammaTN, but most
of them are active on X. This feature turns each public report into a public X
thread that tags the responsible office-holders and escalates when the issue
stays unresolved. The thread is then tracked on the report's page.

## The rule that shapes the design

X's [automation rules](https://help.x.com/en/rules-and-policies/x-automation)
forbid **automated, unsolicited @mentions** sent through the API. An earlier
prototype (an API publisher on a NammaTN account) could therefore never tag an
official without that official first asking to be tagged, which defeats the
purpose. It is archived on the local branch `archive/local-wip-2026-11-04`.

**NammaTN never posts to X.** The citizen presses *Post* in X's own composer
(a web intent: `https://x.com/intent/post?text=…&url=…&in_reply_to=…`) from
**their own account**. Tagging officials is then ordinary user speech. There is
no X API key, no OAuth token, no posting cost, and no NammaTN account to suspend.

## Flow

1. **Issue page → "Hold officials accountable on X".** Eligible reports are
   public, non-confidential, not sensitive (women-safety, crime, corruption,
   mining), not disputed and with no open moderation flags. They get a draft
   with the responsible officials pre-tagged (English or Tamil, following the
   UI language). The citizen can edit it. A counter applies X's weighted
   280-character budget, with the link counted as 23.
2. **Post on X** opens the composer. The citizen posts, then **pastes the post
   link back**. The backend checks it through X's free public oEmbed endpoint
   (`publish.x.com/oembed`): the post must be public, the author must match the
   link, and the post must link to this report (t.co links are resolved with a
   single HEAD). Duplicates are rejected.
3. **Escalation ladder** (days since the report was filed). Each follow-up is
   pre-filled as a reply in the reporter's thread (`in_reply_to`):

   | Stage | When | Tagged |
   | --- | --- | --- |
   | First post | day 0 | responsible office(s) (ward/ULB → district → state, by department) + constituency MLA |
   | Follow-up | day 7 | same |
   | Minister | day 14 | department minister(s) + District Collector + office + MLA |
   | CM's Office | day 30 | CM's Office + minister + office + MLA |
   | Resolved | when the fix is community-verified | office + MLA (thank-you) |

   A missed stage is skipped: a 20-day-old report with only a first post goes
   straight to the minister. The reporter gets **one in-app/push reminder per
   stage** (`x_escalation_due`) once they have posted.
4. **Supporters.** Signed-in non-reporters get an "I'm affected too" draft with
   the current stage's tags. Their posts are recorded as `supporter`.
5. **Official responses.** Anyone signed in can paste the link to an official's
   reply. It is accepted only when the author is a known official account
   (directory agency or office-holder, verified or candidate). The reporter is
   notified (`x_official_response`).
6. **Timeline.** Posts and responses render natively from the stored oEmbed
   text, with no X script, so the CSP is unchanged. Contributors and admins
   can remove a link.

Tagging an official on X is **not** an official complaint or a receipt. The UI
says so, and the citizen is responsible for what they post.

## Who gets tagged

Only **primary-source verified** handles are ever tagged:

- **Institutions:** the [Government X directory](government-x-directory.md)
  (672 agencies) is projected into `social_x_handles` by department and
  jurisdiction.
- **Office-holders:** `x_official_handles` (`cm_office`, `chief_minister`,
  `minister`, `mla`), seeded from `backend/internal/store/data/x-official-handles.json`
  and maintained at `/admin/social/officials`. Research snapshot (2026-11-04, two passes):
  the CM's Office and the CM are verified, plus 27 of 34 ministers and 31 of 199
  MLAs (36 MLAs are candidates). The agency directory has 143 of 679 records
  verified: 40 police units (district SPs, city commissionerates, Greater
  Chennai Police, Cyber Crime Wing), 19 collectors, 12 corporations, 9
  municipalities, and departments, boards, health and transport bodies.
  "Verified" means one of: the body's official site links the handle; a
  Government-badged or already-verified official account tags it in a post's
  full text; or the X Government badge plus a matching bio. Every claim was
  re-checked independently of the research agents. Party IT-wing tags and
  minister personal accounts count only as candidates. No DVAC unit,
  sub-collector, registration office or police station was found with an
  official X account. An administrator's edits always
  win over research re-seeds. The MLA is matched by the issue's AC number.
  Ministers come from the canonical portfolio map (`deptdata`).

Offices without a verified handle are listed as "No verified X account on record
yet", so citizens can see who should answer.

## Citizens improve the tags (feedback loop)

Researched tags are a starting point. Citizens can change them, and every change
is kept so admins can learn from it.

- **Edit before posting.** Each suggested tag can be removed (×), and citizens
  can add any @handle. The post text follows the chips.
- **Report.** "Wrong account?" on a researched tag, "Suggest their handle" on an
  office with no verified account, and "Tell us whose" after adding a handle
  record a report (`x_handle_suggestions`) along with the issue's department,
  district, local body and seat.
- **Observed edits.** `x_tag_edits` stores what NammaTN suggested and what the
  citizen used. It is recorded when they press Post, and again,
  authoritatively, from the linked post itself, so edits made inside X's
  composer count too.
- **Admin review** at `/admin/social/feedback` has three views. Reports are
  grouped by office and handle, and can be accepted, rejected or reopened.
  "Handles citizens added" shows tags we didn't suggest, with areas. "Suggested
  tags citizens removed" shows removal rates. *Accept as candidate* fills an
  unresolved MLA, minister or CM's Office record as a **candidate**: it never
  overwrites an existing handle and is never tagged until an admin verifies it.

## Branded image

Every draft comes with a NammaTN image rendered in the browser
(`ShareCardService`, canvas, so Tamil shapes correctly). It shows the report
photo, title, place, status, an **accountability panel** (day count, escalation
steps, handles tagged) and the `nammatn.in/i/{id}` link. Each escalation
produces a different image.

- **Phones** (Web Share with files): *Post on X with image* opens the share
  sheet with the image, text and link together, and the citizen picks X.
- **Desktop**: X's web composer can't receive an image through a URL, so the
  image is offered as a one-click **Download** to attach.
- **Link preview**: when the stage changes, the reporter's browser also
  renders a 1200×630 landscape card, uploads it to our media bucket, and
  registers it with `POST /issues/{id}/x/card`. Only the reporter or an admin
  can do this, and only with their own upload. `/i/{id}` then serves it as
  `og:image`. Links carry `?s=<stage>` because X caches a card per URL for
  days, so each escalation gets a fresh preview.

## Share card

The SPA is client-rendered, so link unfurlers saw no per-issue tags on
`/issues/{id}`. Drafts therefore link to **`/i/{id}`**. nginx proxies this to
the backend, which serves a tiny page with `og:`/`twitter:` tags (report photo
and title) and redirects people to the issue page. Private or sensitive reports
get a generic card.

## API

Public: `GET /api/v1/issues/{id}/x?lang=en|ta`. Signed in:
`POST /api/v1/issues/{id}/x/posts`, `POST /api/v1/issues/{id}/x/responses`,
`DELETE /api/v1/issues/{id}/x/{posts|responses}/{itemId}`. Admin:
`/api/v1/admin/social/directory[...]`, `/api/v1/admin/social/officials`.
Root: `GET /i/{id}`. Config: `SOCIAL_PUBLIC_BASE_URL` (bare https origin,
default `https://nammatn.in`).

## Later

- Automatic reply/engagement polling through the paid X API (the schema already
  stores post IDs).
- Native iOS/Android UI (the generated clients already include the endpoints).
