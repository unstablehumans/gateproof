# Spec Delta

## MODIFIED Requirements

### Requirement: Review effective settings

The UI SHALL show the current validated settings for the pinned revision
and active configuration source. It SHALL distinguish discovery and
incomplete setup from a review for one explicitly chosen, confirmed target.
It SHALL use the service's effective values without calculating selection,
applicability or policy. Review alone SHALL NOT launch or access an assessment.
The UI SHALL keep the prospective ID private until a separate,
acknowledged launch of that confirmed review.

#### Scenario: Review a confirmed target
- **WHEN** validation confirms the user's unique supported target with the same ID, language and path
- **THEN** the user can check the full SHA, source, target identity, catalog version, effective profile, inclusions, exclusions, scenario count and IDs, gate names, timeout and output byte limit with units
- **AND** the UI preserves returned order and exact limits, including fractional seconds, without revealing YAML or gate arguments in the summary

#### Scenario: Discover candidates
- **WHEN** the user validates without a target and the service resolves even a single candidate with a prospective ID
- **THEN** the UI presents discovery, leaves the choice empty and requires explicit selection and revalidation for a confirmed review
- **AND** a missing or conflicting resolution for a chosen target cannot produce a confirmed review

#### Scenario: Incomplete review
- **WHEN** a valid response has no gates, no scenarios or no prospective ID
- **THEN** available settings remain visible, empty lists and incomplete status are explicit and the user can edit and revalidate
- **AND** no success message claims that execution is ready or has begun

#### Scenario: Inconsistent review
- **WHEN** validation changes an explicitly submitted profile or filter membership, repeats a selected scenario ID or repeats a gate name
- **THEN** the UI rejects the review, discards any prospective ID and preserves the draft for manual retry
- **AND** a different filter order or omission of an empty list alone does not invalidate a review

#### Scenario: Review and catalog disagree
- **WHEN** the catalog and review have different versions or the review references an unknown profile, category or scenario in the loaded catalog, regardless of arrival order
- **THEN** the UI withdraws the conflicting review, explains the mismatch and offers explicit catalog reload and fresh validation
- **AND** an obsolete override cannot be submitted or silently replaced by configuration defaults
