# Proposal

## Why

GateProof users have to scan a long English README to find where to start.
A bilingual task index gives them a short path to a first assessment or
a saved report and gives future guides a consistent home.

## What Changes

- Build an independent static Docusaurus site for the single edition that
  tracks `main`. Pair English and Russian pages and navigation.
- Start with a useful entry page in each language. Help readers choose
  between running an assessment and opening an existing report. Link to
  current instructions and explain the trust boundary before any run.
- Provide keyboard-accessible navigation, light and dark themes and local
  search. Verify the experience with independent readers in both languages.
- Run separate Docs CI for reproducible builds, translation parity, links
  and browser checks on the generated site.

## Capabilities

### New Capabilities

- `product-documentation` — finding and reading task-oriented GateProof
  guidance in either language and verifying the static site independently.

### Modified Capabilities

None.

## Impact

- **Track D, D01.** [Product Documentation](../../../../docs/product/post-mvp-roadmap.md#track-d--product-documentation)
  follows [MVP change 12](../../../../docs/product/implementation-roadmap.md#phase-4c--web-integration)
  and the acceptance fixes. Both `implement-web-reporting` and
  `resolve-mvp-acceptance-gaps` are archived. Distribution is independent.
- **Requirements.** [MVP v1.3](../../../../docs/product/gateproof-mvp-requirements.md)
  §§1–3, 14, 16, 18 and 21–23 define the audience, supported tasks,
  trusted execution, localization, documentation and quality expectations.
- **Ownership.** Track D owns `docs/site/`, its dependencies, navigation and
  `.github/workflows/docs-ci.yml`. Product tracks own behavior and changes
  to their instructions. Coordinate shared page edits with those owners.
  The root README remains a read-only reference. CLI, Web, Core, report
  and API contracts and their build pipelines stay unchanged.

## Non-Goals

D02 owns workflow rules, templates and example checks. D03–D08 own the
quick start and detailed guides. No contributor chapters, operator guides,
TUI or distribution instructions, version archives, deployment, Pages
configuration or product changes. Start D02 only after D01 is archived.
