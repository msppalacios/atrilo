#!/usr/bin/env bash
# Fetches Sparkle, which updates the app, at a pinned version.
# Usage: mac/sparkle.sh <out-dir>
set -euo pipefail
version=2.11.1
sum=d1ab0b72bb04127d1bc3c530a65521a69399149c772d18937e4b5a18a73ade98
out=$(mkdir -p "$1" && cd "$1" && pwd)
[[ -f $out/sparkle.tar.xz ]] || curl -fsSL "https://github.com/sparkle-project/Sparkle/releases/download/$version/Sparkle-$version.tar.xz" -o "$out/sparkle.tar.xz"
echo "$sum  $out/sparkle.tar.xz" | shasum -a 256 -c - >/dev/null
rm -rf "$out/sparkle" && mkdir "$out/sparkle"
tar -xJf "$out/sparkle.tar.xz" -C "$out/sparkle"
