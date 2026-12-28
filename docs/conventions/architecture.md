# Architecture

## One program

Pages is one binary, `pages`, built from `main.go`. `pages serve` is the server; the other commands
read and write the folder themselves, and ask the server only whether an address opens. There is no
database: the folder is the state, and the server reads it at each request, so a restart has nothing
to restore.

## A page

A page is a folder of HTML files, even for one file, so that others can join it at the same address.
It is an entry of the folder of the pages, `~/Pages` by default:

| Entry                          | Made by          | Its work                                                |
| ------------------------------ | ---------------- | ------------------------------------------------------- |
| a link                         | `pages publish`  | stays where it is: an edit shows on the next load       |
| a link to an entry of `.kept/` | `publish --keep` | a copy, which stays when the original goes              |
| a folder                       | the user         | is the entry: no command writes over it, nor deletes it |

A link whose work is gone is not a page any more: it is not listed, and its name is free. A file at
the root of the folder of the pages is not one either: it is not served.

The server runs as the user, so a link may lead to anything they can read, and to nothing else.

## What is never online

- A file or a folder whose name starts with a dot, at any depth.
- A file at the root of the folder of the pages.
- The home folder of the user, a folder above it, or a git repository without an `index.html` at its
  root: `publish` refuses them, as it does a file alone and a folder without an HTML file.
