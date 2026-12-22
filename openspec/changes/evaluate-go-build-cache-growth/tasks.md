# Tasks

## 1. Establish the baseline after planning approval and merge

- [ ] 1.1 Write failing unit tests for category reconciliation, missing samples, tied and staggered peaks, signed growth, parallel batches and paired cost calculations.
- [ ] 1.2 Add the test-only measurement helpers and verify them against known allocations, hard links and cold versus reused compilation.
- [ ] 1.3 Add native Web integration tests for the pinned synthetic module, baseline-only control, repeated clean work and distinct mutation prefixes. Verify equivalent command coverage and actual two-worker overlap.
- [ ] 1.4 Run the full cold and warm matrix with one and two workers. Check sampling overhead, child CPU coverage, rebuild counts and disposal.
- [ ] 1.5 Publish reproducible commands, environment, sanitized observations and analysis on #170. Distinguish sustained growth from the contributor at peak.

## 2. Resolve the decision before choosing a policy

- [ ] 2.1 Record whether build growth materially affects peak disk. For negative or inconclusive evidence document the contributor or uncertainty, follow-up and unchanged policy.
- [ ] 2.2 For material growth, record explicit agreement on peak savings, acceptable elapsed cost, CPU and rebuild limits, workload scope and noise handling before selecting an approach. Otherwise document why optimization does not apply.
- [ ] 2.3 For an agreed experiment, compare safe candidates against current behavior in alternating pairs. Publish raw pairs, summary spread, savings and costs. Record rejection reasons or the qualifying strategy. For a negative baseline retain the evidence from 2.1.

## 3. Verify the resulting behavior

- [ ] 3.1 Cover active readers, unsafe ownership, host cache sentinels, offline gates and overlapping jobs in regression tests. For a qualifying strategy first demonstrate a failing policy test.
- [ ] 3.2 Implement only the qualifying Go integration change and rerun paired benchmarks, or verify unchanged behavior and record the reason for retaining it. Reject regressions against the agreed criteria.
- [ ] 3.3 Verify baseline failure, evidence and verdict parity, disk exhaustion, deadlines, cancellation, process exit and cleanup on success and failure with concurrent workers. Check CLI reuse and original source integrity.
- [ ] 3.4 Run Go unit, race and native integration suites, pinned lint and secret checks. Include evidence and any design amendments in the implementation PR.
- [ ] 3.5 For user-visible trade-offs coordinate EN/RU assessment guides with Track D, exercise both versions, inspect any screenshots and run Docs checks including `pnpm examples` from `docs/site`. Otherwise record why no guide changed.
- [ ] 3.6 Sync approved deltas, archive the change, update Track O, adjust moved links and verify links, strict OpenSpec validation and whitespace in the implementation PR.
