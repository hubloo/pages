# pages

Pages puts HTML pages online from where they are. A folder holds them, and a page whose work is
elsewhere is a link in it: the server reads the folder at each request, and the commands write it.

Pages is one Go program, `pages`: `pages serve` is the server, and every other command works on the
folder. It is open source (Apache-2.0) and installed with `go install github.com/hubloo/pages@latest`.

## Hard rule

**Before you touch a topic, read the doc that covers it.** Do not infer rules from the existing
code. If a doc and the code disagree, the doc wins: fix the code, or update the doc in the same
change.

| Topic                                      | Doc                                                                  |
| ------------------------------------------ | -------------------------------------------------------------------- |
| Architecture, what is never online         | [docs/conventions/architecture.md](docs/conventions/architecture.md) |
| Go code: layout, Fx, naming, errors        | [docs/conventions/go-style.md](docs/conventions/go-style.md)         |
| Tests, coverage                            | [docs/conventions/testing.md](docs/conventions/testing.md)           |
| Comments                                   | [docs/conventions/comments.md](docs/conventions/comments.md)         |
| Branches, commits, pull requests, releases | [docs/conventions/git.md](docs/conventions/git.md)                   |
| Configuration, environment variables       | [docs/conventions/config.md](docs/conventions/config.md)             |

## Layout

```
main.go              the program pages and its commands, the one Go file at the root
internal/app/        the commands, and the server they start
internal/config/     the configuration, read from the environment
internal/library/    the folder of the pages: links, copies, names
internal/site/       the web site: the pages and the home page
internal/claudecode/ the skill of Claude Code
pkg/kit/             the shared kit: cli, config, logger
pkg/version/         the build metadata
docs/conventions/    the conventions
scripts/             repository scripts
```

## Everyday commands

`make help` lists them. The ones you need most: `make install` (once, for the git hooks),
`make build`, `make lint`, `make test`.

## Language

Everything in the repository is written in English: code, comments, docs, error messages and logs.

## Never

- Mention Claude or any AI in commits, PR titles, PR descriptions or code comments. Claude Code is
  named only as an agent Pages plugs into.
- Commit anything under `docs/superpowers/` or `.superpowers/`.
- Read the environment outside `pkg/kit/config`.
- Copy, move or change the work of the user to put it online: a page is a link, unless they ask for
  a copy.
- Write a private name anywhere: code, docs, tests, examples, commits, pull requests. Nothing of a
  person, a company or a client. An example uses a made-up name, `example.com`, or an address
  reserved for documentation (`192.0.2.0/24`).

## Colony

This repository runs through [Colony](https://github.com/hubloo/colony). In an environment
(`colony env show` says which one you are in), run the commands of colony.yaml through it:
`colony test`, `colony lint`, `colony build`, `colony format`, and `colony check` before you push;
`colony run <name>` runs one declared under `extra:`.
