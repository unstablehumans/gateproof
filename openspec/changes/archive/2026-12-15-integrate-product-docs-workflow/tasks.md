# Tasks

## 1. Verify examples

- [x] 1.1 Add failing unit tests for paired examples, nested blocks, unmarked indented code, line endings, missing references, ordering and content drift.
- [x] 1.2 Test malformed YAML and JSON, blank files, path traversal, symlinks, non-execution and diagnostics without sample contents.
- [x] 1.3 Implement the local checker using the site's existing parsers. Add a failing integration case for a changed translation and verify recovery after correction.
- [x] 1.4 Run the checker in independent Docs CI on site or template edits, retain screenshot evidence and verify the upload action uses a supported runtime.

## 2. Integrate the workflow

- [x] 2.1 Add the English task template under `docs/developer/` and a synthetic fixture. Check the template example and document the local command and review steps.
- [x] 2.2 Update the documentation workflow in AGENTS.md and OpenSpec proposal and task instructions. Check feature, missing-chapter and internal-only cases.
- [x] 2.3 Verify the generated OpenSpec instructions, strict validation and full Docs CI including both languages and absence of the template in the site.
- [x] 2.4 Obtain independent editorial and technical review, fix findings, rerun affected checks and include the evidence in the implementation PR.
