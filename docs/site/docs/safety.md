---
id: safety
slug: /safety
title: Is it safe to run this assessment?
description: Review the host, project and network access before running gates. Keep credentials, sources and reports private.
---

Before you run a scan or confirm the Web warning, check who can reach
the project and what its commands can do.

## Check the host and network {#host}

**Stop if you cannot review the code or trust the host.** Gates run
natively on a working copy, without container isolation. They have the
permissions of the account running them on the CLI host or Web runner.
Even an approved command like `go test` can run project code.

- Use a trusted host with no access to credentials, sensitive files or
  production systems. Commands do not inherit your shell environment.
  They can still reach files and network services available to that account.
- Review the revision, dependencies, tests and
  [gate commands and arguments](./configuration.md). Skip unreviewed
  pull requests, including in [CI](./ci.md).
- Internal Go checks may fetch toolchains and dependencies through
  `proxy.golang.org`. Requests can reveal module paths. Stop if your
  project forbids these requests or needs private credentials to build.

## Review the source {#source}

- **Local CLI** — Check modified, untracked and ignored files. GateProof
  skips names such as `.env` but does not scan file contents for secrets
  during capture. Use a clean copy with synthetic data.
- **Git in the CLI** — Use a public repository and a direct HTTPS URL.
  Pin the reviewed commit SHA with `--ref`. Pass `--trust-remote` only
  after review. The flag authorizes execution.
- **Web** — Enter the HTTPS URL of an approved public or private repository.
  The server uses a read-only credential to fetch a private repository.
  It keeps that credential out of gate commands. Check the SHA and
  **Effective settings** before confirming trust.

Keep credentials out of URLs, arguments and YAML. If access fails,
[check the source and ref](./troubleshooting.md#source) before you
[retry setup](./assessment.md#source).

[File selection](./configuration.md#source) narrows the initial snapshot.
Local capture can read names in a selected file's parent directory while
skipping unrelated file contents and directory trees. Git still processes
pack data within the server or CLI limits, even when only a small tree is
materialized. Mandatory filters still exclude links and sensitive entries.
Once commands run, the host account's permissions determine what they can
access.

## Allow space for a scan {#storage}

Keep a local checkout available and avoid editing it while GateProof
captures it. Once capture finishes, the gates use that snapshot even
if the checkout changes or moves.

Allow temporary disk space for the snapshot and each active working
copy. Go dependency downloads and validation can use an extra working
copy while the original working copy is still present. Git acquisition
also needs space for pack processing.
Local and Git scans use the CLI host's temporary storage. Web reviews
and scans use the server's storage. The server releases review
captures after checking the project and job captures when the run
ends. Report retention is separate.

[Recover from temporary storage or cleanup errors](./troubleshooting.md#storage).

## Protect project data and reports {#privacy}

**Web** fetches the source on the server. If you choose **Use my YAML**,
validation sends the full file there. Check that you have permission to
share the code and configuration with that server. Use a dedicated browser
profile. The result is available to the
original browser session for 24 hours after completion by default.
Check **Available until**. A restart or lost cookie can cut access short.

**Saved reports** and logs can reveal paths and findings. Keep them
private and outside the project. JSON and HTML files never expire.
Delete copies you no longer need. Open HTML only from a trusted source.

To [reopen a saved JSON file](./reports.md#saved) without upload or
another run, use `gateproof report` or choose **Open JSON report**
in Web. The browser reads it locally.
