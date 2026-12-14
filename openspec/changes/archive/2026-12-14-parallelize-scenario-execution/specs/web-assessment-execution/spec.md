# Spec Delta

## MODIFIED Requirements

### Requirement: Present assessment progress and masked output

The UI SHALL show the assessment ID, fixed access deadline with time zone,
canonical state, completed and total scenario counts, the active scenarios
and current gate when supplied, separate baseline results and bounded
service-masked log summaries. It SHALL preserve supplied facts without
evaluating gates, inferring detection, predicting completion or fabricating
missing data.

#### Scenario: Follow an active run

- **WHEN** the service advances through QUEUED, PREPARING, BASELINE, RUNNING and FINALIZING
- **THEN** the stage and counts track the run, current work clears when absent and zero totals produce no invented rate
- **AND** an empty baseline is distinguishable from a successful baseline

#### Scenario: Concurrent active scenarios

- **WHEN** the service reports several active scenarios during RUNNING
- **THEN** the UI presents every supplied active scenario with the counts and does not infer outcomes or an order beyond the supplied list

#### Scenario: Baseline fails

- **WHEN** status confirms BASELINE_FAILED with failed baseline gates and no completed scenarios
- **THEN** the UI explains why scenarios did not run and shows baseline names, success, blocking, exit codes and supplied timeout flags separately
- **AND** no mutation outcome or detection claim appears even without a retained report

#### Scenario: Bounded log tail

- **WHEN** log summaries arrive during execution or a recovered snapshot replaces the tail
- **THEN** the user sees at most the latest 100 summaries in order, with levels and explicit empty or truncated states as applicable
- **AND** replay does not duplicate entries and multiline or over-512-character messages cannot enter the display
