## ADDED Requirements

### Requirement: Server-authorized Git reads

Web capture SHALL require an exact operator-authorized HTTPS repository
and apply the existing destination and size policy to every read. Only
the matching private repository SHALL receive its explicit server-side
read-only credential. Acquisition SHALL expose no write operation.

#### Scenario: Anonymous and private capture
- **WHEN** an approved public repository and an approved private repository on the same host are captured
- **THEN** only private upload-pack requests carry that repository's credential
- **AND** neither the snapshot nor diagnostics include the credential

#### Scenario: Denied access
- **WHEN** an unlisted path, embedded credential, redirect, forbidden destination, invalid ref, oversized pack or rejected credential is encountered
- **THEN** capture fails without credential forwarding, alternate identity or partial success
