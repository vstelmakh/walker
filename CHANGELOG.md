# Changelog
All notable changes to this project are documented in this file.  
Releases following [Semantic Versioning](https://semver.org/spec/v2.0.0.html) specification.  

## 1.2.0
- Added `--glob` option to search and jump across the directories that match glob patterns, see [Jump List](./README.md#jump-list)
  - The search looks at the last directory of each path, add a `/` to search the full path

## 1.1.1
- Added footer indicator that shows if hidden directories are displayed

## 1.1.0
- Added `--show-hidden` option to show hidden directories
- Added `Ctrl+H` key binding to show or hide hidden directories

## 1.0.1
- Added missing `--help` (`-h`) and `--version` (`-v`) options
- The installation script gives a reason when asks for the `sudo` password

## 1.0.0
Initial release.

- Browse directories in the terminal and jump to one with a shell function, for example `lk`
- Filter the list by typing, with a fuzzy search
- Move with the arrow keys, select with `Enter`, cancel with `Esc` or `Ctrl+C`
- Shell setup for Bash, Zsh and Fish
- Binaries for macOS and Linux plus an installation script
