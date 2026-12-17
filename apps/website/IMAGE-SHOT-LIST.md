# Image shot list and art direction

Living reference for photos on the Verboheit website. The current set comes from
the 2026 Verboheit Mathematics League Competition 3.0 Award Ceremony (Drive
folder `1DhnrDbjgUY1mGhBVWbhYQKXT4mIVp2Ad`), with 2024 and 2025 archive photos
kept for the “Previous editions” cards. Replace or add photos as new events are
photographed, keeping the slots and crops below in mind.

## Art direction

- **Feel:** documentary and warm, not staged or corporate. Show students and
  volunteers confident, engaged and working together.
- **Palette:** calm navy/blue editorial layout. Prefer photos with neutral white
  balance and moderate saturation; the site grade pulls casts back toward neutral.
- **Backgrounds:** simple or softly blurred where possible. The 2026 ceremony
  photos include branded backdrops and balloons; when new photos are taken, prefer
  quieter backgrounds and avoid putting readable sponsor walls behind text.
- **Privacy:** avoid readable student names, cheque amounts, certificates or
  other identifying details where possible. Confirm consent for photographing
  minors. The homepage slideshow includes selected presentation-cheque photos;
  review consent and any readable names or amounts before publication.
- **Framing:** leave quiet negative space for overlaid text where a photo is used
  as a hero backdrop. Keep faces away from the crop edges and inside the central
  area for square/portrait crops.
- **Captions:** prominent standalone photos get a short caption in `text-sm text-slate-600`.
  Update alt text together with any image swap.

## Technical specs

- Deliver at least the largest width used on the page: **1600px wide** for
  full-width/feature images, **700px** for the founder portrait. Masters are
  processed at up to 1600px and served as progressive JPEG fallbacks with
  `480/800/1200/1600` WebP variants.
- Standard aspect ratios: **16:9** for the homepage hero, **3:2** for editorial
  features, edition cards, Support Us, Stages and Partners, **8:3** for the
  volunteer banner. Other slots crop a 5:4 source via CSS `object-cover`.
- Run `python3 scripts/grade-and-resize.py <source-relative-path>` from
  `apps/website/` after replacing a file listed there (requires Pillow). Passing
  the source path (e.g. `2026/support-us.jpg`) grades only that image; running
  with no arguments re-grades every entry, so avoid that on the current set.
  It applies the site colour grade, overwrites the fallback JPEG, and generates
  the WebP variants. The `Picture` component picks them up via `srcset`; no
  markup change is needed if the filename stays the same.
- Pre-crop fixed-ratio assets before running the script. The 8:3 volunteer
  banner (`competition-2026/volunteers.jpg`) is already `1600x601`.
- Target quality: under ~250–350 KB per WebP for large photos; keep the JPEG
  fallback progressive.

## Shot list by slot

### 1. Homepage hero — `HeroSlideshow.tsx`
- **Current:** eight 2026 awards photographs, displayed in a 16:9 frame. The
  sequence begins with `DSC09915.JPG`, includes `DSC09606.JPG`, `DSC09632.JPG`,
  `DSC09698.JPG`, `DSC09777.JPG`, `DSC00659(1).JPG`, and `DSC00664(1).JPG`,
  and ends with `hero.jpg` (`Candidates/1797517203108.jpg`).
- `2026/edition-2026.jpg` is reused for `DSC09606.JPG`; the other new slides
  use `2026/hero-<photo number>.jpg`. Check faces and details in the 16:9 crop.
- The slideshow pauses on desktop hover or keyboard focus. Touch users can swipe;
  automatic playback pauses during touch and briefly after it. The in-frame
  pause/play control and reduced-motion preference can stop automatic playback.

### 2. Support Us hero — `SupportUs.tsx`
- **Current:** `2026/support-us.jpg` — a guardian and two students holding a
  certificate at the 2026 awards (`Parents / Guardians/DSC00619.JPG`, `3600x2405`, exact 3:2).
- **Need:** warm 3:2 photo of a sponsor, guardian or volunteer with students that
  feels like community rather than a transaction. Avoid readable cheque amounts.
- **Alt direction:** “A guardian and two students holding a certificate at the 2026 Verboheit awards”.

### 3. Waitlist backdrop — `HeroBackground.tsx`
- **Current:** `2026/waitlist.jpg` — silhouetted students watching the quiz screen
  (`Candidates/DSC09381.JPG`, `3297x2638`). Displayed under a navy gradient at 45%
  opacity, with the copy on the left and the form card on the right.
- **Need:** high-resolution wide-ish shot with the action on the right and quiet,
  uncluttered space on the left for white text. Keep it visually calm so the form
  card stays the focus.

### 4. Volunteers hero — `Volunteers.tsx`
- **Current:** `2026/volunteers-hero.jpg` — a volunteer speaking into a microphone
  in front of seated attendees (`Volunteers/DSC08852.JPG`, `3467x2774`), displayed
  at 3:2.
- **Need:** relaxed candid of a volunteer or the team in action at the latest
  edition; faces clear near the centre for 3:2.

### 5. Where you can help — `Volunteers.tsx`
- **Current:** `2026/volunteers-working.jpg` — volunteers folding blue league
  shirts at a table (`Volunteers/DSC08660.JPG`, `3365x2692`), displayed at 16:10.
- **Need:** candid landscape of volunteers working together (packing, setting up,
  reviewing papers), people centred for a 16:10 crop and a future square crop.

### 6. Why we volunteer — `Volunteers.tsx`
- **Current:** `competition-2026/volunteers.jpg` — the restored previous group
  line-up of volunteers in front of the 2026 backdrop (`1600x601`, displayed 8:3).
- **Need:** wide 8:3 volunteer moment with faces inside the strip; keep the group
  centred. If a new source is taller than 8:3, pre-crop it to a wide strip before
  running the grade script.

### 7. “Previous editions” cards — `PastEdition.tsx`
- **Current:** `editions/2024.jpg` (archive), `editions/2025.jpg` (archive), and
  `2026/edition-2026.jpg` — a student receiving a certificate with the team on
  stage (`Candidates/DSC09606.JPG`, `3467x2774`, cropped to 3:2 in CSS).
- **Need:** one consistent 3:2 moment per edition (award on stage, group
  celebration, finalists together). Prefer faces over cheques and avoid readable
  names/amounts. Keep the three cards visually rhythmic. Keep historical archive
  photos tied to their own year.

### 8. Stages / how it works — `Stages.tsx`
- **Current:** `2026/stages.jpg` — a candidate listening in the audience at the
  2026 awards (`Candidates/DSC00408.JPG`, `3600x2405`, exact 3:2); square crop on
  desktop.
- **Need:** a student taking part or working through a problem, face/hands near
  centre for 3:2 mobile and square desktop crops. No readable exam content.

### 9. Founder portrait — `About.tsx`
- **Current:** `tosin.jpg` (kept from the earlier portrait set).
- **Need:** clean square head-and-shoulders portrait on a neutral background,
  consistent lighting, room above the head, readable at 96px on mobile.

### 10. Partner/community feature — `Partners.tsx`
- **Current:** `2026/partners.jpg` — two volunteers looking at a phone together
  (`Volunteers/DSC09022.JPG`, `3467x2774`); 3:2 on mobile/desktop, square on tablet.
- **Need:** 3:2 candid of the team together or a partner/volunteer moment that
  reads as “the people behind the competition”. Keep faces inside the central
  square for the tablet crop.

### 11. Optional extras (texture / future sections)

Available from the same 2026 Drive set but not currently placed:

- **Faceless flat-lays:** `Faceless/DSC08675.JPG` (blue league shirts + medals),
  `Faceless/DSC08683.JPG` (certificate + medals), `Faceless/DSC08671.JPG`
  (certificate + medals on blue cloth), `Faceless/DSC09167.JPG` (Ope's Money
  Diary books), `Faceless/DSC08516.JPG` (stage/backdrop). Good for social cards,
  detail strips or future sections.
- **Preparation/team:** `Partners / Sponsors/DSC09032.JPG` (two team members
  preparing notebooks and certificates — strong 3:2, tight square crop).
- **Speeches/stage:** `Root/DSC09073.JPG`, `Volunteers/DSC08754.JPG`,
  `Volunteers/DSC08818.JPG`, `Partners / Sponsors/DSC09529.JPG`.
- **Audience/students:** `Candidates/DSC00740.JPG` (students chatting between
  sessions), `Candidates/DSC09432.JPG` (student beside balloons and screen).
- **Volunteer banner:** `Volunteers/DSC08642.JPG` (three volunteers looking up
  and celebrating together) — strong 8:3 alternative if the banner is revisited.
- **Use with care:** giant-cheque/handover shots can contain readable amounts
  and names; the homepage slideshow includes `DSC00659` and `DSC00664`.

## Selected 2026 source map

| Site asset | Drive source | Used in |
| --- | --- | --- |
| `hero.jpg` | `Candidates/1797517203108.jpg` | `Hero` (home) |
| `2026/waitlist.jpg` | `Candidates/DSC09381.JPG` | `HeroBackground` (waitlist) |
| `2026/support-us.jpg` | `Parents / Guardians/DSC00619.JPG` | `SupportUs` hero |
| `2026/edition-2026.jpg` | `Candidates/DSC09606.JPG` | `PastEdition` (2026 card) |
| `2026/stages.jpg` | `Candidates/DSC00408.JPG` | `Stages` |
| `2026/volunteers-hero.jpg` | `Volunteers/DSC08852.JPG` | `Volunteers` hero |
| `2026/volunteers-working.jpg` | `Volunteers/DSC08660.JPG` | `Volunteers` where-you-can-help |
| `2026/partners.jpg` | `Volunteers/DSC09022.JPG` | `Partners` |

Archive assets kept: `editions/2024.jpg`, `editions/2025.jpg`, `tosin.jpg`.
Restored previous photo kept: `competition-2026/volunteers.jpg` (`Volunteers`
why-we-volunteer banner). Identical duplicate downloads from the Drive folder
and the empty `DSC00760.JPG` entry were skipped.

## Repetition map

`2026/edition-2026.jpg` appears in the homepage slideshow and the 2026 edition
card. The remaining selected assets appear in one slot each.
