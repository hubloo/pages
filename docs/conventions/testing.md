# Testing

- Every change comes with its tests. Go keeps 90 % of statements covered (`make test`, which runs
  `scripts/coverage.sh`); `main.go` is left out.
- testify, the race detector, `t.Context()`, temporary directories (`t.TempDir()`).
- `go test ./...` passes on the machine of any contributor with nothing to set up. No test depends on
  a variable of the environment a developer would set (a test sets its own, with `t.Setenv`), on the
  network, or on the load of the machine: a test waits for a signal of the work it waits for, never a
  sleep.
- The folder of the pages of a test is a temporary one, never the one of the user.
- Tests that share nothing (no `t.Setenv`) call `t.Parallel()`.
- `scripts/release.sh` is tested by `scripts/release_test.sh` (`colony run test:release`): each test
  replays a history on a throwaway repository, with a bare origin and a fake `gh`, and drives the
  questions of the script with `expect`. It runs with `/bin/bash`, the bash 3.2 of macOS.
- CI runs the tests on Linux and on macOS, each job within two minutes.
- Before pushing: `make lint` and `make test`.
