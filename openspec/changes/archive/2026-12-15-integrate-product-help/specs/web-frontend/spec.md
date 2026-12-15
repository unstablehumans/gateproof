## ADDED Requirements

### Requirement: Localized in-product help

Web SHALL provide a visible Help link in the header and contextual links
for project setup, configuration, scenarios, execution and report interpretation.
Help SHALL use fixed local destinations in the active language and keep
the application and private inputs in the original tab.

#### Scenario: Consult help mid-task
- **WHEN** a keyboard user follows a contextual link from an edited draft, a run or a report
- **THEN** the relevant section opens in the current language with Web instructions visible even after a CLI selection
- **AND** the destination contains no project, draft, run or report data and receives neither opener nor referrer

#### Scenario: Return from unavailable help
- **WHEN** a help page cannot load
- **THEN** the original screen remains operable with its state intact and no assessment action is triggered

### Requirement: Deliver trusted documentation assets

The combined Web distribution SHALL include the built guides in
`web/dist/docs/`. The trusted service SHALL serve these under `/docs/`
from a bounded validated snapshot while preserving independent builds,
API-only operation, existing SPA validation and the SPA security policy.

#### Scenario: Read help from a packaged build
- **WHEN** the service starts with the combined output and a user opens help in English or Russian
- **THEN** GET and HEAD work for the corresponding pages and assets with correct content types, local search works, and application and API routes remain distinct

#### Scenario: Reject unsafe content and requests
- **WHEN** the bundle has unsafe paths, linked files, unsupported types or excessive content, or requests use an untrusted host, disallowed method, traversal or unknown route
- **THEN** startup or the request fails without leaking unrelated files, serving a fallback page or weakening application protections
