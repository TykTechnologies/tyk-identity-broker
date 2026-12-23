---
description: What the Dashboard, the Developer Portal and running deployments rely on in the broker, and the rules for changing it. Read before changing an exported name, a profile field, a setting, stored data, an API response or go.mod.
paths: ["tap/**", "providers/**", "tothic/**", "initializer/**", "tyk-api/**", "error/**", "data_loader/**", "backends/**", "configuration/**", "api.go", "go.mod"]
---

# Compatibility

## The library

- **The Dashboard and Portal import `tap`, `providers`, `tothic`, `initializer`, `tyk-api` and `error`;** the Dashboard also imports `data_loader`. Exported names there are a contract, including the package variables a host sets. Search both repositories before changing one.
- **`tap.AuthRegisterBackend` is implemented by the hosts,** over their own databases. Adding a method to it breaks their build; so does adding one to `TAProvider` or `IdentityHandler` for anyone who implements them. Prefer a new, optional interface.
- **Hosts do not run `main.go`.** Setup added there never happens in the Dashboard or Portal: give it a function in `initializer/` with a default that keeps today's behaviour, as `SetTLSCipherSuites` does.

## Profiles

- **Field names in `tap.Profile` are stored data and API at once:** the `json` and `bson` names are in profile files, MongoDB, the management API and the hosts' own storage. Add fields; never rename or retype one. The zero value must mean what profiles without the field do today.
- **The Portal copies the profile field by field** into its own model (`model/tib/profile.go` there). A new field does nothing in the Portal until it is added there too.
- Provider names (`constants/constants.go`), action names (`tap/action.go`) and provider types are stored in profiles as well.
- `ProviderConfig` and `IdentityHandlerConfig` have no fixed type: the Portal passes its own map type. Read them through JSON, not with a type assertion on one map type.

## The service

- Settings come from `tib.conf`, then `TYK_IB_*` variables built from the field names, so renaming a field in `configuration/` breaks both. A deprecated setting keeps working, as `Hosts` does next to `Addrs`.
- Keep the routes, status codes and JSON shapes of `/api/profiles` and `/auth/...`. Callback URLs are registered with customers' identity providers.
- Data in Redis must stay readable during a rolling upgrade.

## `go.mod`

- **A dependency raised here is raised in every host.** Go picks the highest version any module asks for, so say in the pull request what changes and why.
- **`replace` lines apply only to the standalone service.** A host uses its own, so a fix that relies on a `replace` here needs the same line in the Dashboard and Portal.
- `TykTechnologies/tyk` is pinned to an old commit, while the hosts build with a much newer one. Only `certs` is used from it; keep it that way, and check that a change to that use compiles in a host.
