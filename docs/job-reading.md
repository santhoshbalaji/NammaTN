# Reading a job notice

Each open notice on `/jobs` is read once by a reviewer, who writes what it says
as a *reading* (`backend/internal/jobdata/reading.go`). The page compares it
with a visitor's answers, in the browser. A wrong rule sends someone to a job
they cannot get, or hides one they can, so **write only what the notice says**.

- Look at the page images. The text layer of many notices is empty or garbled
  (scans, old Tamil fonts); use it only to copy numbers you can see.
- Read every page: age, marks and the last day are often after the table.
- Only if the document cannot be read at all: `{"kind":"unreadable","document":"…"}`.
- A result, selection list, tender or hall ticket: `{"kind":"not-job","document":"…"}`.

```json
{
  "kind": "posts",
  "document": "the address of the PDF that was read, as on the office's page",
  "lastDate": "2027-01-07", "lastTime": "17:00",
  "apply": ["post", "in-person"],
  "note": {"en": "One sentence for everyone who applies.", "ta": "…"},
  "posts": [{
    "name": {"en": "Legal cum Probation Officer", "ta": "சட்டம் சார்ந்த நன்னடத்தை அலுவலர்"},
    "vacancies": 1,
    "pay": {"min": 27804, "per": "month"},
    "age": {"min": 21, "others": 42},
    "gender": "woman",
    "routes": [
      {"level": "degree", "ug": ["law"], "years": 2,
       "text": {"en": "LL.B. and 2 years of work in a government office or NGO", "ta": "…"}}
    ],
    "also": [{"en": "You live in Karur district.", "ta": "…"}]
  }]
}
```

## Rules

- **posts**: one entry for each post in the notice, in its order. The same post
  in two offices with the same rules is one entry with the numbers added.
- **lastDate / lastTime**: the last day and time to apply *printed in the
  notice* (the office's web page often shows another). For a walk-in, its day.
  Leave out what is not printed.
- **apply**: `online`, `email`, `post`, `in-person`, `interview` (walk-in).
- **vacancies, pay**: leave out when not given. Pay `per` is `month`, `day` or
  `case`; `max` only for a range. "Up to ₹10,000 a case": `min` and a note in `also`.
- **age**: `others`, `bc` (BC, MBC), `sc` (SC, ST) are ages one must **not have
  reached**: "not above 42" or "42 years maximum" is `43`; "below 42" and
  "not completed 42" are `42`. Leave out `bc` and `sc` when the same as
  `others`; `0` is "no limit". `relaxed: true` when the notice allows some
  communities more without a number. No age in the notice: no `age`.
- **routes**: each is a full way to qualify, and any one is enough. All parts in
  a route are needed.
  - `level`: the least level: `8`, `10`, `iti`, `12`, `diploma`, `degree`, `pg`.
  - `ug`, `pg`: the subjects the notice names, as codes. Any one is enough. "Any
    degree": level `degree` and no `ug`. A notice that says "degree in Social
    Work, Sociology or Psychology" has all three codes.
  - `training`: courses, certificates, licences, as codes. Any one is enough, so
    when two are needed (D.M.L.T. *and* typing), put the main one here and the
    other in `also`.
  - `similar: true` when the notice also takes other subjects that it does not
    name ("or any related subject"), or names one that has no code. Everyone
    with another degree is then told to check, so do not use it for a plain "or
    equivalent" degree.
  - `years`: experience that is *required*. Preferred experience goes in `also`.
  - `text`: the rule in plain words with marks, years and kind of experience.
- **also**: what decides or helps and the questions do not ask: place of
  residence, languages, computer knowledge, preferred experience. At most 3, the
  most important first. Leave out what every notice says (temporary, on
  contract, no right to a permanent post, where the office is).
- When the notice leaves the rules to the application form, read the form too.
- **gender**: only when the notice says only women (or men) may apply.
- Codes come from `backend/internal/qualdata/qualdata.go` (or `GET
  /api/v1/admin/jobs/to-read`). Never invent one. A subject without a code: the
  nearest one plus `similar`, or only `similar` with the level, and the exact
  name in `text`.

## Words

Plain English (B1) and plain, correct Tamil (என்ன, எங்கே ஒரு சாதாரண வாசகர் புரிந்துகொள்வார்).
Each `en` has a `ta` in Tamil script; short codes such as "BSMS" may be the same in both.
No phone numbers, email or web addresses: people open the notice for those. No
single quote marks or double spaces. Numbers as digits, rupees as `₹15,000`.
