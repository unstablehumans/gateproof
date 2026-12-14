## ADDED Requirements

### Requirement: Browser-compatible trusted loopback session

The service SHALL honor the API v1 HTTP exception only on its exact
trusted IPv4 loopback listener without TLS. Session creation and
revocation SHALL retain the existing host-only HttpOnly strict cookie
scope and all caller checks. TLS SHALL always use Secure.

#### Scenario: WebKit starts a local session
- **WHEN** a browser bootstraps on the configured plain loopback origin
- **THEN** its cookie is usable for capabilities, refresh and inspection
- **AND** revocation removes the grant and the next protected read fails

#### Scenario: Invalid caller or transport
- **WHEN** an untrusted authority or cross-origin mutation requests a session
- **THEN** no cookie or access is granted
- **AND** forwarded headers cannot relax cookie security

### Requirement: Approved GitHub repository page

The service SHALL recognize a GitHub repository page spelling of an
approved clone throughout setup without changing the fetch destination,
permissions, credentials or identity checks.

#### Scenario: Paste an approved page
- **WHEN** a user supplies the simple HTTPS github.com owner and repository page with optional trailing slash
- **THEN** an exact policy entry takes priority and otherwise only the matching approved .git entry can be used
- **AND** the submitted setup remains bound to the reviewed SHA for launch

#### Scenario: Unapproved or ambiguous page
- **WHEN** an input differs by owner, repository, host, port, escaped path, credentials or extra URL components without exact approval
- **THEN** access is denied before acquisition
