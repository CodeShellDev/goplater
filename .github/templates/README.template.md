<!--
# The following comment will appear as empty,
# because it has already been consumed and processed by Goplater

# misc
+{{ $gplt := `<img width="48" src="./images/goplater_gplt.png" style="vertical-align: middle">` }}
+{{ $gplugin := `<img width="64" src="./images/goplater_gplugin.png" style="vertical-align: middle">` }}

# imports
+{{ import "commands" "./commands" }}
+{{ import "contents" "./contents" }}
+{{ import "composer" "./composer" }}
+{{ import "images" "./images" }}
+{{ import "terminal" "./terminal" }}

# library commands
+{{ $intCmds := call "commands.renderCommandDocs" "internals/template/plugin" }}
+{{ $stdCmds := call "commands.renderCommandDocs" "pkg/gplt/plugins/std" }}
+{{ $coreCmds := call "commands.renderCommandDocs" "pkg/gplt/plugins/core" }}
+{{ $extCmds := call "commands.renderCommandDocs" "pkg/gplt/plugins/ext" }}

+{{ $cmds := concat $intCmds $coreCmds $stdCmds $extCmds }}

+{{ $cmdContents := call "contents.indentTabs" (call "contents.renderContentSection" $cmds 3) 1 }}
-->

<p align="center">
    <img width="256" height="256" alt="Goplater Logo" src="./images/goplater.png">
</p>

<h1 align="center">Goplater</h1>

<div align="center">
    <h3>Go templates with superpowers</h3>
    Read files, call APIs, parse JSON, YAML and Markdown and write your own template functions<br>
</div>

<br>

<div align="center">
    <a href="https://github.com/CodeShellDev/goplater/releases">
        <img 
            src="https://img.shields.io/github/v/release/CodeShellDev/goplater?sort=semver&logo=github&label=Release" 
            alt="GitHub release">
    </a>
    <a href="https://github.com/CodeShellDev/goplater/stargazers">
    <img 
		src="https://img.shields.io/github/stars/CodeShellDev/goplater?style=flat&logo=github&label=Stars" 
		alt="GitHub stars">
    </a>
    <a href="https://matrix.to/#/#codeshelldev.oss.goplater:matrix.org">
        <img 
            alt="Matrix" 
            src="https://img.shields.io/matrix/codeshelldev.oss.goplater%3Amatrix.org?style=flat&color=blue&logo=matrix&label=Chat">
    </a>
    <a href="./LICENSE">
        <img 
            src="https://img.shields.io/badge/License-MIT-green.svg"
            alt="License: MIT">
    </a>
</div>

## See it in action

<!-- prettier-ignore -->
+{{- $showcaseSvgSource := `~/Welcome-To-Goplater
[fg=gray]├──[/] [b,fg=green]✓[/] Build.md → Build.md
[fg=gray]├──[/] [b,fg=green]✓[/] Create.md → Create.md
[fg=gray]├──[/] [b,fg=green]✓[/] Goplater.md → Goplater.md
[fg=gray]└──[/] [b,fg=red]✗[/] Test.md (~/Welcome-To-Goplater/Test.md:1)
    [fg=gray]1[/] | [fg=cyan]+{{ if $user }}[/]
        [fg=red]^^^^^^^^^^^^^^^[/]
        [fg=red]undefined variable "$user"[/]
    [fg=gray]2[/] |     [fg=cyan]Hello, +{{ $user.name }}[/]`
-}}

+{{- call "images.generateTerminal" "~/images/terminal.svg" $showcaseSvgSource (dict "padding" (list 24 200 24 24)) }}

<p align="center">
    <img width="768" height="384" alt="example terminal output of Goplater" src="./images/terminal.svg">
</p>

+{{ call "composer.section" "see-it-in-action" }}

## Contents

<!-- prettier-ignore -->
- [Why Goplater?](#why-goplater)
- [Getting Started](#getting-started)
- [Usage](#usage)
- [Standard Library](#standard-library)
+{{ $cmdContents }}
- [Contributing](#contributing)
- [Support](#support)
- [License](#license)
- [Legal](#legal)

Need help? Come join our [Matrix Server](https://matrix.to/#/#codeshelldev.oss.goplater:matrix.org)!

## Why Goplater?

- **Familiar.** It is Go's [`text/template`](https://pkg.go.dev/text/template) syntax. If you know it, you already know Goplater.
- **Easy debugging.** See what's wrong and where, with clear errors and [helpful context](#reading-errors).
- **Batteries included.** Read and write files, fetch URLs, work with JSON, YAML, HTML and Markdown, run regex and string operations. See the [Standard Library](#standard-library).
- **Write your own functions, inside the template.** Define them with `define`, call them with `call`. Arguments and return values included.
- **Share and import functions.** Put your functions in a file, import them from disk or from a URL and reuse them everywhere.
- **Not just a CLI.** The engine behind it, +{{ $gplt }}, is a separate library you can embed in your own Go program.
- **Modular.** The library is split into independent plugins. Load only what you need. Or let the CLI load them all.
- **Automated.** Use the [GitHub Action and Bot](https://github.com/CodeShellDev/goplater-action) to render templates and automate pull requests. See [Automation](#automate-with-github-actions).

## Getting Started

Install with Go:

```bash
go install github.com/codeshelldev/goplater@latest
```

Or download the latest binary from the [Releases page](https://github.com/CodeShellDev/goplater/releases), make it executable with `chmod +x goplater` and run it.

Template your first file:

```bash
goplater template examples/app-readme/template.md -o README.md
```

This creates `README.md` in your current working directory.

## Usage

### Templating files

+{{ GOPLATER_IGNORE }}

Goplater uses Go's [built-in templating library](https://pkg.go.dev/text/template), with actions written as `+{{ ... }}`. Files that already contain plain `{{ }}` (Helm charts, GitHub Actions, Mustache) pass through untouched.

<!-- prettier-ignore -->
```handlebars
File Content: +{{ read "./myfile.txt" }}
```

+{{ GOPLATER_ENDIGNORE }}

### Whole folders

Point Goplater at a directory and it mirrors the structure into the output:

```bash
goplater template ./examples -o ./out -r
```

### Flags

Control how Goplater processes your templates and where it writes the results.

| Flag                | What it does                                                                        |
| ------------------- | ----------------------------------------------------------------------------------- |
| `-o`                | Set the output file or directory                                                    |
| `-s`                | Set the source directory for `~/` paths                                             |
| `-r`                | Process directories recursively                                                     |
| `--flatten`         | Write all files into a single directory, without preserving the directory structure |
| `--root`            | Set the root directory used to determine relative output paths                      |
| `--allowed-inputs`  | Restrict which directories templates can read from                                  |
| `--allowed-outputs` | Restrict which directories templates can write to                                   |
| `--dry-run`         | Preview the changes without writing any files                                       |
| `--ignore-errors`   | Report errors and continue processing the remaining files                           |

#### Advanced

Fine-tune which files Goplater processes and how it handles them.

| Flag                     | What it does                                                                           |
| ------------------------ | -------------------------------------------------------------------------------------- |
| `--match`                | Only process files whose relative path match a regex                                   |
| `--exclude`              | Skip files and directories whose relative paths match a regex                          |
| `--hidden`               | Include hidden files and directories (those starting with `.`)                         |
| `--binary`               | Include binary files in the template process                                           |
| `--trim-max-blank-lines` | Remove excess blank lines left behind by actions that produce no output (experimental) |

> [!IMPORTANT]
> `--match` and `--exclude` can only accept one regex per flag.
> To specify multiple patterns, repeat the flag instead (e.g. `--match=a --match=b`).

### Your own functions

+{{ call "composer.section" "your-own-functions" }}

### Share functions

+{{ call "composer.section" "share-functions" }}

### Reading errors

When a template fails, Goplater shows what went wrong and where.

<!-- prettier-ignore -->
+{{- $errorSvgSource := `[fg=gray]└──[/] [b,fg=red]✗[/] Test.md (~/Welcome-To-Goplater/Test.md:1)
    [fg=gray]1[/] | [fg=cyan]+{{ if $user }}[/]
        [fg=red]^^^^^^^^^^^^^^^[/]
        [fg=red]undefined variable "$user"[/]
    [fg=gray]2[/] |     [fg=cyan]Hello, +{{ $user.name }}[/]`
-}}

+{{- call "images.generateTerminal" "~/examples/images/error.svg" $errorSvgSource (dict "padding" (list 24 200 24 24)) }}

<p align="center">
    <img width="768" height="384" alt="example terminal output of an error" src="./examples/images/error.svg">
</p>

Every error comes with:

| Part     | What it shows                                             |
| -------- | --------------------------------------------------------- |
| Location | File, line and column where it happened                   |
| Context  | The failing line and the lines around it                  |
| Pointer  | `^` under the exact expression that failed                |
| Message  | What went wrong, like an undefined variable or a bad type |

Errors in imported files or `call`ed functions point to the file that holds the failing code.

Goplater stops at the first error. Use `--ignore-errors` to report it and keep going with the remaining files.

### Use the engine instead

+{{ $gplt }}, Goplater's underlying templating engine, is not tied to the CLI.
Load the plugins you want and embed templating in your own Go application.
Browse the packages on [pkg.go.dev](https://pkg.go.dev/github.com/CodeShellDev/goplater/pkg/gplt).

## Automate with GitHub Actions

Use Goplater in your CI/CD workflows to generate files automatically.

- **[Goplater GitHub Action](https://github.com/CodeShellDev/goplater-action)**: render templates directly in your GitHub Actions workflows.
- **[Goplater Bot](https://github.com/CodeShellDev/goplater-action/blob/main/.github/workflows/goplater-bot.yml)**: automate file generation in a repository and have the results submitted as a pull request or pushed as a commit.

We use [Goplater Bot](https://github.com/CodeShellDev/goplater-action/blob/main/.github/workflows/goplater-bot.yml) as well, check him out [PR #20](https://github.com/CodeShellDev/goplater/pull/20)!

## Standard Library

The +{{ $gplt }} engine includes a large and growing selection of built-in functions for use in your templates.
Every plugin is independent, load all of them or only the ones you need.

Goplater ships with all implemented plugins in addition to `fs`-specific and cli dependent functions.

| Plugin                                                                           | Use it for                                         |
| -------------------------------------------------------------------------------- | -------------------------------------------------- |
| +{{ $gplugin }} [`fs`](#fs)                                                      | Reading, writing and walking files and directories |
| +{{ $gplugin }} [`outputto`](#outputto)                                          | Choosing the output path from inside a template    |
| [`strings`](#strings), [`regex`](#regex)                                         | Trimming, splitting, replacing, matching           |
| [`json`](#json), [`yaml`](#yaml)                                                 | Decoding and encoding structured data              |
| [`html`](#html), [`markdown`](#markdown)                                         | Querying and editing documents                     |
| [`http`](#http)                                                                  | Fetching remote resources                          |
| [`math`](#math)                                                                  | Operators and number helpers                       |
| [`container`](#container)                                                        | Maps and slices                                    |
| [`encoding`](#encoding), [`conversion`](#conversion)                             | Encoding and type conversion                       |
| [`import`](#import), [`call`](#call), [`globals`](#globals), [`return`](#return) | Sharing functions and passing values around        |
| [`debug`](#debug)                                                                | Printing while you develop                         |

Need something that is not there? Add your own with a custom plugin or your own Goplater function file and share it.

+{{ $cmds }}

## Contributing

Found a bug or just want to change or add something?
Feel free to open up an issue or a PR!

## Support

Like this Project? Or just want to help?
Why not ⭐️ this Repo? :)

## License

This Project is licensed under the [MIT License](./LICENSE).

## Legal

Logo designed by [@CodeShellDev](https://github.com/CodeShellDev). All rights reserved for original design contributions.

Go gopher mascot originally created by [Renée French](https://instagram.com/reneefrench/),
used and adapted under the [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) license.
