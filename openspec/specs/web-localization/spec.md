# web-localization Specification

## Purpose

Let users operate the Web shell in English or Russian while preserving the meaning and spelling of technical data.

## Requirements

### Requirement: In-place language selection

The Web shell SHALL provide English and Russian. An explicit language choice SHALL take precedence over a configured locale, with English as the default. Changing the language SHALL update visible UI copy, accessible names and the document language without a page reload or a change to the selected section, theme or keyboard focus.

#### Scenario: First visit
- **WHEN** a user opens the application without a valid explicit choice or configured locale
- **THEN** the interface is in English and the document language is English

#### Scenario: Switch in Online Assessment
- **WHEN** a user selects Russian in Online Assessment
- **THEN** the shell shows Russian navigation, section text and accessible control names and the document language is Russian
- **AND** Online Assessment remains active with the same theme and focus on the language control

#### Scenario: Remember an explicit choice
- **WHEN** the user reloads after choosing Russian with browser storage available
- **THEN** the shell opens in Russian even if the browser language is English

#### Scenario: Unavailable preferences
- **WHEN** a stored language is unsupported or access to browser storage fails
- **THEN** the shell ignores the unavailable choice and resolves the remaining locale preferences
- **AND** the user can still switch languages for the open page

### Requirement: Localized messages with stable technical values

The Web client SHALL bundle matching sets of English and Russian messages for all shipped UI text and resolve a missing Russian translation to its English message. Technical values including identifiers, statuses, verdicts, commands and serialized configuration SHALL retain their original spelling. Supplied text SHALL be rendered as text without interpreting markup.

#### Scenario: Complete local resources
- **WHEN** the shell starts and changes language with only its static assets available
- **THEN** all shipped message keys have nonempty translations in both languages and switching requires no external translation service

#### Scenario: Missing translation
- **WHEN** a Russian message is absent in a test bundle with a matching English message
- **THEN** the English message is displayed in place of the missing translation

#### Scenario: Technical content survives translation
- **WHEN** a component displaying TLS-001, DETECTED and a human-readable explanation changes language
- **THEN** the explanation changes while TLS-001 and DETECTED remain unchanged

#### Scenario: Markup in a technical label
- **WHEN** a supplied technical label contains markup-like characters
- **THEN** those characters remain literal text and create no additional elements or network requests
