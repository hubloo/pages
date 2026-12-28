# Pages

Put the HTML pages of your coding agents online, from where they are.

- **One command, one address.** `pages publish report` prints a link anyone on your network can open.
- **Nothing is copied.** A page is a link to the folder you work in: an edit shows on the next load.
- **Your agent does it for you.** Say "publish this", and it answers with the address.
- **Nothing to manage.** The pages are the entries of a folder: no database, no build, no account.

## Why

Coding agents write HTML all day: a report, a mockup, a small tool. The file then sits on the machine
where the agent works, often one you reach over the network, and showing it to someone means copying
it, sending it, or starting a server on a port you will forget.

Pages is that server, once and for all. It serves one folder, `~/Pages`, and `pages publish` puts a
link to your work in it. The work stays in its project, and the page follows it.

## Requirements

- Go 1.27.1 or later, to install it.
- macOS or Linux.

## Install

```sh
go install github.com/hubloo/pages@latest
```

`@latest` is the last release. The notes of each version are in the
[releases](https://github.com/hubloo/pages/releases).

Go puts the command in the binaries folder of your Go workspace: add that folder to your `PATH` if
your shell does not find `pages`.

Start the server, and leave it running with what starts your other services:

```sh
pages serve
```

It listens on `127.0.0.1:3793`, for this machine alone. To open the pages elsewhere, put your own
proxy in front of it, then say which address it answers on, to the server and to the shells you
publish from:

```sh
export PAGES_URL=https://pages.example.com
```

With [Tailscale](https://tailscale.com), `tailscale serve --bg 3793` is such a proxy, for the devices
of your network only.

## Use

```sh
pages publish report            # puts the folder online, and prints its address
pages publish dist my-tool      # under the name you give
pages list                      # the pages of this machine, and where their work is
pages remove my-tool            # takes a page offline, and leaves its work as it is
```

A page is always a folder, even for one HTML file: its `index.html` opens first, and any file you add
to it is online at once, next to it. `publish` refuses a file alone, and says which folder to make.

A folder you make straight in `~/Pages` is online too. The address of the server itself lists every
page.

A page goes when its folder does. `pages publish --keep` makes a copy instead, for the work of a
temporary folder or of a git worktree: `publish` tells you when a page is in one.

A page is not at the root of the server, so its links are relative: `./app.js`, not `/app.js`.

## With your agents

```sh
pages setup claude-code
```

gives Claude Code a skill that tells it when to publish a page, and how. `pages setup claude-code
--remove` takes it away. Any other agent that runs commands can use `pages` as you do.

## Trust

- Pages has no accounts and no passwords: whoever reaches its address reads every page. What decides
  who reaches it is your proxy or your network.
- It serves files, and runs nothing. A file or a folder whose name starts with a dot is never online,
  and `publish` refuses your home folder or a whole repository.
- The pages of a server share one address, so a browser lets the scripts of one read the others.
  Publish only pages you trust.

## Documentation

- [The configuration](docs/conventions/config.md): every variable, and its default.

## Contributing

Start with [the guide for contributors](AGENTS.md): it explains how the repository is organized,
the everyday commands, and the conventions to read before you change a topic.

## License

Pages is licensed under the [Apache License, Version 2.0](LICENSE).
