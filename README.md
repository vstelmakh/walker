# Walker

[![Build and Test](https://github.com/vstelmakh/walker/actions/workflows/build-and-test.yml/badge.svg)](https://github.com/vstelmakh/walker/actions/workflows/build-and-test.yml)

**Walker** – a terminal directory navigator. Browse your folders, search them as you type and jump to the one you
need. A fast and easy-to-use `cd` and `ls` replacement, shipped as a single small binary.

<img alt="Walker interface example" src="resources/example.png" width="638">

## Installation

Install the latest release with the installation script. It picks the binary for your OS and architecture, verifies its
checksum and puts it in `/usr/local/bin`:
```bash
curl -fsSL https://raw.githubusercontent.com/vstelmakh/walker/main/install.sh | bash
```

Then add the shell function from [Setup](#setup). Without it, walker only prints the path and can't change directory.

> [!TIP]
> To update, run the installation command again. It replaces the installed binary.

<details>
<summary>Specific Version or Directory</summary>

To install a specific version or to use another directory:
```bash
curl -fsSL https://raw.githubusercontent.com/vstelmakh/walker/main/install.sh | INSTALL_DIR=~/.local/bin bash -s -- 1.2.3
```

</details>

<details>
<summary>Manual Installation</summary>

1. Download the binary for your system from the latest release:
   - [macOS Apple Silicon](https://github.com/vstelmakh/walker/releases/latest/download/walker-macos-arm64)
   - [macOS Intel](https://github.com/vstelmakh/walker/releases/latest/download/walker-macos-amd64)
   - [Linux x86-64](https://github.com/vstelmakh/walker/releases/latest/download/walker-linux-amd64)
   - [Linux ARM64](https://github.com/vstelmakh/walker/releases/latest/download/walker-linux-arm64)
2. Optionally, verify the download. Get [SHA256SUMS](https://github.com/vstelmakh/walker/releases/latest/download/SHA256SUMS)
   from the same release, put it next to the binary and run:
   ```bash
   shasum -a 256 --check --ignore-missing SHA256SUMS
   ```
   It prints `OK` after the file name when the binary is intact.
3. Rename the binary to `walker`, make it executable and move it to a directory in your `PATH`:
   ```bash
   chmod +x walker
   sudo mv walker /usr/local/bin/walker
   ```

> **Note:** macOS may block a binary downloaded in a browser because it is not signed. Remove the quarantine flag to
> allow it: `xattr -d com.apple.quarantine /usr/local/bin/walker`.

</details>

<details>
<summary>Build from Source</summary>

Build and install it with [Go](https://go.dev/):
```bash
go install github.com/vstelmakh/walker@latest
```

</details>

## Setup

A program can't change the directory of your shell. Walker prints the path, and a small shell function does the `cd`.

Add the function to your shell config.

> [!TIP]
> The examples name the function `lk`, but you can use any name you like. It is the command you type to start walker.

### Bash and Zsh

Add to `~/.bashrc` or `~/.zshrc`:
```bash
function lk {
  local dir
  dir="$(walker "$@")" && cd "$dir"
}
```

### Fish

Add to `~/.config/fish/config.fish`:
```fish
function lk
  set -l dir (walker $argv); and cd $dir
end
```

### Jump List (optional)

A jump list lets you search across a set of directories, for example all your projects, and jump to one of them.
Walker builds it from glob patterns, so a new project shows up without a change to the function. See
[Jump List](#jump-list) for how to use it.

Add a second function with your patterns. The examples name it `lkj`, for "walk jump".

Bash and Zsh:
```bash
function lkj {
  local dir
  local args=(
    --glob '~/projects/*'
    --glob '~/clients/*/*'
  )
  dir="$(walker "${args[@]}" "$@")" && cd "$dir"
}
```

Fish:
```fish
function lkj
  set -l args \
    --glob '~/projects/*' \
    --glob '~/clients/*/*'
  set -l dir (walker $args $argv); and cd $dir
end
```

Each pattern adds the directories it matches:
- `~/projects/*` adds each directory directly in `~/projects`, like `~/projects/walker`.
- `~/clients/*/*` adds the directories two levels down, like `~/clients/acme/api`, but not `~/clients/acme` itself.
  To list both levels, add both patterns: `--glob '~/clients/*' --glob '~/clients/*/*'`.

<details>
<summary>Pattern Rules</summary>

- Quote each pattern, so the shell does not expand it. Walker expands `~` to the home directory itself.
- A pattern uses the [Go glob syntax](https://pkg.go.dev/path/filepath#Match): `*`, `?` and `[...]`. A relative
  pattern starts in the current directory. `**` is not supported, because a recursive search can take very long.
- A pattern without wildcards adds one directory, for example `~/notes`.
- Only directories are listed, together with symbolic links to directories. Hidden directories are listed with
  `--show-hidden`, or when the pattern names them, for example `~/.config/*`.
- `--glob` can't be used together with a directory argument.

</details>

### Reload the Shell

Restart the shell, or reload it as shown below, for the function to become available.

<details>
<summary>Reload without Restarting</summary>

Bash:
```bash
source ~/.bashrc
```

Zsh:
```bash
source ~/.zshrc
```

Fish:
```fish
source ~/.config/fish/config.fish
```

</details>

## Usage

Run `lk` to start in the current directory or pass a directory to start there:
```bash
lk
lk ~/projects
```

<img alt="Walker navigating example" src="resources/example.gif" width="638">

The first row is the current directory. Below it are its subdirectories. To change directory:
1. Move to a subdirectory and press `Enter` to open it.
2. Repeat until you are in the directory you want.
3. Move to the first row and press `Enter`. Your shell changes to that directory.

Start typing at any time to filter the list. The search is fuzzy and looks at the names in the current directory, so
`dwn` finds `Downloads`. A lowercase query ignores case, a query with an uppercase letter matches the case exactly. The
best match is selected first.

### Key Bindings

| Key         | Action                                                                                           |
|-------------|--------------------------------------------------------------------------------------------------|
| `Up` `Down` | Move the selection.                                                                              |
| `Right`     | Open the directory under the selection.                                                          |
| `Left`      | Go to the parent directory.                                                                      |
| `Enter`     | Open the directory under the selection. On the first row, select the current directory and exit. |
| `Backspace` | Delete the last search character. With an empty search, go to the first row, then back.          |
| `Esc`       | Clear the search, then move to the first row, then exit without changing directory.              |
| `Ctrl+H`    | Show or hide hidden directories (the ones starting with `.`).                                    |
| `Ctrl+C`    | Exit without changing directory.                                                                 |
| Any text    | Search. Pasted text is added to the search too.                                                  |

### Jump List

To use the jump list, add the `lkj` function first, see [Jump List (Optional)](#jump-list-optional).

Run `lkj` to start in the jump list. It shows the full paths of the matching directories. The search looks only at the
last directory in each path, so `log` finds `~/projects/logger`. Add a `/` to the search to look at the full path, for
example `acme/api`.

Press `Enter` or `Right` to open a directory. From there, walker works as usual. Go back with `Left` from the opened
directory to return to the jump list. In the jump list, `Esc` clears the search and then exits.

## Configuration

Configure walker with command line options. To apply an option every time, add it to the shell function from
[Setup](#setup).

Bash and Zsh:
```bash
function lk {
  local dir
  dir="$(walker --show-hidden "$@")" && cd "$dir"
}
```

Fish:
```fish
function lk
  set -l dir (walker --show-hidden $argv); and cd $dir
end
```

### Options

| Option             | Description                                                                                 |
|--------------------|---------------------------------------------------------------------------------------------|
| `--show-hidden`    | Show hidden directories (the ones starting with `.`).                                       |
| `--glob <pattern>` | Start in the [jump list](#jump-list) of the directories that match the pattern. Repeatable. |

> [!TIP]
> Run `walker --help` to see all available configuration options.

## Uninstall

1. Remove the binary. The installation script puts it in `/usr/local/bin` by default:
   ```bash
   sudo rm /usr/local/bin/walker
   ```
   If you installed it elsewhere, `which walker` shows where it is.
2. Delete the `lk` function from your shell config, and the `lkj` function if you added it. These are the lines you
   added in [Setup](#setup). Then restart the shell.

## Contributing

Found a problem or have an idea? Open an [issue](https://github.com/vstelmakh/walker/issues/new) or a pull request.
See [CONTRIBUTING](./CONTRIBUTING.md) for details.

## Credits

[Volodymyr Stelmakh](https://github.com/vstelmakh)  
Licensed under the MIT License. See [LICENSE](./LICENSE) for more information.

Walker is inspired by [antonmedv/walk](https://github.com/antonmedv/walk).
