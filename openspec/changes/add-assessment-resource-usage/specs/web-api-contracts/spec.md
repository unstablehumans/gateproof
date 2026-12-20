## ADDED Requirements

### Requirement: Recoverable usage snapshot
API v1 SHALL expose resource_usage on status GET with activity=1 and resources=1. It SHALL carry a nonnegative safe integer revision and both report metrics extended with optional current_bytes under the same byte bounds. Revision SHALL increase on each published observation or gap independently of the event sequence. OpenAPI, examples and typed clients SHALL support this shape and the shared schema 2 report extension.

#### Scenario: Quiet gate
- **WHEN** two observations occur with no execution event
- **THEN** status returns the latest revision and peaks with unchanged sequence, log and replay capacity

#### Scenario: Closed projections
- **WHEN** either opt-in is missing
- **THEN** status retains its prior projection and SSE remains unchanged

#### Scenario: Invalid values
- **WHEN** current exceeds peak, terminal current is present or a resource object includes an unknown field
- **THEN** contract validation rejects the snapshot
