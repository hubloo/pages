# Configuration

- Pages needs no configuration: every setting has a default.
- The environment is read only by `pkg/kit/config`, into structs tagged `env:"…"`.
- Every variable Pages reads starts with `PAGES_`, but for `CLAUDE_CONFIG_DIR`, which is the one of
  Claude Code.
- The server and the commands read the same variables: give both the same ones, in the profile of
  your shell for instance. A variable left empty counts as unset.

| Variable           | Default                | What                                            |
| ------------------ | ---------------------- | ----------------------------------------------- |
| `PAGES_DIR`        | `~/Pages`              | the folder of the pages, an absolute path       |
| `PAGES_ADDRESS`    | `127.0.0.1:3793`       | where the server listens                        |
| `PAGES_URL`        | `http://PAGES_ADDRESS` | where people open the pages, through your proxy |
| `PAGES_TITLE`      | `Pages`                | the title of the home page                      |
| `PAGES_LOG_LEVEL`  | `info`                 | `debug`, `info`, `warn` or `error`              |
| `PAGES_LOG_PRETTY` | `false`                | lines for a person rather than JSON             |
