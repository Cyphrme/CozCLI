# AGENTS.md

`coz` is the command line client for the
[Coz](https://github.com/Cyphrme/Coz) cryptographic JSON messaging
specification. It is a thin wrapper over the Go reference implementation.
Keep it light: no heavy tests and no copied test vectors. If Coz is wrong, fix
Coz.

## Build and test
- Build: `go build ./cmd/coz`
- Run without installing: `go run ./cmd/coz <command>`
- Check: `go vet ./...` and `gofmt -l .`
- To try an unreleased Coz, add `replace github.com/cyphrme/coz => ../Coz` to
  `go.mod`, and don't commit it.

## Output
Results go to stdout and errors to stderr. A failure exits with status 1.

## Conventions
- Commit messages start with a label: `fix:`, `feat:`, `refactor:`, `test:`,
  `doc:`, `build:`.
- Every function has a doc comment of the form `// Name verbs ...`.
- New files only when they follow an existing pattern in the repo.
- Wrap Markdown at 80 columns.
- Keep the README's command examples current.
- Pull requests are made from forks.
