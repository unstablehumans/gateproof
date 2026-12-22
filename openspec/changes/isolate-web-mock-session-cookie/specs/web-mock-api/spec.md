## ADDED Requirements

### Requirement: Independent local mock cookie

The development mock SHALL issue, read and expire only its own host-only HttpOnly SameSite=Strict cookie `gateproof_mock_session` at `/api/v1`, Secure over HTTPS. It SHALL ignore `gateproof_session` regardless of cookie order and leave it untouched.

#### Scenario: Switch services on one host
- **GIVEN** a browser profile without legacy cookies has inspected a synthetic project on the mock
- **WHEN** the user inspects an approved repository on gpweb on another port of the same host and returns to the running mock
- **THEN** real capabilities and inspection succeed and the expected target appears without clearing site data
- **AND** both original grants remain usable without another bootstrap

#### Scenario: Only a real cookie is present
- **WHEN** a protected mock read carries only a valid gpweb cookie
- **THEN** the mock returns 401 SESSION_UNAVAILABLE
- **AND** explicit mock bootstrap creates an independent grant without replacing the real cookie

#### Scenario: Revoke either grant
- **GIVEN** the same browser has both grants
- **WHEN** the user revokes access on either service
- **THEN** only that service's cookie is expired and its protected reads return 401
- **AND** the other service still accepts its original grant
