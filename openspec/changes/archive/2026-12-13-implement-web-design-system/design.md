# Design

## Context

The [W01 foundation](../../../specs/web-frontend/spec.md) provides a standalone
React entry page, strict TypeScript, Vite, Biome, Vitest and a Chromium smoke
test against the production build. It already checks the exact GateProof
title, heading and requests to the static origin. Keep these guarantees.

The user chose **B — Analytical Workspace** because the matrix was easy to
scan and the surrounding information stayed compact. Preserve that hierarchy
through layout, type and color choices. The report matrix and detail panel
remain W05 work. This document contains the visual reference values needed
for implementation without a local copy of the exploratory mockup.

## Goals and non-goals

Deliver the [shell and status presentation](specs/web-design-system/spec.md)
and [Web localization](specs/web-localization/spec.md). Keep reusable code
small enough that each piece has an immediate use or a component test.
Avoid a parallel showcase app, an extensive component catalog, mock data
and dependencies on a particular assessed language.

## Decisions

### D1. A compact shell with two live destinations

Use React Router with hash navigation. Both destinations share one HTML
entry document, so refresh works on a plain static host without rewrite
rules. Clean path URLs would require a routing agreement with the future
Go server. Keep paths centralized to make that decision reversible in 11.

- Map the bare root and `#/` to Home and `#/assessment` to Online Assessment.
  Replace unknown paths with Home. Keep user input and assessment data out
  of the URL. The fragment represents a location only.
- Order the header as brand, primary navigation, then language and theme
  controls. Use real links with a current-page indicator, visible text and
  an underline. At narrow widths move navigation onto a second row.
- Put a localized skip link first in tab order. Move focus to the main
  landmark on skip and section changes. Keep focus on the initiating
  control when only language or theme changes. Keep one main landmark and
  one visible level-one heading. Keep the document title and the Home
  heading exactly `GateProof`. Use the localized section heading for
  Online Assessment.
- For W02, Home contains a compact, labeled key to the three conclusive
  verdicts with localized meanings. Online Assessment contains a localized
  empty state indicating that no assessment is active. These are shell
  examples. Do not invent a project, scores, actions or a running service.
  Future pages replace these bodies. Report never becomes a third section.

### D2. Visual reference and component boundaries

Use Tailwind CSS through Vite with CSS custom properties for semantic
roles. Define the palette once and consume it through shared utilities.
Start from the reviewed dark palette and the following light counterpart.
Adjust tones if rendered combinations fail the contrast checks.

| Role | Dark | Light |
| --- | --- | --- |
| Canvas | `#0e1117` | `#f5f7fa` |
| Header and panels | `#161b24` | `#ffffff` |
| Hover and selected surfaces | `#222c3d` | `#e7eef6` |
| Subtle separator | `#2b3340` | `#d5dee9` |
| Essential control boundary | `#7c90a9` | `#62758b` |
| Primary text | `#e0e6f0` | `#182433` |
| Secondary text | `#98a6bb` | `#465a70` |
| Accent and focus | `#59daca` | `#006b63` |
| Confirmed block | `#45d4a0` | `#006948` |
| Detection | `#63a6ff` | `#174f9d` |
| Miss | `#ff757c` | `#ac233e` |
| Attention | `#f2b36a` | `#804400` |

Use a 48 px minimum desktop header, 24 px horizontal insets, 12 px gaps,
16 px panel padding, 6 px corners and one-pixel separators. At small widths
use 12–16 px insets, allow wrapping and stack content. Cap the main area at
1560 px. Use system sans-serif with Cyrillic support, system monospace for
technical values and tabular digits. Start with a 24 px page heading, 15 px
panel headings, 14 px body and 12–13 px metadata, expressed in rem. Give
controls a clearly visible offset focus ring. Avoid motion-dependent cues.

Keep composition in `src/app/`, shared UI in `src/shared/ui/` and translation
resources in `src/shared/i18n/`. Use a small shadcn/ui button adapted to
the tokens, native links, a panel and status labels. Use locally bundled
Lucide icons. Review any copied component source and pin actual dependencies.
Avoid a full UI kit installation. Use a button group for EN/RU and a
two-state theme control. Keep the same DOM controls while their labels
change, exposing the current choice programmatically. No CDN assets.

### D3. Preserve the meaning of outcomes

Use an explicit presentation mapping for the canonical values already
defined in Go. No TypeScript replica of the state machine, evaluator or
future wire format is needed.

| Input | Presentation |
| --- | --- |
| `BLOCKED`, `DETECTED`, `MISSED` | Check, eye, cross with green, blue and red respectively |
| `NOT_APPLICABLE`, `CANCELLED` | Neutral with distinct skip and stop symbols |
| `INVALID`, `INCONCLUSIVE`, `ERROR`, `TIMEOUT` | Attention with distinct invalid, question, alert and clock symbols |
| `QUEUED`, `PREPARING`, `BASELINE`, `RUNNING`, `FINALIZING` | Progress with state text and a non-color cue |
| `COMPLETED`, `BASELINE_FAILED`, `FAILED` | Lifecycle completion or failure, independent of scenario outcomes |
| `critical`, `high`, `medium`, `low` | Separate severity label with its own symbol and canonical text |

Use the same treatment for `TIMEOUT` and `CANCELLED` in both contexts.
Show supplied incomplete coverage alongside the verdict, even for
`BLOCKED` or `DETECTED`. A neutral localized unknown label handles values
outside the mapping. Never infer a verdict from severity or exit code.
Keep decorative symbols out of the accessible name when text is present.

### D4. Local preferences and messages

Bundle i18next and react-i18next resources for EN and RU. Keep stable keys
for Web-owned strings, including accessible names and empty states. Use
English fallback. Follow the shared locale order of explicit choice,
configured locale and English. W02 has no project configuration source,
so an unset choice resolves to English. Prefer deterministic startup over
browser language detection. Update the document language on each change.

Store only the validated values `dark` or `light` and `en` or `ru` under
separate namespaced preference keys in local storage. Read them before
the first application render. Use dark as the initial theme. Guard reads
and writes separately so restricted storage leaves both controls usable
in memory. A language change cannot reset theme or vice versa. Avoid
storing assessment identifiers, results, YAML, logs or credentials.

Render technical labels using React text nodes. Resolve messages through
known keys. Never interpret incoming data as markup, resource paths or
style names. Web controls select UI language independently of the languages
that GateProof can assess.

## Risks and verification

- Dense layouts can clip longer translations. Exercise English and Russian
  in both themes at 320 and 1280 CSS pixels. Verify geometry, keyboard
  operation, focus retention, history and reload in Chromium.
- Subtle separators are decorative. Check essential control edges and
  focus against adjacent surfaces separately. Test the actual rendered
  text and status pairs, including hover and selected states. Combine
  targeted checks with an axe-core scan in Playwright and manual review.
- Keep the W01 external-request and page-error guards active while switching
  sections and preferences. Include denied storage, a missing translation
  in a test bundle, unknown statuses and literal markup as failure cases.
- Verify typography and compactness with screenshots in the implementation
  PR. Keep assertions behavioral to avoid platform-specific font snapshots
  becoming CI failures.

## Delivery and rollback

After approval and merge of this planning PR, deliver a separate implementation
PR. Limit changes to `web/` and W02 task tracking. Verify the existing Go
checks alongside the Web suite. Reverting the implementation restores W01.
The two optional display preferences require no server migration.
