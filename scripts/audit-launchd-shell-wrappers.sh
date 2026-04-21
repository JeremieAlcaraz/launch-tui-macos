#!/usr/bin/env bash
set -euo pipefail

LAUNCH_AGENTS_DIR="${HOME}/Library/LaunchAgents"

if [[ ! -d "$LAUNCH_AGENTS_DIR" ]]; then
  echo "No LaunchAgents directory: $LAUNCH_AGENTS_DIR"
  exit 0
fi

echo "Scanning $LAUNCH_AGENTS_DIR for shell-wrapper launchd jobs..."
echo

found=0
for plist in "$LAUNCH_AGENTS_DIR"/*.plist; do
  [[ -f "$plist" ]] || continue

  first_arg=$(/usr/libexec/PlistBuddy -c "Print :ProgramArguments:0" "$plist" 2>/dev/null || true)
  label=$(/usr/libexec/PlistBuddy -c "Print :Label" "$plist" 2>/dev/null || basename "$plist")

  case "$first_arg" in
    /bin/bash|/bin/sh|/bin/zsh|bash|sh|zsh)
      found=1
      echo "⚠️  $label"
      echo "   plist: $plist"
      echo "   ProgramArguments[0]: $first_arg"
      echo "   recommendation: call target script/binary directly (no shell wrapper)"
      echo
      ;;
  esac
done

if [[ "$found" -eq 0 ]]; then
  echo "✅ No shell-wrapper launchd jobs found in $LAUNCH_AGENTS_DIR"
fi
