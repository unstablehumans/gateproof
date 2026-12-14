# Design

## Layout and language

Use the familiar three-column pattern from the
[Immich quick start](https://docs.immich.app/overview/quick-start/).
Group links around tasks, using GateProof typography, colors and local
assets. Share ordered routes between layouts with short localized labels.
Check coverage against published pages. Keep the left menu independently
scrollable for short viewports. Preserve a comfortable line length, the
current section outline and a direct path to the article. Avoid three
columns when the available width would crowd the text.

## Interaction

Use real, language-local links. Mark the active destination semantically
and with a cue beyond color. A labeled menu button opens the narrow
drawer. Prefer the native modal dialog for focus containment and background
inertness. Include a visible close control, Escape, backdrop dismissal and
focus restoration. Close on navigation or a switch to wide layout. Avoid
hidden focus, duplicate exposed menus, scroll locks and stale current links.
Respect reduced motion. Keep the skip link, search, theme and locale
controls. Retain the mobile article outline separately.

## Trade-offs and verification

The current header, translated routes, local search and skip link have
specific behaviors. Use the existing site components and theme extension
points to preserve them. Do not add a second search provider or ship
placeholder destinations. Keep the drawer and site map outside indexed
article bodies. Test direct loads, keyboard use, narrow and wide layouts,
resizing, short heights, same-page dismissal, route changes and search
failure. Inspect screenshots with actual guides in both themes and languages.
