# X accountability: native (iOS + Android) spec

Checklist item X-0. The product design is in [x-accountability.md](x-accountability.md).
The web reference implementation is `src/app/shared/issues/issue-x-tracker.component.ts`
(UI and logic), `src/app/core/social/social.service.ts` (calls) and
`src/app/core/share/share-card.service.ts` (images). Both native apps implement the
behaviour below. Where this spec and the web disagree, the web wins; fix this spec.

The generated models are `XTracker`, `XDraft`, `XPost`, `XRecipient`, `XStage`,
`XLinkRequest`, `XTagEditRequest` and `XHandleSuggestion`, in
`ios-native/NammaTN/Generated/APIModels.swift` and
`android-native/.../data/generated/ApiModels.kt`.

## 1. Loading

- `GET /api/v1/issues/{id}/x?lang=en|ta` returns `XTracker`. It is public, but the
  response is personalised (`isReporter`, `draft`, `canRemove`), so send the bearer
  token when signed in.
- Refetch when:
  - the issue changes;
  - the UI language changes;
  - the session changes (sign in/out);
  - after every successful write in §5.
- On a load error, hide the whole section; it is additive and must never block the
  issue page.
- Mount the section on issue detail below the classification card, with anchor `x`.
  A deep link or notification aimed at the X section scrolls to it once it has loaded.

## 2. What to render (in order)

1. **Header**
   - The plain glyph "𝕏" (not the X logo asset).
   - Title: "Hold officials accountable on X".
   - Subtitle: "Post from your own X account with the responsible officials tagged.
     The thread is tracked here and escalates if the issue stays unresolved."
2. **Escalation steps**: one row per `t.stages` entry, labelled
   `initial`→"Reported", `followup`→"7-day follow-up", `escalation_minister`→"Minister",
   `escalation_cm`→"CM's Office". Each row's state is the first that applies:
   - `posted` → "Posted"
   - `t.dueStage == stage` → "Due now"
   - **skipped** → "Skipped". Skipped means `!posted && dueStage != stage && days > 0
     && dueAt < now`.
   - `days == 0` → "Day 0"
   - otherwise → `dueAt` formatted "d MMM"

   If `t.resolved`, add a "Resolved" row: "Posted" if any post has stage
   `resolution`, otherwise "Due now".
3. **One of these three bodies:**
   - `!t.eligible` → note only: "Confidential, private or disputed reports are not
     prepared for X, to protect reporters."
   - no `draft`, `isReporter` and `nextStage` set → "Next: {stage label} · {dueAt d MMM}.
     We will remind you when it is time to post again."
   - `draft` present → the **composer** (§3).
4. **Timeline** (when any posts or responses exist).
   - Heading: "On X · N posts · M official responses".
   - Merge `posts` + `responses`, sorted by `recordedAt` ascending.
   - Each item shows:
     - a badge: `official` → `officialLabel` or "Official response"; otherwise the stage label;
     - the author (`authorName` or `@authorHandle`);
     - "Reporter" when `byReporter`;
     - the date;
     - the stored `text` as plain text (no X embed, no web view, no X SDK);
     - a "View on X" link to `url`.
   - If `canRemove`: "Remove link" → `DELETE /api/v1/issues/{id}/x/{posts|responses}/{itemId}`
     (`responses` when `stage == "response"`).
   - Otherwise: **Report content** → the existing moderation report sheet with
     `targetType = "x_response"` (stage `response`) or `"x_post"`, and
     `targetId = String(item.id)`.
5. **Official reply link-back** (§5), shown when `eligible && posts non-empty && signed in`.

## 3. Composer

- **Title:**
  - not the reporter → "Add your voice: post that this affects you too" (the server
    sends a `supporter` draft);
  - `initial` → "Share this report on X";
  - `resolution` → "Close the loop: share that it was resolved";
  - otherwise → "Day {ageDays} · still unresolved, time to escalate".
- **Tag chips:** start from `draft.recipients` that have a handle. Each chip shows:
  - the role label: `institution` "Responsible office", `district` "District
    administration", `mla` "MLA", `minister` "Minister", `chief_minister`
    "Chief Minister", `cm_office` "CM's Office"; "Added by you" for custom chips;
  - `@handle`, linking to `https://x.com/{handle}`;
  - a verified badge linking to `sourceUrl`, when present;
  - for researched chips, when signed in: a "Wrong account?" flag (§6);
  - "×" to remove: drop the chip, and remove the first match of
    `\s*@{handle}(?![A-Za-z0-9_])` (case-insensitive) from the text.
- **Add a handle:** strip a leading `@`. It must match `^[A-Za-z0-9_]{1,15}$`;
  otherwise show "An X handle has 1–15 letters, numbers or underscores."
  Ignore case-insensitive duplicates.
  - Insert it with `insertMention`: right after the end of the last existing tag found
    in the text (case-insensitive, same lookahead), separated by a space; if none is
    found, append `" @handle"` to the right-trimmed text.
  - Remember it as `lastCustom`. When signed in, show "Is @h an official's account?
    Tell us whose, so we can tag it for everyone" (opens §6 as `missing`, handle prefilled).
- **Missing offices:** when `t.missing` is non-empty, show "No verified X account on
  record yet for:" with each `label`, plus "Suggest their handle" when signed in.
- **Text:** an editable multi-line field, prefilled with `draft.text`.
- **Counter:** `weight(trim(text)) + 1 + 23` out of 280. When over 280, colour the
  counter with the theme's error colour and disable the post actions. Show
  `"+ " + draft.url` beside it. `weight` is:
  - normalise to NFC, then iterate Unicode **scalars / code points** (not grapheme
    clusters or UTF-16 units);
  - a code point weighs 1 if `c ≤ 0x10FF`, or in `0x2000–0x200D`, `0x2010–0x201F`
    or `0x2032–0x2037`; otherwise 2.
  - So Tamil weighs 1 per code point and emoji 2.
  - Unit-test it against the web's `xWeightedLength` with these strings: `"hello"`=5,
    `"வணக்கம்"`=7, `"🙂"`=2, `"a—b"`=3.
- **Post on X:** build the URL from the *edited* text, never `draft.intentUrl`:
  `https://x.com/intent/post?text={trim(text)}&url={draft.url}`, plus
  `&in_reply_to={draft.inReplyTo}` when present. Percent-encode each value as a query
  component.
  - Open it externally (iOS `UIApplication.shared.open`, Android `ACTION_VIEW`), so the
    X app handles it if installed and the browser otherwise.
  - Then set `opened = true` and fire the tag edit (§5).
- **Post on X with image** (when the share image is ready, §7): open the system share
  sheet with the PNG and the text `"{trim(text)}\n{draft.url}"`. The citizen picks X.
  Treat a completed share as `opened`, then fire the tag edit.
- **Copy text:** copy `"{trim(text)} {draft.url}"` and show "Copied" for 2 s.
- **Fine print:** "You post from your own account and are responsible for what you
  say. Keep it factual and leave out personal details. A post on X is not an official
  complaint or receipt."
- **Link back** (signed in):
  - label: "Posted? Paste the link to your post so it is tracked here" once `opened`,
    otherwise "Already posted? Paste the link to your post";
  - URL field + "Save link" → §5.
- **Signed out:** "Sign in to link your post so it is tracked on this page." The sign-in
  prompt returns to this issue.

## 4. Supporters

There is no separate endpoint: the server returns a `supporter`-stage draft for
signed-in non-reporters (and for guests). Only the composer title changes.

## 5. Writes (all signed in; after success, refetch §1 and show the message)

| Action | Call | Success message |
|---|---|---|
| Tag edit (fire and forget) | `POST /api/v1/issues/{id}/x/tag-edits` `{stage: draft.stage, used: [chip handles]}` | none |
| Link my post | `POST /api/v1/issues/{id}/x/posts` `{url, stage: draft.stage ?? "initial"}` | "Your post is linked. Thank you for keeping this visible." |
| Link an official reply | `POST /api/v1/issues/{id}/x/responses` `{url}` (label "Did an official reply on X? Paste the link to their reply") | "Official reply recorded." |
| Remove | `DELETE /api/v1/issues/{id}/x/{posts|responses}/{itemId}` | "Link removed." |
| Handle suggestion | `POST /api/v1/issues/{id}/x/handle-suggestions` (§6) | "Thank you. Our team will check it against official sources." |

Errors come back as `{code}`. Map them as follows; any other code shows "That did not
work. Check the link and try again.":

| code | text |
|---|---|
| x_post_not_found | This X post is not public or does not exist. |
| x_bad_link | Paste the link of a single post on x.com (x.com/handle/status/…). |
| x_unavailable | X could not confirm this post right now. Try again shortly. |
| x_duplicate | This X post is already linked to a report. |
| x_ineligible | Only public, non-confidential reports without open flags or disputes can be shared on X. |
| x_forbidden | Only the person who added this, or an administrator, can remove it. |
| x_unrelated | This post does not link to this report. Post it with the report link so people can follow it. |
| x_not_official | Only replies from a known official X account can be recorded as a response. |
| x_no_thread | Post this report on X first; official responses attach to its posts. |
| x_wrong_author | The link’s account does not match the post’s author. |
| x_stage_unavailable | That step is not open for this report yet. |
| x_bad_handle | An X handle has 1–15 letters, numbers or underscores. |
| x_bad_suggestion | Choose whose account this is. |
| x_unknown_tag | That account is not one of the tags suggested for this report. |
| x_duplicate_report | You have already sent this suggestion. |
| x_too_many_reports | You have sent many suggestions today. Please try again tomorrow. |

## 6. Handle suggestions

- **wrong** (from a researched chip). Title "Report a wrong account: @h".
  - Fields: "Correct handle (if you know it)", "Where did you see it? (optional link)",
    "Note (optional)".
  - Body `{kind:"wrong", currentHandle, handle, sourceUrl, note}`.
- **missing**. Title "Suggest an official’s X handle".
  - "Whose account is it?" picker: one option per `t.missing` entry (value
    `role|label`) plus "Someone else" (`other|`, which reveals "Office or official",
    max 120 characters).
  - Then "X handle", the optional link and the optional note.
  - Body `{kind:"missing", officeRole, officeLabel, handle, sourceUrl, note}`. For
    "Someone else", `officeRole = "other"` and `officeLabel` = the typed office.
- Fine print: "Our team checks every suggestion against official sources before anyone
  is tagged automatically."

## 7. Share images

Port `share-card.service.ts`: a 1080×1350 **portrait** image (`generate`) attached to
posts, and a 1200×630 **landscape** link-preview card (`generateLandscape`). Same
layout, using the app's theme tokens.

- **Inputs:** the issue photo, title, place, status and `draft.url`, plus an
  accountability panel:
  - headline by card stage:
    - `initial` "Reported · responsible officials tagged";
    - `followup` "Day N · Still unresolved";
    - `escalation_minister` "Day N · Escalated to the Minister";
    - `escalation_cm` "Day N · Escalated to the CM's Office";
    - `resolution` "Resolved";
  - steps: each stage's label, marked now / done / next;
  - the handles tagged.
- `cardStage = dueStage || (resolved ? "resolution" : "initial")`.
- **Tamil:** bundle **Noto Sans Tamil** (OFL) and use it for all text, so Tamil renders
  correctly.
- **Re-render** when the stage, chips, language or photo change, with a 400 ms debounce
  after chip edits.
- **Link-preview card (reporter only):** when `isReporter && t.cardStage != cardStage`:
  1. render the landscape card;
  2. upload it with the app's existing photo upload;
  3. call `POST /api/v1/issues/{id}/x/card` `{url, stage: cardStage}`.

  Disable posting while this runs, for at most 8 s. Ignore failures, because the
  server falls back to the photo card.

## 8. "Share on X" after reporting

After a successful report: if it is public and its category is not `women-safety`,
`crime-reporting`, `corruption-bribery` or `mining-quarrying`, show "Hold officials
accountable on X". Use the web copy at `src/app/pages/issues/report-issue.component.ts`
(commit 9356830). The action opens the new issue scrolled to the X section.

## 9. Notifications

`x_escalation_due` and `x_official_response`:
- open the issue scrolled to the X section;
- use their own icon (a megaphone, or the "𝕏" glyph);
- show `titleTa`/`bodyTa` when the UI is Tamil.

## 10. Strings

Every string above has an English key and a Tamil value in
`src/app/core/i18n/translations.ts`. Reuse the Tamil verbatim:
- iOS: add the keys to `ios-native/gen_localization.mjs` `MAP` and regenerate;
- Android: add them to `res/values/strings.xml` and `res/values-ta/strings.xml`.
