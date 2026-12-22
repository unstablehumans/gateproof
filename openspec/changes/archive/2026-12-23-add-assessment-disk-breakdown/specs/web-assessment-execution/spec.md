# Spec Delta

## ADDED Requirements

### Requirement: Current disk disclosure
Web SHALL offer compact on-demand current categories beside live disk totals in EN/RU, accessible by keyboard in both themes from 320 CSS pixels. Updates SHALL preserve focus and expansion without announcing every tick.

#### Scenario: Refresh and reconnect
- **WHEN** a restored snapshot has newer resource revision at unchanged event sequence
- **THEN** current categories match the restored total and stale replies cannot replace them

#### Scenario: Expired or absent details
- **WHEN** the connection drops, current expires or a valid total arrives alone
- **THEN** old categories disappear and details read unavailable while any valid total remains visible

#### Scenario: Measured zero
- **WHEN** the user expands a measured zero breakdown
- **THEN** all seven categories including other display zero
