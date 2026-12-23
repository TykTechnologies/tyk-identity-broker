---
description: Where the broker's checks sit and the rules for changing them. Read before touching a login flow, a provider, constraints, sessions, tokens, the management API, TLS or logging.
paths: ["providers/**", "tothic/**", "toth/**", "tap/identity-handlers/**", "internal/jwe/**", "tyk-api/**", "backends/**", "api.go", "http_handlers.go", "main.go", "log/**"]
---

# Security

This code decides who may sign in to the Dashboard and the Portal. It is public; these are the rules for changing it. Report a weakness you find by email to security@tyk.io, as Tyk's [responsible disclosure policy](https://tyk.io/responsible-disclosure/) describes, never in an issue, a pull request, a commit or these files.

A change to any check below needs a person's review.

## Where the checks are

| What | Where |
|---|---|
| Management API secret | `IsAuthenticated` in `api.go` |
| Login state and session | `tothic/tothic.go` |
| Domain and group limits | `providers/constraints.go`, called by each provider |
| Encrypted ID tokens | `internal/jwe/JWE.go`: the accepted algorithms are listed there |
| Actions after a login | `tap/identity-handlers/tyk_handler.go` |

## Rules

- **Fail closed.** When a check has a missing value, an empty setting or an error, the login or request is refused.
- **Check before acting.** A provider checks the identity and the profile's constraints before it calls the identity handler. A new provider applies the same constraints as the others.
- **Treat everything from an identity provider or a browser as input:** claims, assertions, headers, query values and upstream responses.
- **Compare secrets in constant time,** and generate random values with `crypto/rand`.
- **Never log secrets, tokens, passwords or cookies.** Log the profile ID and the reason. Error responses follow the same rule.
- **Certificate checks stay on by default.** Only the operator's own setting turns them off.
- **An empty default never opens access.** When a new setting is needed to be safe, say so at startup.
- **Test the refusal,** not only the successful login: a wrong, a missing and an empty value.
