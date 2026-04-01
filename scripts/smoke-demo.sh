#!/usr/bin/env bash
set -u

levels=(INFO WARN ERROR DEBUG)
messages=(
  "launch agent heartbeat"
  "refresh cycle complete"
  "dependency check"
  "scheduled task tick"
  "plist reload simulation"
  "network probe skipped"
)

while true; do
  lvl="${levels[RANDOM % ${#levels[@]}]}"
  msg="${messages[RANDOM % ${#messages[@]}]}"
  ts="$(date '+%Y-%m-%d %H:%M:%S')"
  line="${ts} [${lvl}] smoke-demo ${msg}"

  if [[ "$lvl" == "ERROR" ]]; then
    echo "$line" >&2
  else
    echo "$line"
  fi

  sleep 2
done
