## Why

A Safari user pasting a GitHub repository page into the local service
cannot inspect it. WebKit declines the Secure cookie over loopback HTTP,
the repository spelling differs from the approved clone URL and the
repository configuration requests a tool outside the example policy.
The previous Chromium run used a clone URL and hand-supplied YAML.
This is a Phase 4C acceptance correction after archived 10, 11, 12 and
resolve-mvp-acceptance-gaps under MVP §§5, 9–10, 16–19, 21, 23 and 25.

## What Changes

Honor the existing session transport contract. Accept a narrowly defined
GitHub page spelling of an approved clone. Make the documented vet YAML
available for explicit selection in the existing editor after denial.
Keep target choice, validation, trust acknowledgment and launch explicit.

## Capabilities

### Modified Capabilities

- assessment-backend owns session handling and authorized source lookup.
- web-configuration-editor owns localized recovery and browser tests.

## Impact

No new endpoint, credential flow, implicit gate, automatic substitution,
policy expansion, filesystem source in Web, CLI change or deployment.
The API v1 wire contract and the command-free template remain unchanged.
