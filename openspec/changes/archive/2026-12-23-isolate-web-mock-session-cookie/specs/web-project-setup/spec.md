## ADDED Requirements

### Requirement: Recovery guidance for recurring inspection access loss

When a current capabilities or inspection request loses access, setup SHALL give EN/RU guidance for both an explicit retry and a recurring failure. It SHALL avoid session terminology and claims about the cause of the failure.

#### Scenario: Inspection still fails after retry
- **WHEN** a current capabilities or inspection request returns 401 on the initial attempt or after an explicit retry
- **THEN** the localized message suggests entering the repository URL again and trying a separate browser profile if the problem persists
- **AND** the draft is cleared without automatically repeating the request or disclosing the submitted URL

#### Scenario: Obsolete failure
- **WHEN** a superseded inspection returns 401 after the user edits the source
- **THEN** the current draft remains intact and no recovery message appears for the obsolete request
