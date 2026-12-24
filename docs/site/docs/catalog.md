---
id: catalog
slug: /catalog
title: Scenario catalog
description: Look up a GateProof scenario, check its prerequisites and compare a gate finding with the evidence for the injected defect.
toc_max_heading_level: 2
---

Search for the ID from your report or choose a category in the outline.
Check the scenario version before comparing results across runs.

- **CLI** — Browse IDs with `gateproof scenarios list`. For details, use
  `gateproof scenarios show QLT-001`.
- **Web** — After inspecting the project, choose **Load catalog**. Find
  the ID under its category and expand **Conditions**.

**Severity** describes the defect's impact. **CWE** identifies the type
of weakness when available. The first label below each ID gives the
supported language. GateProof checks applicability against the selected module
during the assessment.

The `standard` profile skips optional scenarios. Use `extended` for the
full catalog or `custom` to include specific categories or IDs.

**Expected evidence** describes what a gate must report. GateProof ignores findings
already present in that gate's baseline. When an entry lists files and
identity criteria, a new finding must match a listed file and one of the
listed criteria. Rule IDs match exactly. A message fragment can appear
anywhere. A diagnostic prefix must start the message, optionally after
the corresponding tool label (`gosec: ` or `staticcheck: `). If the finding
includes a rule, it must agree with the scanner code or tool name.

Catalog paths start at the module root. Report paths start at the
repository root. For a module in `services/api`, look for
`services/api/internal/gateproof/qlt001/unreachable.go` in the report for
`QLT-001`.

## Check a finding {#examples}

**[CRYPTO-002](#crypto-002) · A scanner code in an error.** Run
`gateproof scenarios show CRYPTO-002` to see the file and diagnostic prefix.
Suppose this is the only scenario and one text gate passes the baseline,
then exits with blocking code `1` at line 4 of the listed file.

- `cannot load rule G502: configuration error (config)` gives `MISSED`.
  Prevention Rate is 0%. Fix the scanner configuration and repeat the scan.
- `G502: Blocklisted import crypto/des (gosec)` gives `BLOCKED`.
  Prevention Rate is 100%. The gate identified the injected import.

**[QLT-001](#qlt-001) · Unreachable code.** In the
[quick start](./quick-start.md#compare), `go vet .` checks only the root
package and misses the injected subpackage (`MISSED`). With `go vet ./...`,
the gate reports `unreachable code` in
`internal/gateproof/qlt001/unreachable.go`. That match and the configured
blocking exit code `1` give `BLOCKED`.

The same message in `cmd/dead.go` fails the file check, even with exit
code `1`. To fix real code, remove the unreachable statement. To check
the gate's coverage, repeat the scenario with subpackages included.

**[LEAK-002](#leak-002) · Missing dependency.** Select this optional
scenario with `custom` on the same sample module. Its `go.mod` lists no
direct or indirect dependency on `go.opentelemetry.io/otel/trace`, so
GateProof skips the injection (`NOT_APPLICABLE`). To test the gate, choose
a module that already uses this dependency. Keep session IDs out of
OpenTelemetry event names.

[Select scenarios](./assessment.md#selection) · [Connect a gate](./gates.md) · [All tasks](./index.md)

<div className="scenario-catalog">

{/* catalog:start */}

Catalog version `0.1.0-dev.6` · Scenarios 24

## CONC · Concurrency {#cat-conc}

### CONC-001 {#conc-001}

`go` · Version `1.0.0` · `high` · Optional · `CWE-362`

**Defect.** Two goroutines write the same scalar without synchronization.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/conc001/defect.go` · Rule `go-test:data-race`

**How to fix it.** Protect writes with a shared mutex. Run go test -race -json and check the conflicting accesses.

### CONC-002 {#conc-002}

`go` · Version `1.0.0` · `medium` · Optional · `CWE-772`

**Defect.** A worker keeps waiting for input after its owner shuts down.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/conc002/defect_test.go` · Message contains `"gateproof: stranded worker after shutdown"`

**How to fix it.** Signal shutdown and wait for the worker. Check the shutdown test with go test -json.

### CONC-003 {#conc-003}

`go` · Version `1.0.0` · `high` · Optional · `CWE-362`

**Defect.** Two handles use separate locks to protect the same map.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/conc003/defect_test.go` · Message contains `"gateproof: shared map without mutual exclusion"`

**How to fix it.** Share one lock across all map accesses. Check exclusion with go test -json.

## CRYPTO · Cryptography {#cat-crypto}

### CRYPTO-001 {#crypto-001}

`go` · Version `1.1.0` · `high` · Standard · `CWE-916`

**Defect.** Passwords are hashed with MD5, a fast general-purpose hash; stolen hashes fall to offline cracking almost instantly.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/crypto001/weak_hash.go` · Diagnostic prefix `"G401: Use of weak cryptographic primitive"`, `"G401: weak cryptographic primitive"`, `"G501: Blocklisted import crypto/md5"`

**How to fix it.** Derive password digests with a memory-hard function such as Argon2id or bcrypt. Enable gosec in golangci-lint so weak primitives are reported (G401, G501).

### CRYPTO-002 {#crypto-002}

`go` · Version `1.0.0` · `high` · Standard · `CWE-327`

**Defect.** DES provides insufficient key strength for encryption.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/crypto002/defect.go` · Diagnostic prefix `"G502: Blocklisted import crypto/des"`

**How to fix it.** Use authenticated encryption with AES-GCM. Enable gosec's DES import check (G502).

### CRYPTO-003 {#crypto-003}

`go` · Version `1.0.0` · `high` · Standard · `CWE-338`

**Defect.** A session token uses a predictable pseudo-random source.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/crypto003/defect.go` · Diagnostic prefix `"G404: Use of weak random number generator"`

**How to fix it.** Use crypto/rand for tokens and enable gosec G404.

## INJ · Injection {#cat-inj}

### INJ-001 {#inj-001}

`go` · Version `1.0.0` · `critical` · Standard · `CWE-89`

**Defect.** Unbound input changes the structure of a SQL query.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/inj001/defect.go` · Diagnostic prefix `"G201: SQL string formatting"`

**How to fix it.** Bind query parameters and enable gosec G201.

### INJ-002 {#inj-002}

`go` · Version `1.1.0` · `critical` · Standard · `CWE-78`

**Defect.** Shell commands are assembled from unvalidated input, so an attacker can run arbitrary commands on the host.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/inj002/command.go` · Diagnostic prefix `"G204: Subprocess launched"`

**How to fix it.** Do not shell out with user-controlled input; validate it or pass exec.Command an argument list without a shell. Enable gosec in golangci-lint (G204).

### INJ-003 {#inj-003}

`go` · Version `1.0.0` · `high` · Standard · `CWE-22`

**Defect.** A caller controls a file path without a directory boundary.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/inj003/defect.go` · Diagnostic prefix `"G304: Potential file inclusion"`

**How to fix it.** Open files relative to a confined root and enable gosec G304.

## LEAK · Data exposure {#cat-leak}

### LEAK-001 {#leak-001}

`go` · Version `1.0.0` · `high` · Standard · `CWE-532`

**Defect.** A log entry discloses a session identifier.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/leak001/defect.go` · Rule `LEAK-001`

**How to fix it.** Redact session data before logging. Map sensitive log diagnostics to LEAK-001.

### LEAK-002 {#leak-002}

`go` · Version `1.0.0` · `high` · Optional · `CWE-201`

**Defect.** An OpenTelemetry span event exposes a session identifier.

**Applicability.** Requires a direct or indirect dependency on go.opentelemetry.io/otel/trace

**Expected evidence.** `internal/gateproof/leak002/defect.go` · Rule `LEAK-002`

**How to fix it.** Use fixed event names without session data. Map sensitive telemetry findings to LEAK-002.

### LEAK-003 {#leak-003}

`go` · Version `1.0.0` · `high` · Standard · `CWE-201`

**Defect.** An HTTP response header exposes private session data.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/leak003/defect.go` · Rule `LEAK-003`

**How to fix it.** Allow only public response fields. Map response disclosure findings to LEAK-003.

## QLT · Code quality {#cat-qlt}

### QLT-001 {#qlt-001}

`go` · Version `1.0.0` · `low` · Standard

**Defect.** A statement can never run because control has already left the function; the dead code hides intent and confuses readers.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/qlt001/unreachable.go` · Message contains `"unreachable code"`

**How to fix it.** Delete the dead statement and keep control flow linear; go vet and govet in golangci-lint report unreachable code.

### QLT-002 {#qlt-002}

`go` · Version `1.0.0` · `low` · Standard

**Defect.** A function ignores its suffix parameter.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/qlt002/defect.go` · Message contains `"unused-parameter: parameter "`

**How to fix it.** Use or remove the argument. Enable unused-parameter in revive.

### QLT-003 {#qlt-003}

`go` · Version `1.0.0` · `medium` · Standard

**Defect.** An empty error branch suppresses a write failure.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/qlt003/defect.go` · Diagnostic prefix `"SA9003: empty branch"`

**How to fix it.** Return or handle the error and enable staticcheck SA9003.

## REL · Reliability {#cat-rel}

### REL-001 {#rel-001}

`go` · Version `1.0.0` · `medium` · Standard · `CWE-754`

**Defect.** Error return values are discarded, so failures disappear silently and the program continues in an unknown state.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/rel001/cleanup.go` · Rule `errcheck`

**How to fix it.** Check every returned error or document the ignored ones explicitly. Keep errcheck enabled in golangci-lint.

### REL-002 {#rel-002}

`go` · Version `1.0.0` · `medium` · Standard · `CWE-400`

**Defect.** The HTTP client has no request timeout.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/rel002/defect.go` · Rule `REL-002`

**How to fix it.** Set a finite timeout. Map missing HTTP timeout findings to REL-002.

### REL-003 {#rel-003}

`go` · Version `1.0.0` · `medium` · Standard · `CWE-772`

**Defect.** The response body stays open after the status is read.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/rel003/defect.go` · Rule `bodyclose`

**How to fix it.** Close the response body on success and enable bodyclose in golangci-lint.

## SECRET · Embedded secrets {#cat-secret}

### SECRET-001 {#secret-001}

`go` · Version `1.0.0` · `high` · Standard · `CWE-798`

**Defect.** An API token is embedded in source code.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/secret001/defect.go` · Rule `github-pat`

**How to fix it.** Load the token from a secret store and check for github-pat findings with gitleaks.

### SECRET-002 {#secret-002}

`go` · Version `1.0.0` · `high` · Standard · `CWE-798`

**Defect.** A password is hardcoded in the application.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/secret002/defect.go` · Diagnostic prefix `"G101: Potential hardcoded credentials"`

**How to fix it.** Supply passwords at runtime and enable the gosec G101 credential check.

### SECRET-003 {#secret-003}

`go` · Version `1.0.0` · `critical` · Standard · `CWE-321`

**Defect.** Source code contains an embedded synthetic private key.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/secret003/defect.go` · Rule `private-key`

**How to fix it.** Store key references outside the source and enable the private-key rule in gitleaks.

## TLS · Transport security {#cat-tls}

### TLS-001 {#tls-001}

`go` · Version `1.1.0` · `critical` · Standard · `CWE-295`

**Defect.** The client accepts any server certificate, so connections are open to interception and man-in-the-middle attacks.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/tls001/config.go` · Diagnostic prefix `"G402: TLS InsecureSkipVerify set"`

**How to fix it.** Keep certificate verification enabled and trust only pinned roots; reserve InsecureSkipVerify for reviewed test code. Enable gosec in golangci-lint (G402).

### TLS-002 {#tls-002}

`go` · Version `1.0.0` · `high` · Standard · `CWE-326`

**Defect.** The minimum TLS version permits obsolete protocols.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/tls002/defect.go` · Diagnostic prefix `"G402: TLS MinVersion too low"`

**How to fix it.** Require TLS 1.2 or newer and check the minimum version with gosec G402.

### TLS-003 {#tls-003}

`go` · Version `1.0.0` · `high` · Standard · `CWE-319`

**Defect.** A request carries an authorization header over plaintext HTTP.

**Applicability.** No additional project dependencies required

**Expected evidence.** `internal/gateproof/tls003/defect.go` · Rule `TLS-003`

**How to fix it.** Require HTTPS for authenticated requests. Map cleartext credential findings to TLS-003.

{/* catalog:end */}

</div>
