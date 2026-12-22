# Spec Delta

## ADDED Requirements

### Requirement: Comparable assessment storage measurements

A controlled assessment benchmark SHALL distinguish changes in retained private cache bytes from changes in observed total peak disk. It SHALL preserve the existing disk categories, coverage and ownership rules and report execution cost alongside paired savings.

#### Scenario: Distinguish mutation growth from repeated work

- **WHEN** the same trusted fixture runs baseline alone, repeated unchanged work and increasing distinct mutations with one and two workers
- **THEN** results separate cold and warm starts and include allocated bytes by category at phase boundaries and during work
- **AND** they show growth per completed scenario over comparable intervals and the composition at the first observed maximum total

#### Scenario: Incomplete observations

- **WHEN** a peak has no breakdown or an interval lacks valid endpoints
- **THEN** the benchmark preserves available totals, marks missing evidence and makes no attribution from missing samples or independent maxima

#### Scenario: Savings move the peak

- **WHEN** a candidate reduces final cache bytes but another phase determines the peak
- **THEN** the comparison uses each paired run's observed total maximum for savings and reports elapsed time, CPU and rebuild differences
- **AND** lower final cache occupancy alone cannot establish a peak improvement
