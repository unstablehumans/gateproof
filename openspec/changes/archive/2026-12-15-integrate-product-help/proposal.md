# Integrate task guides and Web help

## Why

A reader arriving from a Web screen needs the next step in their language.
The current start requires a shell, mixed instructions make readers switch
interfaces mentally, and the separate site is absent from the Web package.

## What Changes

- Offer synchronized Web and CLI tabs for shared tasks in EN/RU. Keep common
  explanations together and provide focused articles for interface-specific work.
- Add a browser-only start from demo to a trusted assessment, with real
  screenshots of synthetic inputs. Refine the entry, assessment, configuration
  and report guides and navigation. Retain the CLI exercise, metrics, catalog,
  safety, CI, troubleshooting and references.
- Add localized header and contextual help to Web. Ship the same guides at
  `/docs/` with the application and keep standalone publication at `/`.

## Capabilities

### Modified Capabilities

- `product-documentation` — task paths, Web start and dual publication.
- `web-frontend` — help destinations and trusted production shell delivery.

## Impact

D09 extends [Track D](../../../../docs/product/post-mvp-roadmap.md) after
archived D08, Web integration and reporting. See the [MVP roadmap](../../../../docs/product/implementation-roadmap.md)
and [requirements](../../../../docs/product/gateproof-mvp-requirements.md)
§§5, 8–14, 16–18, 20–23. Track D coordinates the bilingual content, screenshots,
site, path contract and packaging. Web owns the shell, labels and contextual
links. The gpweb owner maintains asset validation and response policy.
The change is limited to these surfaces. The CLI, assessment backend, report
model and other active tracks retain their contracts.

## Non-Goals

No new execution, API or report features, public deployment, external help
service, operator manual, additional languages or binary distribution.
