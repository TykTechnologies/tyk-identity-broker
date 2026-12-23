---
description: CI and repository traps in the broker. Read when a check fails for no clear reason, or before changing go.mod or a workflow.
paths: [".github/**", "ci/**", "go.mod", "go.sum", "version.go", ".gitignore"]
---

# Pitfalls

- **Lint, the Go tests and the build wait on `dep-guard`.** When `go.mod` or `go.sum` changes, it stays red until a reviewer adds the `deps-reviewed` label. Until then they have not run.
- **On a draft, the build and upgrade tests do not run,** so `Aggregated CI Status` is red. Lint and the Go tests do run.
- **`ci-tests.yml` runs only for `master` and `release-**`.** A pull request into any other branch, such as a stacked one, gets no lint and no Go tests: run them yourself.
- **A green lint job does not mean no findings.** golangci-lint exits 0 in CI and its findings go to SonarCloud. Run it locally to see them.
- **A local golangci-lint that fails with "export data version"** was built with an older Go than `go.mod` asks for. Use the version `.github/workflows/ci-tests.yml` pins, or newer.
- **After a merge into a release branch, the Go tests can be skipped.** Release branches keep older workflow files, where `dep-guard` fails on a push. Rely on the pull request's own run.
- **`drift / drift-check` compares generated files with gromit's templates** and is often red for reasons outside the pull request.
- **The Jira check rejects release-bot backports** (branches that start with `merge/release-`). On any other pull request it is real.
- **`.gitignore` ignores `*.json`.** A new JSON file, such as a test fixture, needs `git add -f`.
- **The version is a constant** in `version.go`. Raise it before the release is tagged.
