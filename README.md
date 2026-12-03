# Walker

[![Build and Test](https://github.com/vstelmakh/walker/actions/workflows/build-and-test.yml/badge.svg)](https://github.com/vstelmakh/walker/actions/workflows/build-and-test.yml)

**Walker** is a terminal directory navigator. Browse your directories, search as you type and jump to the one you need.
It is a fast and simple replacement for `cd` and `ls`, shipped as a single small binary.

<img alt="Walker interface example" src="resources/example.png" width="638">

## Why Walker

- **See where you go.** Walker shows the directories as you move, so you don't need to remember paths.
- **Get there in a few keys.** Fuzzy search on each level takes you deep into a tree fast.
- **Jump to any project.** A [jump list](#jump-list) keeps your projects one command away. New projects show up
  automatically.
- **Nothing to maintain.** One small binary with no dependencies. No background process and no cache.

## Installation

Install the latest release with the installation script. It picks the binary for your OS and architecture, verifies the
checksum and puts the binary in `/usr/local/bin`:
```bash
curl -fsSL https://raw.githubusercontent.com/vstelmakh/walker/main/install.sh | bash
```

Then add the shell function from [Setup](#setup). Without it, walker only prints the path and can't change directory.

> [!TIP]
> To update, run the same command again.

<details>
<summary>Specific Version or Directory</summary>

To install a specific version or to another directory:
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
2. Optional: verify the download. Put [SHA256SUMS](https://github.com/vstelmakh/walker/releases/latest/download/SHA256SUMS)
   from the same release next to the binary and run:
   ```bash
   shasum -a 256 --check --ignore-missing SHA256SUMS
   ```
   It prints `OK` after the file name if the binary is intact.
3. Rename the binary to `walker`, make it executable and move it to a directory in your `PATH`:
   ```bash
   chmod +x walker
   sudo mv walker /usr/local/bin/walker
   ```

> **Note:** macOS can block an unsigned binary downloaded in a browser. To allow it, remove the quarantine flag:
> `xattr -d com.apple.quarantine /usr/local/bin/walker`.

</details>

<details>
<summary>Build from Source</summary>

Build and install with [Go](https://go.dev/):
```bash
go install github.com/vstelmakh/walker@latest
```

</details>

## Setup

A program can't change the directory of your shell. Walker prints the path, and a small shell function does the `cd`.

Add the function to your shell config.

> [!TIP]
> The examples name the function `lk`. You can use any name. It is the command that starts walker.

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

A jump list lets you search a set of directories, such as all your projects, and jump to one. Walker builds it from
glob patterns, so new projects show up without a change to the function. See [Jump List](#jump-list) for usage.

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
- `~/projects/*` adds each directory in `~/projects`, like `~/projects/walker`.
- `~/clients/*/*` adds directories two levels down, like `~/clients/acme/api`. It does not add `~/clients/acme`.
  To add both levels, use both patterns: `--glob '~/clients/*' --glob '~/clients/*/*'`.

<details>
<summary>Pattern Rules</summary>

- Quote each pattern so the shell does not expand it. Walker expands `~` itself.
- Patterns use the [Go glob syntax](https://pkg.go.dev/path/filepath#Match): `*`, `?` and `[...]`. Recursive `**` is
  not supported.
- A relative pattern starts in the current directory.
- A pattern without wildcards adds one directory, for example `~/notes`.
- Only directories and symbolic links to directories are listed.
- Hidden directories are listed with `--show-hidden`, or when the pattern names them, for example `~/.config/*`.
- `--glob` can't be used with a directory argument.

</details>

### Reload the Shell

Restart or reload the shell to make the function available.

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

Run `lk` to start in the current directory. Pass a directory to start there:
```bash
lk
lk ~/projects
```

<img alt="Walker navigating example" src="resources/example.gif" width="638">

The first row is the current directory. Below it are its subdirectories. To change directory:
1. Move to a subdirectory and press `Enter` to open it.
2. Repeat until you are in the directory you want.
3. Move to the first row and press `Enter`. Your shell changes to that directory.

Type at any time to filter the list. The search is fuzzy, so `dwn` finds `Downloads`. A lowercase query ignores case.
A query with an uppercase letter is case-sensitive. The best match is selected first.

### Key Bindings

| Key         | Action                                                                                    |
|-------------|-------------------------------------------------------------------------------------------|
| `Up` `Down` | Move the selection.                                                                       |
| `Right`     | Open the selected directory.                                                              |
| `Left`      | Go to the parent directory.                                                               |
| `Enter`     | Open the selected directory. On the first row, choose the current directory and exit.     |
| `Backspace` | Delete the last search character. With an empty search, go to the first row, then up.     |
| `Esc`       | Clear the search, then go to the first row, then exit without changing directory.         |
| `Ctrl+H`    | Show or hide hidden directories (starting with `.`).                                      |
| `Ctrl+C`    | Exit without changing directory.                                                          |
| Any text    | Search. Pasted text works too.                                                            |

### Jump List

First add the `lkj` function. See [Jump List (Optional)](#jump-list-optional).

Run `lkj` to open the jump list. It shows the full path of each directory. The search matches only the last part of
each path, so `log` finds `~/projects/logger`. To match the full path, add a `/` to the search, for example `acme/api`.

Press `Enter` or `Right` to open a directory. From there, walker works as usual. Press `Left` in the opened directory to
return to the jump list. In the jump list, `Esc` clears the search, then exits.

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

| Option             | Description                                                             |
|--------------------|-------------------------------------------------------------------------|
| `--show-hidden`    | Show hidden directories (starting with `.`).                            |
| `--glob <pattern>` | Start in a [jump list](#jump-list) of matching directories. Repeatable. |

> [!TIP]
> Run `walker --help` to see all options.

## Uninstall

1. Remove the binary. The installation script puts it in `/usr/local/bin` by default:
   ```bash
   sudo rm /usr/local/bin/walker
   ```
   If you installed it elsewhere, `which walker` shows where it is.
2. Remove the `lk` function from your shell config, and `lkj` if you added it. Then restart the shell.

## Contributing

Found a problem or have an idea? Open an [issue](https://github.com/vstelmakh/walker/issues/new) or a pull request.
See [CONTRIBUTING](./CONTRIBUTING.md) for details.

## Credits

[Volodymyr Stelmakh](https://github.com/vstelmakh)  
Licensed under the MIT License. See [LICENSE](./LICENSE) for more information.

Walker is inspired by [antonmedv/walk](https://github.com/antonmedv/walk).
