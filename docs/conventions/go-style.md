# Go style

## Layout

```
main.go             the one binary: declares the program and its commands, no logic
internal/app/       the commands, one file each, and the assembly of the server
internal/config/    the configuration of the server and of the commands
internal/<domain>/  the code of a domain, and module.go when it gives Fx something
pkg/kit/            the shared kit: cli, config, logger
pkg/version/        the build metadata, set by -ldflags or read from what go install records
```

`main.go`, at the root of the module, is the one Go file there and the one binary: it is what makes
`go install github.com/hubloo/pages@latest` give a command named `pages`. Never add a `cmd/`
directory, nor another binary.

## Fx

- One `var Module = fx.Module("<name>", ...)` per package that gives Fx something. A package that
  gives Fx nothing has no module.
- Constructors are named `New<Thing>`.
- Lifecycle hooks are registered where the server is assembled, `internal/app`.

## Interfaces

- An interface is added when it has two implementations. A function type is enough for one call.
- Receivers are short and the same through a type.
- `ctx context.Context` is the first parameter of anything that uses the network or can block.

## The command line

- A command writes to the writers cobra gives it, never to `os.Stdout`: what a script reads on the
  output, what a person reads on the error output.
- The exit codes: 0 done, 1 the command failed, 2 refused. A command ends with a `*cli.ExitError`
  (`pkg/kit/cli`) for a code other than 1.
- The error of a command says what to do next: an agent reads it.

## Errors

- Domain errors are sentinel values whose text is a stable `SCREAMING_SNAKE_CASE` code.
- Check with `errors.Is` / `errors.As`; wrap with `fmt.Errorf("%w: context", err)`.

## Logging

- `zerolog.Logger` is injected through Fx; the global logger is forbidden.
- Log fields, not formatted strings.

## Enforced by the linter

`golangci-lint` forbids reading the environment outside `pkg/kit/config`, `fmt.Print*`, the global
logger, and imports of `internal/` from `pkg/`.
