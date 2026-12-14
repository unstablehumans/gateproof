## REMOVED Requirements

### Requirement: Interactive review of the current application

**Reason**: The separate review site and screen selector are retired.
**Migration**: Run the existing application locally with `pnpm dev:mock`.
Use product navigation and the in-product Demo Report. Public case URLs
have no replacement.

### Requirement: Reproducible report states

**Reason**: A second registry of synthetic reports duplicates test data.
**Migration**: Exercise session-bound reports through W04 and use isolated
product tests for deterministic edge cases outside its sample runs.

### Requirement: Accessible bilingual controls

**Reason**: The Preview banner, picker and navigation controls are removed.
**Migration**: Keep bilingual keyboard, theme, layout and contrast checks
on product screens under the existing design system and localization specs.

### Requirement: Static and synthetic operation

**Reason**: There is no longer a static site simulating assessment APIs.
**Migration**: Use synthetic data with the loopback mock or isolated tests.
Home and the product demo still run from static application assets alone.

### Requirement: Independent production build

**Reason**: Maintaining two Web artifacts and proving their build-order
independence is unnecessary once the second entry point is gone.
**Migration**: Keep production isolation, the ordinary application build
and its local static server under `web-frontend` and `web-mock-api`.

### Requirement: Extendable and verified case coverage

**Reason**: Future changes no longer extend a separate case inventory.
**Migration**: Test user-visible states directly through product components
and browser flows. Retain screenshot inspection and independent review.

### Requirement: Automatic publication from main

**Reason**: The maintainer has ended publication on GitHub Pages.
**Migration**: Disable the repository site and remove its pipeline,
permissions and artifact upload. Retain the independent Web check on PRs.

### Requirement: Verify the deployed site

**Reason**: There will be no hosted review site to verify.
**Migration**: Verify the application locally and in CI. Confirm the
repository setting once at retirement. No recurring public smoke test remains.

### Requirement: Interactive report analysis cases

**Reason**: Report analysis no longer depends on public sample links.
**Migration**: Retain matrix, filter, empty-state and evidence interactions
in the real report views, the product demo and their automated tests.
