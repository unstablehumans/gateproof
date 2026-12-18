## MODIFIED Requirements

### Requirement: Resolve effective gates

For baseline and each validated scenario the engine SHALL bind only configured gates in repository, common target, then matched declaration order, preserving order within groups and original commands and arguments. Repository scopes SHALL resolve from the repository and both target groups from the selected directory within capture. An empty set SHALL fail before native work.

#### Scenario: Exact service selection
- **WHEN** each group has two gates and the service is selected by path
- **THEN** all six run in group and declaration order in baseline and each validated scenario

#### Scenario: No shared checks
- **WHEN** an allowed unlisted path has only a named ancestor with checks
- **THEN** preparation rejects the empty effective set

#### Scenario: Gates have different owners
- **WHEN** a repository gate and a selected nested target's gate both use their default scope
- **THEN** their working directories are the repository root and the selected target directory respectively
- **AND** gates belonging to other targets are absent

#### Scenario: Invalid location
- **WHEN** an effective scope is absent from the project, refers to a file or resolves outside its permitted root
- **THEN** preparation fails before any command runs

#### Scenario: Shared module with explicit gate scopes
- **WHEN** the selected directory is `service1` under the root module and both repository and target gates specify `scope: cmd`
- **THEN** baseline and scenario runs use `cmd` and `service1/cmd` respectively with the original arguments

## ADDED Requirements

### Requirement: Select one captured directory by path

After validating every declaration the engine SHALL accept a portable repository-relative directory including `.` as an alternative to ID. A unique exact eligible path SHALL retain its complete identity and checks regardless of permission. Multiple eligible matches SHALL fail. Other paths SHALL require permission and exactly one unambiguous language owner. Selection SHALL NOT expand capture, discovery or implicit choices.

#### Scenario: Restricted match
- **WHEN** additional paths are denied and a path equals a declared service or, in discovery mode, a listed module
- **THEN** the result is identical to selecting its ID and any unlisted descendant fails

#### Scenario: No implicit precedence
- **WHEN** two eligible languages share the path or two languages claim an unlisted path
- **THEN** path selection fails independently of registration order and distinct eligible IDs remain selectable

#### Scenario: Unsafe or unavailable
- **WHEN** a path is absolute, traverses parents, uses a link, differs in case, is missing, filtered, a file or ownerless, or a different declaration is invalid
- **THEN** preparation fails before native work without consulting the original tree

### Requirement: Stable custom identity

An allowed unlisted directory SHALL receive a deterministic ID based on language and canonical relative path, independent of revision and enumeration. It SHALL retain the owner's facts and selected path for replay and reporting and acquire no declaration gates. Any collision with a declared or discovered ID SHALL fail before execution.

#### Scenario: Reuse across runs
- **WHEN** two separate assessments select different unlisted packages below a named service
- **THEN** each runs the same common definition in its own directory with a distinct ID and no service checks
- **AND** selecting the first again preserves its ID without adding it to the list

#### Scenario: Conflicting declaration
- **WHEN** an unrelated declaration uses the generated ID
- **THEN** selection fails without running its commands

#### Scenario: Discovered module outside declarations
- **WHEN** only service1 is declared, custom selection is enabled and tools/tool2 is discovered as go:tools/tool2
- **THEN** selecting tools/tool2 by path succeeds as custom:go:tools/tool2 with its own module facts and only shared groups
- **AND** the discovered ID stays outside ID selection and does not collide with the custom ID
