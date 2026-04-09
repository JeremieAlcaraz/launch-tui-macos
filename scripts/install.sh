#!/usr/bin/env bash
set -euo pipefail

if ! command -v gum >/dev/null 2>&1; then
  echo "gum is required. Install from https://github.com/charmbracelet/gum" >&2
  exit 1
fi

binary_name=$(gum input --prompt "Binary name: " --placeholder "launch-tui-macos")
if [[ -z "${binary_name}" ]]; then
  echo "Binary name is required." >&2
  exit 1
fi

install_dir="$HOME/.local/bin"
state_dir="$HOME/.local/share/launch-tui-macos"
state_file="$state_dir/install-name"
mkdir -p "$install_dir" "$state_dir"

if [[ -f "$state_file" ]]; then
  previous_name="$(cat "$state_file")"
  if [[ -n "$previous_name" && "$previous_name" != "$binary_name" ]]; then
    if gum confirm "Previous install name was '$previous_name'. Remove old binary from $install_dir?"; then
      rm -f "$install_dir/$previous_name"
      echo "Removed $install_dir/$previous_name"
    else
      echo "Keeping old binary at $install_dir/$previous_name"
    fi
  fi
fi

tmp_bin="$(mktemp -t "${binary_name}.XXXXXX")"
trap 'rm -f "$tmp_bin"' EXIT

go build -o "$tmp_bin" ./cmd/launch-tui-macos

mv -f "$tmp_bin" "$install_dir/$binary_name"
chmod +x "$install_dir/$binary_name"

echo "$binary_name" > "$state_file"

echo "Installed to $install_dir/$binary_name"
