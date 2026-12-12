#!/usr/bin/env bash
# Installs the Atlas CLI through Homebrew when it is not already available.
set -euo pipefail

if command -v atlas >/dev/null 2>&1; then
    echo "Atlas is already installed."
    atlas version
    exit 0
fi

if ! command -v brew >/dev/null 2>&1; then
    echo "Homebrew is required. Install it from https://brew.sh, then rerun this script." >&2
    exit 1
fi

brew install ariga/tap/atlas
"$(brew --prefix)/bin/atlas" version
