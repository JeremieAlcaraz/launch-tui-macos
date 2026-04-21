#!/usr/bin/env bash
set -euo pipefail

LAUNCH_AGENTS_DIR="${HOME}/Library/LaunchAgents"
MODE="${1:-}"
TARGET_LABEL="${2:-}"

usage() {
  cat <<'EOF'
Usage:
  fix-launchd-shell-wrapper.sh --label <launchd.label>
  fix-launchd-shell-wrapper.sh --all

Behavior:
  - Detect shell-wrapper jobs (ProgramArguments[0] is /bin/bash|/bin/sh|/bin/zsh)
  - Remove only ProgramArguments[0] (keeps script path + args intact)
  - Backup plist to <plist>.bak.<timestamp>
  - Reload launchd job (unload/load)
EOF
}

require_tools() {
  command -v /usr/libexec/PlistBuddy >/dev/null 2>&1 || {
    echo "Missing /usr/libexec/PlistBuddy" >&2
    exit 1
  }
}

plist_for_label() {
  local label="$1"
  local direct="$LAUNCH_AGENTS_DIR/$label.plist"
  if [[ -f "$direct" ]]; then
    echo "$direct"
    return 0
  fi

  local p found=""
  for p in "$LAUNCH_AGENTS_DIR"/*.plist; do
    [[ -f "$p" ]] || continue
    local l
    l=$(/usr/libexec/PlistBuddy -c "Print :Label" "$p" 2>/dev/null || true)
    if [[ "$l" == "$label" ]]; then
      found="$p"
      break
    fi
  done

  [[ -n "$found" ]] || return 1
  echo "$found"
}

is_shell_wrapper() {
  local plist="$1"
  local first
  first=$(/usr/libexec/PlistBuddy -c "Print :ProgramArguments:0" "$plist" 2>/dev/null || true)
  case "$first" in
    /bin/bash|/bin/sh|/bin/zsh|bash|sh|zsh) return 0 ;;
    *) return 1 ;;
  esac
}

fix_one() {
  local plist="$1"
  local label first second backup ts
  label=$(/usr/libexec/PlistBuddy -c "Print :Label" "$plist" 2>/dev/null || basename "$plist")
  first=$(/usr/libexec/PlistBuddy -c "Print :ProgramArguments:0" "$plist" 2>/dev/null || true)
  second=$(/usr/libexec/PlistBuddy -c "Print :ProgramArguments:1" "$plist" 2>/dev/null || true)

  if ! is_shell_wrapper "$plist"; then
    echo "skip $label (not shell-wrapper)"
    return 0
  fi

  if [[ -z "$second" || ! -f "$second" ]]; then
    echo "skip $label (ProgramArguments[1] is not a file: $second)" >&2
    return 1
  fi

  if [[ ! -x "$second" ]]; then
    chmod +x "$second"
    echo "made executable: $second"
  fi

  ts="$(date +%Y%m%d-%H%M%S)"
  backup="$plist.bak.$ts"
  cp "$plist" "$backup"

  /usr/libexec/PlistBuddy -c "Delete :ProgramArguments:0" "$plist"

  launchctl unload "$plist" 2>/dev/null || true
  launchctl load "$plist"

  echo "fixed $label"
  echo "  plist: $plist"
  echo "  backup: $backup"
  echo "  before arg0: $first"
  echo "  now arg0: $(/usr/libexec/PlistBuddy -c 'Print :ProgramArguments:0' "$plist" 2>/dev/null || true)"
}

fix_all() {
  local plist
  for plist in "$LAUNCH_AGENTS_DIR"/*.plist; do
    [[ -f "$plist" ]] || continue
    if is_shell_wrapper "$plist"; then
      fix_one "$plist"
    fi
  done
}

main() {
  require_tools

  if [[ ! -d "$LAUNCH_AGENTS_DIR" ]]; then
    echo "No LaunchAgents directory: $LAUNCH_AGENTS_DIR"
    exit 0
  fi

  case "$MODE" in
    --all)
      fix_all
      ;;
    --label)
      [[ -n "$TARGET_LABEL" ]] || { usage; exit 1; }
      local plist
      plist="$(plist_for_label "$TARGET_LABEL")" || {
        echo "Label not found: $TARGET_LABEL" >&2
        exit 1
      }
      fix_one "$plist"
      ;;
    *)
      usage
      exit 1
      ;;
  esac
}

main "$@"
