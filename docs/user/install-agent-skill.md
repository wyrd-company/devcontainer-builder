---
title: Install the bundled agent skill
product: dcbuild
order: 8
---

`dcb` bundles an agent skill describing its commands, JSON envelopes, and exit codes. Use these steps to inspect the bundled skill and install it into a workspace or agent skills directory.

![Terminal recording showing dcb skills --list and dcb skills install --dir writing the bundled SKILL.md and reporting its path in the installed JSON array.](assets/install-skill.gif)

In this recording we list bundled skills, install the `dcb` skill into `.agents/skills`, and confirm the written `SKILL.md` file.

## List and inspect the bundled skill

List available bundled skills or print the full skill contents:

```sh
dcb skills --list
dcb skills dcb
```

`dcb skills --list` prints one JSON result line whose `skills` array lists each bundled skill's `name`. Omitting `--list` includes each skill's Markdown `content`.

## Install the skill to a directory

Install the bundled skill into your target directory with `dcb skills install --dir`:

```sh
dcb skills install --dir .agents/skills
```

`dcb` writes `SKILL.md` inside `.agents/skills/dcb/` and prints the destination path in its JSON result:

```json
{"installed":["/path/to/workspace/.agents/skills/dcb/SKILL.md"],"outcome":"success"}
```

![Terminal screenshot showing dcb skills --list, dcb skills install --dir .agents/skills returning the installed path, and ls confirming SKILL.md.](assets/install-skill.png)

In the capture above, `dcb skills install --dir .agents/skills` writes `.agents/skills/dcb/SKILL.md` and returns its path in the `installed` array.

## Verify the installed file

Confirm that `.agents/skills/dcb/SKILL.md` exists and is readable:

```sh
ls -la .agents/skills/dcb/SKILL.md
```
