# Spec Delta

## ADDED Requirements

### Requirement: Portable disk peak composition
Full and partial CLI and Web schema 2 reports SHALL preserve available disk peak_breakdown under the disk breakdown contract through JSON export, saved rendering, standalone HTML and embedded JSON download. Offline HTML SHALL offer compact EN/RU on-demand details at the observed total peak without network access.

#### Scenario: Round trip after cleanup
- **WHEN** disk use falls before a partial report is saved and rendered offline
- **THEN** each representation retains the exact first peak composition and coverage without current values or history

#### Scenario: Size pressure
- **WHEN** only peak details would exceed the report size limit
- **THEN** the report keeps the aggregate and omits the details

#### Scenario: Strict saved validation
- **WHEN** a saved breakdown is malformed, duplicated, misplaced or present in schema 1
- **THEN** the saved reader rejects the file

#### Scenario: Legacy files
- **WHEN** valid earlier reports omit details or all usage
- **THEN** rendering succeeds without inventing categories or peaks
