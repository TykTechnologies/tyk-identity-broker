---
description: How to run and write the broker's tests, what CI adds, and how to test a change inside the Dashboard or the Developer Portal. Read before adding or running tests.
paths: ["**/*_test.go", "bin/ci-tests.sh", "docker-compose.test.yml", "configuration/testdata/**"]
---

# Testing

## Locally

- `go test ./...` needs no services. The MongoDB tests run only with `TYK_IB_STORAGE_STORAGETYPE=mongo`.
- `docker compose -f docker-compose.test.yml up -d --wait` starts the Redis and MongoDB versions CI uses, on ports 6379 and 27017. Those ports are fixed in the tests.
- `./bin/ci-tests.sh file` runs what CI runs: `go vet`, `gofmt -s`, `goimports`, then every package with `-race`. It needs `goimports` on `PATH`. `mongo-mgo` and `mongo-official` run the same suite on MongoDB, once per driver. A change to `backends/`, `data_loader/` or stored profiles needs both.
- The script stops at the first unformatted file, before any test.

## Writing a test

- Test a provider against a local `httptest` server, never a public one.
- `main.go` skips the service's startup under `go test`, so handler tests set the package variables they need, such as the profile store.
- A test that sets an environment variable uses `t.Setenv`, so it does not leak into the next one.
- For a profile field, cover a profile stored without it as well as with it.

## Inside the Dashboard or Portal

The tests here do not cover how a host application embeds the broker. Check a change that affects embedded sign-in in the host too:

1. Push the branch, then pin the host to its commit ([AGENTS.md](../../AGENTS.md#changing-this-repo-with-the-dashboard-or-portal)).
2. Run the host's own SSO tests: `dashboard/sso_test.go` in `TykTechnologies/tyk-analytics`; `app/sso/` and `model/tib/` in `TykTechnologies/portal`.
3. To try a login, start the host from that checkout. With kyt, Tyk's local environment, that is `./kyt.sh run-env dashboard --build`, or `./kyt.sh run-env dashboard --with-app portal --build` for the Portal. kyt does not clone this repository: the pin in the host's `go.mod` is what brings the change in, so check it before trusting a result.

If you could not do this, say in the pull request that the change was not tested in the host.
