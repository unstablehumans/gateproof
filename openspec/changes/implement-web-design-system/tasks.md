# Tasks

Begin implementation after this planning PR is approved and merged. Work in
a separate PR. Start each behavior with a failing test, implement the smallest
change that passes it and rerun the affected tests. Keep all W01 checks.

## 1. Shared controls and theme

- [ ] 1.1 Add the minimal pinned Web dependencies for Tailwind, the selected shadcn/ui button and local icons. Review copied code and install scripts. Verify a frozen install and production build with no remote assets.
- [ ] 1.2 Define semantic colors, layout spacing, typography, focus and shared button and panel styles. Test accessible button names, visible selection and keyboard activation. Check contrast for both palettes against the thresholds in the spec.
- [ ] 1.3 Add the dark default and light theme selection. Test both directions, reload, invalid stored values and denied reads and writes. Verify selection remains usable when persistence fails.
- [ ] 1.4 Document the token roles, local asset policy, compact layout and component usage in the Web developer notes. Check the examples against the implemented controls.

## 2. Web localization

- [ ] 2.1 Bundle EN/RU resources with i18next and react-i18next. Test key parity and nonempty messages, English default and fallback for a deliberately missing Russian test entry.
- [ ] 2.2 Implement keyboard-operable language selection and update the document language and accessible names. Test explicit selection, reload, unsupported preferences and restricted storage. Verify a locale change preserves focus and theme.
- [ ] 2.3 Document how to add a Web message and which values remain canonical. Verify the examples in both languages and check that only the two allowed display preferences are written.

## 3. Status presentation

- [ ] 3.1 Add table-driven component tests for all canonical states, verdicts and severities in design D3. Implement text and non-color cues, then verify every supplied known value stays unchanged across EN/RU.
- [ ] 3.2 Render incomplete coverage independently. Test critical severity with DETECTED and incomplete coverage, a timeout and an unknown code. Verify markup-like technical labels remain literal text and cannot create elements.
- [ ] 3.3 Add a status usage example to the Web developer notes. Verify that it shows supplied values without computing a verdict, a metric or a coverage flag.

## 4. Responsive application shell

- [ ] 4.1 Compose the header, skip link, navigation, preferences and main landmark. Test exactly two primary destinations, current-section semantics and the W01 GateProof title and heading at the root.
- [ ] 4.2 Connect static-host-compatible navigation and the two minimal section bodies in D1. Test direct entry, reload, Back, Forward and unknown paths. Verify the shell offers no credential or assessment inputs and sends no backend requests.
- [ ] 4.3 Exercise skip navigation, section changes and both controls using the keyboard. Verify focus order, visible focus, no trap, translated control labels and preservation of the active section across preference changes.
- [ ] 4.4 Update `web/README.md` to replace the W01 single-heading description. Verify both destinations and preference controls using the documented local preview commands.

## 5. Browser and cross-track verification

- [ ] 5.1 Extend the production Playwright suite across both sections, both themes, EN/RU and widths of 320 and 1280 CSS pixels. Test overflow, overlap, control visibility, reload and keyboard use. Keep the existing request, asset and page-error guards active.
- [ ] 5.2 Run an automated accessibility scan in Chromium and verify rendered contrast and focus states. Review screenshots for both themes and narrow Russian text. Attach representative views to the implementation PR and record any limitations.
- [ ] 5.3 From a clean checkout run the documented frozen install, Biome, strict type check, component tests, production build and Chromium checks. Confirm the static client runs with no Go toolchain or backend.
- [ ] 5.4 Run the Go build and race tests with Web dependencies installed. Verify both CI jobs, strict OpenSpec validation, Gitleaks and whitespace checks. Review the diff against the scenarios and record any deviations in the implementation PR.
