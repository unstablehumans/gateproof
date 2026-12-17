# Spec Delta

## ADDED Requirements

### Requirement: Required source inputs

Each explicit include SHALL yield at least one permitted regular file at that path or below it after exclusions and mandatory filters. Selection SHALL only narrow trusted eligibility. Capture SHALL preserve repository paths and reject unmet includes without publishing partial data.

#### Scenario: Missing support input
- **WHEN** an include is missing, empty after filtering, a link, a special file, a blocked credential or denied by host policy
- **THEN** acquisition reports an unmet requirement safely and releases staging without broadening selection

#### Scenario: Mixed contents
- **WHEN** a selected tree contains permitted files alongside administrative data, sensitive names and links
- **THEN** only permitted regular files enter the snapshot and no link is followed

### Requirement: Active repository document

When the repository default controls selection, capture SHALL implicitly include the root `.gateproof.yaml`, reject its explicit exclusion and verify agreement with the preliminary read. With explicit configuration the repository document SHALL follow ordinary selection and SHALL NOT supply settings.

#### Scenario: Narrow default
- **WHEN** the default includes only a service and Local observes its configuration change or disappear during capture
- **THEN** acquisition fails before execution even though the document lies outside the service

#### Scenario: Replacement
- **WHEN** explicit YAML selects only the service and the repository default is malformed
- **THEN** capture omits the repository document and does not inject the replacement into the source tree

### Requirement: Pruned Local capture

Local SHALL avoid opening unselected files and descending into unrelated or excluded directories. It SHALL retain safety and budget checks on encountered entries, include selected working edits and derive identity only from captured paths and bytes.

#### Scenario: Unreadable sibling
- **WHEN** a selected service has an inaccessible sibling and an excluded nested tree
- **THEN** neither tree is opened or enumerated and unrelated edits leave the Local ID unchanged

#### Scenario: Directory substitution
- **WHEN** an ancestor of an included file is replaced with a link during traversal
- **THEN** no redirected data enters the snapshot and a detected substitution aborts capture

### Requirement: Scoped Git extraction

Remote Git SHALL materialize only selected files from the same authorized commit used for repository settings. Full pack transfer and reconstruction SHALL remain subject to all trusted limits even for excluded data.

#### Scenario: Moving branch
- **WHEN** a branch moves after resolution and a selected blob depends on an excluded delta base
- **THEN** successful extraction supplies the pinned bytes and SHA without writing the excluded file to the project tree

#### Scenario: Excess unrelated data
- **WHEN** the pack exceeds transfer or expansion limits while processing unrelated objects
- **THEN** acquisition fails and cleans up even if the selected files alone fit
