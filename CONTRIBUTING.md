# Contributing to clue-core

Thanks for your interest in improving clue-core. This document covers local
setup, the checks we expect before a pull request, and the conventions used in
the repository.

## Prerequisites

- Go 1.26 or newer (the version in `go.mod`).
- Git.
- For backend-specific work, access to the relevant service or device (AWS KMS,
  GCP KMS, Azure Key Vault, HashiCorp Vault, a PKCS#11 HSM, or a USB hardware
  wallet). These are not needed to run the default test suite.

## Development setup

```sh
git clone https://github.com/pat3icki/clue-core.git
cd clue-core

go build ./...
go test ./...
```

Dependencies are vendored in `vendor/` and committed. Go uses them
automatically, so a normal build does not need network access. Do not edit files
under `vendor/` by hand. If you change a dependency, run:

```sh
go mod tidy
go mod vendor
```

and include the vendor changes in the same commit.

There is no Makefile; use the standard Go toolchain directly.

## Before opening a pull request

Run the following checks from the repository root before opening a pull request:

```sh
gofmt -l $(git ls-files '*.go' ':!:vendor/**')  # list non-vendor files needing formatting
go vet ./...
go build ./...
go test ./...
```

Formatting output should be empty for the files you changed. `vendor/` is
excluded on purpose; do not format vendored code.

If a check fails because of unrelated, in-progress scaffolding under `internal/`,
note that clearly in the pull request instead of hiding it.

Please also:

- Add or update tests for any behavior change.
- Keep examples and package documentation in sync with the code.
- Keep the change focused; avoid unrelated formatting or refactoring.

## Code guidelines

- Write idiomatic Go and keep the files you change `gofmt`-clean.
- Document every exported identifier. Put package documentation in `doc.go` or
  above the `package` clause.
- Return errors rather than panicking in library code. Use sentinel errors in
  `errors.go` and wrap them with `%w` and a package prefix, for example
  `fmt.Errorf("nonce: parse record: %w", err)`.
- Accept `context.Context` as the first argument and propagate it to network and
  backend calls.
- Validate required configuration at the API boundary.
- Do not mutate caller-owned data, and do not store private keys or credentials
  in the repository, logs, or test fixtures.
- Keep dependencies minimal. Prefer the standard library and existing
  `go-ethereum` helpers.

Package-specific rules matter here. In particular:

- Signatures are 65-byte `[R || S || V]`, low-S, with `V` in `{0, 1}`.
- `packcc` packs are append-only; existing entries are never edited or reordered.
- Signing keys stay in external backends; only public keys and signatures cross
  the boundary.

## Commit messages

Use [Conventional Commits](https://www.conventionalcommits.org/) with an optional
package scope, written in the imperative mood:

```
pkg/signer: support a new KMS backend
packcc: reject entries after delete
nonce: validate treasury record
docs: document vendored dependency updates
chore: sync vendor
```

Keep the subject under about 72 characters. Add a body when the change needs
context, and reference issues where applicable.

## Pull requests

- Open a pull request against `main` from a topic branch.
- Describe what changed and why, link the relevant issue, and call out any
  behavior, compatibility, or security implications.
- Make sure the checks in "Before opening a pull request" pass locally.
- Be responsive to review feedback. Reviewers may ask for tests, documentation,
  or a narrower scope.

## Reporting bugs

Open a GitHub issue with:

- the commit or version you tested,
- your OS and Go version,
- the backend or network involved, if relevant,
- a minimal reproduction, and
- the expected and actual behavior.

Redact private keys, seed phrases, tokens, PINs, cloud account IDs, and any other
sensitive values from logs and reproductions.

## Security issues

Do not report security vulnerabilities in a public issue. Use GitHub's private
vulnerability reporting for this repository, or contact the maintainers
privately, and include enough detail to reproduce and assess the impact. Please
allow time for a fix before disclosing the issue publicly.

## License

clue-core is released under the BSD 3-Clause License. By submitting a
contribution, you agree that it is licensed under the same terms.
