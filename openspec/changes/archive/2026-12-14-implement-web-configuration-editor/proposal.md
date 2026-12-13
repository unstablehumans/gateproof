# Proposal

## Why

Project inspection tells users whether the repository contains
`.gateproof.yaml`. Before choosing scenarios they need to check that
configuration or supply a replacement and correct errors safely.

## What Changes

- Extend Online Assessment after inspection. Use the captured repository
  configuration by reference, or replace it with a single editable YAML
  document from text, an uploaded file or the built-in template.
- Validate on explicit request against the inspected revision. Respect
  target eligibility from the Web API and explain errors with localized
  guidance and safe locations. Discard obsolete results on changes.
- Cover editing, validation, recovery and access loss with keyboard
  operation, EN/RU, both themes and layouts from 320 CSS pixels.
- Include synthetic editor examples and tests in the existing UI Preview
  as part of the implementation PR.

## Capabilities

### New Capabilities

- `web-configuration-editor` — choose, edit and validate the configuration
  for an inspected project without executing project commands.

### Modified Capabilities

None. Inspection still makes no configuration requests. The editor uses
the existing configuration, Web API, mock, design system, localization
and Preview contracts.

## Impact

- [Phase 4A, Track B](../../../../docs/product/implementation-roadmap.md#track-b--assessment-setup)
  follows archived W07a and its W02–W04 prerequisites. Track A proceeds
  independently. W07c waits for the W07b archive.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§4–5,
  9–10, 16–18, 21, 23 and 25 govern source identity, configuration,
  policy, accessibility, privacy and verification. Phase 4A uses synthetic
  data. Server enforcement and live acceptance belong to changes 10–11.
- Track B owns setup, target selection and its Preview cases and transport.
  Coordinate shared shell, UI, translations, registry, browser checks and
  README edits with the lead. Track A owns Home and Demo Report. Phase 4A
  owns the API until coordination with Backend starts in Phase 4B. Phase 2
  owns the shared report model.
- This PR contains planning artifacts only. Implementation in `web/`
  follows approval and merge in a separate PR.

## Non-Goals

Leave scenario and profile selection and final settings review to W07c,
and launch, progress, recovery and cancellation to W08. Exclude repository
YAML disclosure or writes, client-side YAML interpretation, policy checks,
metrics or verdicts, persistent drafts and changes to Core, Phase 2, the
API, generated client, mock behavior or deployment.
