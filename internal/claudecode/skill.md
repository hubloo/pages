---
name: pages
description: Put an HTML page online for the people and the devices that reach this machine, with the `pages` command, and give its address. Use it when the user asks to publish, share, host or put online an HTML file, a report, a mockup, a prototype or a small static site, or wants to open one on their phone or on another computer.
---

# Pages

`pages` puts a folder of HTML files online from where it is, and prints its address:

```sh
pages publish report           # the folder report/, whose index.html opens first
pages publish dist my-tool     # under the name you give
pages list                     # the pages of this machine, and where their work is
pages remove my-tool           # takes a page offline, and leaves its work as it is
```

- **Only when the user asks.** Everyone who reaches the address reads the page. When it holds a
  password, a key or data about people, say so and wait for an answer before you publish it.
- **Give the address it prints**, as it is, in your answer.
- **A page is always a folder**, even for one HTML file: write `report/index.html`, never
  `report.html`, and publish `report`. A second HTML file goes into the same folder and is online at
  `…/report/<its name>.html`: link to it from `index.html`. For a file that exists already, make its
  folder and move it there as `index.html`; say that you moved it. Never write over a file that is
  there: when the folder exists already, ask whether the file belongs to that page.
- **The folder holds the page and nothing else**, since all of it is online: never a whole project.
- **An edit is online at once**, and so is a file you add: there is nothing to publish again.
- **Links inside a page are relative** (`./app.js`, not `/app.js`): a page is not at the root of
  the server. A bundler has a setting for it, such as `base: './'` in Vite.
- **A page that belongs to no project** is a folder made straight in the folder of the pages,
  `~/Pages` unless `PAGES_DIR` names another: it is online as soon as it is written, and
  `pages publish` on it prints its address.
- **When it says that the page goes with its folder**, tell the user, or publish it again with
  `--keep`, which makes a copy that stays.
- **Static pages only**: nothing runs on the server.

When a command fails, its message says what to do. `NAME_TAKEN` is a name that opens another page, and
`NOT_A_LINK` a folder the user made in the folder of the pages: say so, and choose another name. Use
`--replace` only for a page the user wants replaced.
