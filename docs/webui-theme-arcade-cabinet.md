# Mina Base Theme: Arcade Cabinet

This document is the specification of Mina's base web UI theme. It owns visual styling: color tokens, typography, shape, depth, motion, and iconography. Structure, content, and interaction behavior are owned by `docs/webui-design.md`; this theme must satisfy its Theme-Agnostic Presentation Rules. Implementation plans for theming derive from this file.

## Direction

**Arcade Cabinet**: a dark arcade cabinet with a bright, readable screen — near-black indigo chrome around white data surfaces, candy-colored accents used as information, everything chunky: ink outlines, hard offset shadows, chip-shaped markers, banded tables, and a bold monospace voice. No bitmap fonts anywhere.

- Differentiator: unapologetically playful chrome around a ledger that is _more_ readable than a conventional one — banded rows, chip markers, and bold mono labels do legibility work, not decoration.
- Doctrine: **dark cabinet, bright screen**. App chrome (sidebar, page header, grounds) is dark and saturated; every data surface is white/near-white with ink text. Long reading always happens ink-on-light.
- Color is information, never decoration: accents appear only with semantic meaning (money direction, transaction class, status, interaction, danger). Banding and chips are structure, not color-coding.

## Color System

All colors ship as CSS custom properties consumed through Tailwind v4 / shadcn semantic tokens (per `docs/frontend-architecture.md`). Values below are the contract; implementation may tune them only toward higher contrast.

### Grounds and ink

| Token | Value | Use |
| --- | --- | --- |
| `--frame` | `#1B1430` | Cabinet chrome: sidebar, top-level app frame. |
| `--ground` | `#262046` | Content-area ground behind cards/tables. A subtle pixel-grid texture is allowed here (chrome only, never behind data). |
| `--card` | `#FFFFFF` | Data surfaces: cards, panels, table bodies, inputs, chips. |
| `--band` | `#F3EFFB` | Alternating (banded) table rows and quiet secondary fills on light surfaces. |
| `--foreground` / ink | `#0F0D16` | Primary ink on light surfaces; also the universal border and shadow color. |
| `--muted-foreground` | `#6B667F` | Secondary text on light surfaces: meta, currency codes, de-emphasized path segments. |
| `--frame-foreground` | `#EDEAF7` | Primary text on `--frame`/`--ground`. |
| `--frame-muted` | `#9A94B8` | Secondary text on `--frame`/`--ground`: inactive nav, group labels. |
| `--border-ink` | `#0F0D16` | Component outlines (2px) and hard shadows. |
| `--hairline` | `#E3DEEF` | Optional light hairlines inside data surfaces (group boundaries); banding is the primary row separation. |

### Arcade accents

Every accent is a pair: an **ink form** (dark enough for text on white/band surfaces, ≥ 4.5:1) and a **bright form** (candy fill that always carries ink text). Never use a bright form as text or an ink form as a large fill.

| Accent | Ink form | Bright form | Meaning |
| --- | --- | --- | --- |
| Yellow | `#7A5D00` | `#F7E17A` | Highlights, adjustment class, warnings. |
| Mint | `#0E7D52` | `#6FE3B8` | Money in: income amounts and class; success states. |
| Teal | `#0A7A6E` | `#5BE0D2` | Refund class. |
| Sky | `#1A56C4` | `#92C7F5` | Transfer class, table header band, informational fills. |
| Magenta | `#A81C86` | `#EA5FD3` | Exchange class, attention accents. |
| Coral | `#B4451D` | `#F08A5C` | Secondary emphasis (e.g. outflow summaries in future reporting). |
| Red | `#C81E1E` | `#FF7A7A` | Errors and destructive actions only — never ordinary negative amounts. |
| Focus | `#D1179E` | — | Focus ring only; ≥ 3:1 against both white surfaces and the dark frame. Reserved so focus is findable anywhere. |

### shadcn token mapping

| shadcn token | Value |
| --- | --- |
| `--background` | `#262046` (content ground) |
| `--card` / `--card-foreground` | `#FFFFFF` / `#0F0D16` |
| `--primary` / `--primary-foreground` | `#0F0D16` / `#FFFFFF` (primary actions are ink-filled, prototype-style) |
| `--secondary` / `--secondary-foreground` | `#FFFFFF` / `#0F0D16` (white chip with ink outline) |
| `--muted` / `--muted-foreground` | `#F3EFFB` / `#6B667F` |
| `--destructive` / `--destructive-foreground` | `#C81E1E` / `#FFFFFF` |
| `--ring` | `#D1179E` |
| `--radius` | `0` |

Extended theme namespace (theme-owned, used by domain components): `--color-money-in` (`#0E7D52`), `--color-class-<class>` ink/bright pairs per the accent table, `--shadow-pixel`, `--shadow-chip`, `--frame`, `--frame-foreground`, `--frame-muted`, `--band`, `--hairline`.

### Domain color rules

- Spend amounts and ordinary negative numbers: ink with explicit minus sign. Red never marks spend.
- Income/refund display amounts: mint/teal ink forms as text; in transaction lines, amount chips use the standard white fill with ink text for every class — money-in is distinguished by the explicit plus sign and the class icon, never by chip color.
- Class badges/chips: bright-form fill, ink text, ink outline; `spend` uses a white/`--band` neutral chip; `mixed` is outlined-only with no fill.
- Pending: `--muted-foreground` text plus the pending indicator; cancelled: strikethrough + `--muted-foreground`.
- Status chips (posted, pending, reconciliation when relevant): mint bright for settled/positive states, yellow bright for in-flight states, ink text always.
- Chart series fill with the accents' ink forms, the one place an ink form is a large fill: `--chart-1` to `--chart-5` in order, then `--muted-foreground` as a sixth, neutral slot.
- A donut's `Other` always takes the neutral slot.
- `--chart-1-bright` to `--chart-5-bright` are the bright forms of the same accents (sky, mint, magenta, coral, yellow). A lighter series fills with the bright form of the series before it and takes no slot of its own.
- A big number's change is an arrow and a sign in ink, never an accent: a rise in spending is neither good nor bad by itself.

## Typography

Two families, bundled locally (local-first app; no CDN fetches). No bitmap/pixel font — headings must be bold and instantly legible.

| Role | Family | License | Use |
| --- | --- | --- | --- |
| Voice (mono) | IBM Plex Mono | OFL | Page and section headings (SemiBold/Bold, uppercase, slightly letterspaced), table headers (uppercase), nav labels, buttons, chips, all data cells, amounts, FQNs, dates, kbd hints. |
| Prose | IBM Plex Sans | OFL | Multi-sentence reading: help paragraphs, empty-state explanations, form hints, error prose, dialogs. |

Rules:

- Scale: page title 20–24 mono bold uppercase; section heading 16 mono bold uppercase; table header 12 mono uppercase; data cells 13–14 mono regular; secondary/meta 12; prose 14 sans.
- Chart text (legend, axis ticks, axis titles, value labels) is 12px mono, value labels SemiBold.
- A big number's value is 36px mono Bold, the largest type on a data surface.
- A live amount, number, percent or date in prose is mono Medium at 0.93em, and never under 12px. A live figure whose value is text takes the face, weight, size and color of the words around it.
- Emphasis within data comes from weight (mono SemiBold) and chips, not from color or italics.
- Amounts always mono, tabular numerals, right-aligned (per webui-design rules).
- Uppercase is reserved for headings, table headers, nav, buttons, and chip micro-labels whose text Mina supplies. Text from a stored page definition, household navigation or an entity keeps its own case wherever it is drawn.

## Shape & Depth

- Radius `0` everywhere. Checkboxes, inputs, cards, dialogs, chips, avatars: all square. Member and merchant initial tiles are square neutral entity-chip tiles — white fill, ink outline, ink initials; yellow stays reserved for its semantic uses.
- Ink outlines: 2px `--border-ink` on landmark components (cards, panels, dialogs, buttons, inputs, the entry modal); 1–2px on in-table chips.
- Hard shadows, never blurred: `--shadow-pixel: 4px 4px 0 var(--border-ink)` on raised landmarks (cards, dialogs, panels, primary buttons); `--shadow-chip: 2px 2px 0 var(--border-ink)` on chips and small controls — including in-table markers.
- Press feedback: active buttons translate by their shadow offset and drop the shadow — the control physically presses in. Signature interaction, unchanged.
- Banded tables: row separation comes from alternating `--card`/`--band` rows; the header row is a sky-bright band with ink uppercase mono labels. Hairlines are optional and only for group boundaries.
- Edit-mode tables: selected rows gain a sky/interactivity tint while the checked square checkbox carries the selection meaning; unavailable rows keep their normal content opacity. Selection checkboxes use the standard ink outline and chip shadow, then translate by the chip-shadow offset and drop the shadow when pressed. In roomy shells, the persistent control panel is an ink-bordered, square-cornered in-layout data surface with ordinary form depth; compact shells present the same panel in the Edit bottom sheet. Scrolling ownership follows the [Transaction Edit mode rules](webui-design.md#transaction-edit-mode).
- In-table markers: in browse-mode transaction lines, category, tags, and member render as square chips (ink outline + `--shadow-chip`); amounts render as white chips with ink text for all classes; tag chips drop to the micro size on a single ellipsis-truncated line. Read-only markers keep their chip shadows without hover or press feedback. In Edit mode, mechanically eligible amount chips become white square-cornered inputs with class-accent ink, a visible currency marker, and the standard focus ring; ineligible amounts remain chips. Transaction detail record tables, including account and group register detail, use a bare role-glyph indicator, standard category entity chips, and otherwise plain undecorated text; decluttered disclosures render tags and members as plain text. Entity-chip shadows are never clipped.
- Dark-frame navigation: nav items are chip-shaped rows on `--frame` with `--frame-muted` text; the active item is an ink-filled chip with white text and a visible outline; hover lightens one step, instantly.
- Focus: 2px solid `--ring` outline with 2px offset on keyboard-operable controls, including programmatically focused controls. The active row of a roving-tabindex table shows the instant hover fill with no ring, border, or geometry change. Passive headings and surfaces used as programmatic focus destinations have no focus styling. Never restyled per component.
- Texture: a subtle pixel-grid may texture `--ground`; halftone/dither motifs are allowed in empty states and the logo area. Never any texture behind data surfaces.

## Iconography

- Icon set: `pixelarticons` (MIT) — pixel-grid glyphs at 16px or 24px integer sizes only (no fractional scaling).
- Gaps may fall back to Lucide when no pixel glyph exists, while still following the same size, color, label, and tooltip rules.
- Icons follow text color tokens; icons never carry meaning alone (per webui-design rules).
- The page-help affordance renders as a small chip-styled icon button.
- Transaction classes, record statuses, and record-table roles are icon-encoded: each class gets a distinct pixel glyph in its accent ink form, each status a distinct glyph in its status color, and each record-table role a distinct quiet ink or muted glyph; all carry tooltips naming the value.

## Motion

Sprite motion: stepped, instant, purposeful. No easing curves that imply physical inertia.

- Timing function `steps(2)` or `steps(3)`, durations 100–150ms, for overlays and expansion where a transition exists at all.
- Table row hover: instant fill change (one step beyond the band color), no transition.
- Skeletons: checkerboard dither blocks stepping through 2 frames — shaped like final content per webui-design rules.
- Signature moment: in batched entry, a saved transaction "stamps" into the entry modal's rail and into the visible list behind it (single-step appear), and the session tally in the modal footer increments like a score counter (mono digits, stepped roll).
- Edit-mode selection counts roll like a score counter over 150ms with two steps.
- `prefers-reduced-motion`: all stepped animations collapse to state changes with no intermediate frames; the score counter updates instantly.

## Component Notes

Theme treatments for the shared component inventory in `docs/webui-design.md`:

- Buttons: 2px ink outline, pixel shadow, press-in active state. Primary = ink fill with white text; secondary = white fill with ink text; accent-filled buttons only for semantic emphasis (e.g. mint on a money-in action); destructive = red fill, used sparingly.
- `ClassIcon` / `StatusIcon` / `RecordRoleIcon`: pixel glyph in the class accent ink form / status color / quiet ink or muted color, no chip frame, tooltip required; transaction lines use class and status icons, record tables use role icons, and `ClassBadge` chips are for detail headers.
- Lifecycle strip (transaction detail header): a one-line `--band` fill row with 1px `--hairline` top and bottom; uppercase muted mono `Initiated`, the civil date in ink, then a muted lowercase non-posted status word. No glyphs, connectors, shadows, or press affordance.
- Affordance classes (per webui-design rules) map to: indicators = bare glyphs/badges with no press or hover affordance; entity chips = outlined chips with `--shadow-chip` plus an instant hover step (they filter the current view); actions = the trailing `RowActions` cluster. Direct button-class row actions are compact square icon buttons: outline-only at rest — never `--shadow-chip` at rest, so a row action can never read as a chip — gaining the chip shadow on hover and pressing in on activation. The transaction-row overflow (⋯), whether visible persistently or through fit-driven folding, uses the same icon-button treatment. Disabled buttons (row actions and all arcade buttons) read unmistakably disabled: `--muted-foreground` outline and glyph on a muted fill, `not-allowed` cursor, an explanatory tooltip, and NO hover or press feedback — a disabled control never translates, never drops or gains shadow. Flat toggle icons are persistent bare glyphs with no frame: `--muted-foreground` when off, the relevant accent when on (yellow-filled star for featured, rendered unclipped; ink eye-off for hidden), with hover ink and tooltips — placement in the trailing column plus hover/press feedback keeps them from reading as indicators. Toggle/indicator glyphs sit in fixed per-column slots — star always in the slot left of the hidden eye, slots reserved even when a table has no featured flag yet — so the same glyph aligns vertically across all rows and reference tables; a table that renders no toggle glyphs at all reserves no slots, so its trailing actions end at the standard inset.
- Toolbar state toggles such as Include hidden are standard outline buttons that latch the sky table-header tint while pressed (`aria-pressed`) and swap to an off/struck glyph variant.
- `ClassBadge` / marker chips: square, ink outline, `--shadow-chip`, bright-form fill with ink text, 11–12px mono uppercase micro-label.
- `DataTable`: white body on the dark ground, framed as a card (ink outline + pixel shadow); banded rows; sky-bright header band; stable fixed column widths per webui-design table rules; instant hover.
- Compact app toolbar: a full-width `--frame` control deck sits flush to the viewport bottom with equal white Navigation, mint Edit when available, and sky Controls buttons, all with ink outlines and persistent pixel shadows. An open action keeps its geometry and switches to yellow fill rather than pressing inward. Navigation opens a dark cabinet sheet; Controls, Edit, and nested pickers use full-width white bottom sheets with ink outlines, pixel shadows, and mono uppercase headers or Back strips. Placement, scrolling, and interaction follow the [table rules](webui-design.md#tables-and-filtering).
- Category, Tag, and Member drill-downs keep the dark route `PageHeader` as their only identity landmark, with no raised white identity card duplicating it; their content surfaces follow the owning design documents and standard data-surface treatments.
- Markdown block: a white card with ink outline and pixel shadow holding 14px sans prose with oblique emphasis; headings sans SemiBold, sized by rank and never uppercased because the text is the household's own; inline code and code blocks in mono on `--band`; links underlined with the standard focus ring; table cells and quotes ruled with `--hairline`.
- Divider: a 2px `--frame-muted` rule on the ground.
- Big number: a white card with ink outline, pixel shadow and 16px padding. Label 12px mono SemiBold in `--muted-foreground`; value 36px mono Bold tabular, 28px when the card is under 15rem, and smaller still where an exact amount needs it; captions 12px sans muted, with live amounts, numbers, percents and dates in ink.
- Big number change line: 13px mono with a 16px pixel arrow, the percent SemiBold in ink and `vs a year earlier` muted.
- Big number layout: from 28rem of card width the details sit right of the value behind a 1px `--hairline`. Inside a group card it is a flat `--band` tile.
- A centered big number centers its label, value and lines, with no divider, and sits in the middle of a taller tile.
- Figure markers: flat square badges in 12px mono with a 1px outline, never chips. `unavailable` is yellow-bright with an ink outline; `no value` is `--band` with a `--muted-foreground` outline and muted text.
- In place of a big number's value a marker is 16px with a 2px outline, and `unavailable` gains a 16px warning glyph.
- Failure line: 12px sans under a 1px `--hairline`, with a 16px warning glyph in yellow ink, the error disclosure and an xs Retry button.
- Charts: flat fills in series colors with square corners, a 4px gap inside a group, a 1px ink grid at 30% and no axis lines; the active band fills `--band`. Legend swatches are 12px squares with a 1px ink outline.
- Chart value labels are ink, and white inside ink-form fills. They stand upright down to 13px from bar to bar.
- A lighter series is its partner's bright form inside a 2px outline of the partner's ink form, in the plot and the legend alike.
- Lines over bars: 4px ink, dashed `8 4` then `2 8` with flat ends, and 4px dots outlined in ink and filled yellow-bright then white, as on the flow report's trend.
- Donut: 176px across with a 60% hole, 2px card-colored gaps between slices and the total in 20px mono Bold; beside its legend from 28rem of card width and above it below.
- A chart's `not drawn` line is 12px sans muted, 8px under the chart and its legend. A legend entry that is not drawn leaves its swatch cell empty.
- Scatter marks: squares, diamonds and triangles by series, a 65% fill under a 1.5px outline of the same color, 9px across or 7 to 22px by size.
- Group card: one white card with 16px padding; rows 16px apart with a 1px `--hairline` between them; inner titles 14px mono SemiBold; inner blocks have no outline, shadow or padding, except the padding of a big number's tile.
- Group card columns: narrow and wide widgets share a row 2:3 from 32rem of card width, or by the group's own split; no column is narrower than 11rem.
- Input control: a white card with 12px padding like the period control. Label 12px mono SemiBold; fields are the standard 36px mono inputs; choices are xs outline buttons in their own case that fill ink while pressed.
- An invalid input field takes a `--destructive` outline and a 12px destructive reason beneath it.
- Paper: a white ground with no grid and 0.4in margins; cards keep the 2px ink outline and take `--shadow-chip`; widget titles turn ink; colors print as on screen; no type falls below 12px.
- Loading: dither blocks in the shape and size of what is coming: a 40px block for a big number's value, an inline chip for a live figure, bar-shaped blocks for a chart.
- `AmountText`: IBM Plex Mono, tabular; color per domain color rules; in transaction lines wrapped as an amount chip (white fill, ink text for all classes).
- `FqnPath`: de-emphasized ancestors + emphasized leaf in mono; dense-cell leaf-chip variant per webui-design display rules.
- `AccountDisplayLabel`: effective label in mono with a flat full-FQN tooltip. Link mode (transaction detail record account cells): rest state matches the non-interactive label; hover underlines with no fill (fill stays filter vocabulary); no press-in; standard focus ring.
- `EntityPicker` popup: the option surface stacks above selected multi-picker chips; its breadcrumb header is a sticky `--band` row with a 1px `--hairline` bottom — mono, ancestor crumbs in `--muted-foreground`, last crumb ink SemiBold, root glyph and chevron separators as pixel glyphs; group rows show the segment name with a trailing `chevron-right` pixel glyph and a de-emphasized mono child count in `--muted-foreground`; the create row uses a yellow-ink `+` glyph on an otherwise standard row; re-rooting appears in a single step per the sprite-motion rule — no easing.
- `BalanceMeter`: segmented block bar per currency — mint ink when balanced, yellow while unbalanced.
- `EntryModal` / dialogs / `CommandPalette`: landmark treatment — white surface, ink outline, pixel shadow, mono bold uppercase title; internal scrolling with the title and submit row always visible; `CommandPalette` hangs a full-width ink-bordered `--band` action ribbon below its frame, with uppercase mono key/action clauses and one shared pixel shadow.
- `EntryModal` additionally: `--frame` scrim at ~65% (no blur); single-step appear per stepped motion; backdrop click flashes the modal outline one step; rail micro-rows in 12px mono with session rows stamping in (session-tick styling); footer general errors use destructive red, while the separate attention strip uses yellow ink; full-screen takeover below the narrow breakpoint.
- `TemplateEditorModal` reuses the stage frame, hard scrim, pinned header/footer, one body scroll region, and narrow full-screen takeover without the transaction rail or score treatment.
- `BalanceStrip`: mono amounts in `--frame-foreground` on the frame; no accent fills so the strip stays glanceable.
- Toasts: landmark treatment, one-line, auto-dismiss; success uses mint ink text, not a mint fill.
- Empty states: small pixel-art sprite (inline SVG, ≤ 4 colors from the accent palette), mono bold uppercase headline, sans explanation, primary action button.
- Tooltips: exactly one flat treatment everywhere — ink fill (`--border-ink`), `--frame-foreground` text, 12px mono, square, no outline, no shadow — visually distinct from data chips and cards. Tooltip popups render above all surfaces and are never clipped by table cells or scroll containers. Chip-styled or pixel-shadowed tooltip popups are not allowed; native browser `title` tooltips must not appear alongside the styled tooltip (accessible names stay).

## Accessibility & Verification

- Contract: every ink-form-on-white/band text pair ≥ 4.5:1; ink text on every bright-form fill ≥ 4.5:1; `--frame-foreground` on `--frame` and `--ground` ≥ 4.5:1; `--frame-muted` on `--frame` ≥ 4.5:1; `--ring` ≥ 3:1 against both `--card` and `--frame`; `--muted-foreground` on `--band` ≥ 4.5:1. Implementation must verify every pair with a contrast checker and adjust values only toward higher contrast.
- Uppercase mono headings stay ≥ 12px; no essential text below 12px.
- All theme behavior (focus ring, press states, stepped motion) works identically for keyboard users.

## Implementation Notes

- Tokens live as CSS custom properties in `frontend/src/styles.css`, wired through the Tailwind v4 theme and shadcn variables; components consume semantic tokens only, never raw hex (per `docs/frontend-architecture.md`).
- Fonts and icons are bundled into the build (embedded assets); no runtime network fetches. Bitmap-font dependencies are not allowed.
- Arcade Cabinet is the default theme. Alternate themes swap the token layer and font assignments only; anything a theme cannot express through tokens and the component notes above is a design-system bug to fix, not to fork.
