# localization Specification

## Purpose

EN/RU localization of human-facing messages with stable keys, while keeping identifiers, statuses and data contracts locale-independent.

## Requirements

### Requirement: Embedded message bundles

Human-facing engine and CLI messages SHALL come from embedded locale bundles addressed by stable keys. Every key shipped in the default English bundle SHALL also exist in the Russian bundle.

#### Scenario: Key resolves in both locales
- **WHEN** a message key is looked up in English and Russian
- **THEN** both locales return a translated message for that key

#### Scenario: Missing locale entry falls back
- **WHEN** a key is missing from a requested non-default locale
- **THEN** the English message is returned instead of a raw key

### Requirement: Locale-independent contracts

Identifiers, statuses and verdicts, command names, and YAML/JSON contract values SHALL NOT be localized. Third-party tool output SHALL be preserved as-is in results.

#### Scenario: Verdicts stay stable across locales
- **WHEN** messages are rendered in Russian
- **THEN** verdict names such as BLOCKED and DETECTED and scenario identifiers remain unchanged

#### Scenario: Tool output preserved
- **WHEN** a gate result is displayed in any locale
- **THEN** the tool's own standard output and error are shown unmodified

### Requirement: Locale resolution order

The active locale SHALL be resolved from an explicit user choice first, then configuration, then the English default. The set of locales SHALL be extensible without changing message consumers.

#### Scenario: Explicit choice wins
- **WHEN** a user explicitly selects a supported locale
- **THEN** messages render in that locale regardless of configuration

#### Scenario: Default is English
- **WHEN** no locale is chosen or configured
- **THEN** messages render in English

#### Scenario: Additional locale without consumer changes
- **WHEN** a new locale bundle is embedded
- **THEN** existing message consumers resolve it without code changes
