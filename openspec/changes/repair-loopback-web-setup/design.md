## Browser session

Implement the OpenAPI v1 loopback exception for this dedicated local
service. Only a direct plain HTTP request on the exact configured
127.0.0.1 numeric host and port may issue a session cookie without the
Secure attribute. Require Secure for TLS and all other transports.
Do not infer transport from forwarding headers or user agent. Keep
host-only HttpOnly SameSite=Strict, identical creation/deletion scope,
fixed lifetime, origin, header, admission and ownership checks. Keep
the existing cookie name and path for compatibility. HTTP is for a
dedicated trusted local environment only. Cookies span ports on one host.
Never put the token into JavaScript or storage. Installing a local CA
or teaching users to suppress browser protections is out of scope.

## Approved GitHub source

Prefer an exact entry. For a literal https://github.com/owner/repository
page with at most one trailing slash, allow lookup of its exact approved
.git clone spelling. Validate both path segments as ordinary GitHub
names. Reject ambiguous suffixes, dot segments, escapes, ports, nested
routes, credentials, query and fragment. Never generalize to other
hosts. Use only the operator entry for acquisition and credentials on
inspection, validation and launch. Keep submitted setup in review
identity. A different spelling requires a fresh review. No redirects,
destination changes, fallback fetches or arbitrary public sources.

## Explicit recovery

A rejected repository policy leaves the choice intact. With a selected
root Go target and no scenario override, offer the existing documented
vet example in EN/RU with its two scenario IDs. Show what the example
checks and that it replaces the repository configuration for this run.
Only an explicit click may load it into the existing replacement editor.
Keep the YAML visible, confirm replacing nonempty edits, reset obsolete
results and restore useful keyboard focus. Loading sends no request.
Do not parse repository YAML in the browser or infer allowed commands.
Validation can still refuse the example. No automatic retries, edits to
the repository, bypass of controls or mock data in the production bundle.
Use the same example file as the real browser suite. The generic selection,
validation and launch path stays independent of the language.
