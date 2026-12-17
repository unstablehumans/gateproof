# Spec Delta

## ADDED Requirements

### Requirement: Strict source paths

YAML v1 SHALL accept an optional `source` mapping with only optional `include` and `exclude` sequences of unique strings per list. Paths SHALL use the portable project path rules, literal case-sensitive repository-relative slash components and no root dot, glob syntax or normalization. An explicit include list SHALL be nonempty.

#### Scenario: Invalid selection
- **WHEN** a document contains null, a scalar list, a non-string entry, duplicate path within a list, empty include, unknown key, empty path, absolute or drive path, backslash, control, empty or dot component, traversal, wildcard or bracket pattern in the source settings
- **THEN** validation rejects the offending field or location without echoing values

### Requirement: Selection by component

Absent source, an empty mapping or omitted include SHALL start with all eligible files. Otherwise inclusion SHALL take the union of named files and directory trees. Exclusions SHALL subtract exact files and whole trees last. Omitted or empty exclusions SHALL remove nothing. An exclusion covering an explicit include SHALL be a configuration error. Unmatched exclusions SHALL be harmless.

#### Scenario: Overlapping directories
- **WHEN** include names `lib` and `lib/core` and exclude names `lib/tmp` and an absent path
- **THEN** eligible files under core occur once, and neither `lib/tmp` nor `library` nor `Lib` contributes files

#### Scenario: Contradictory inputs
- **WHEN** exclude names an explicitly included file or an ancestor of an explicit include
- **THEN** static validation fails regardless of order

#### Scenario: Subtract only
- **WHEN** only exclude lists `testdata`
- **THEN** selection preserves every otherwise eligible file outside that root entry
