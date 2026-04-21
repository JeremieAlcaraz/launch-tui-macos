set shell := ["bash", "-cu"]

default:
  @just --list

test:
  go test ./...

tui:
  go run ./cmd/launch-tui-macos

install:
  bash scripts/install.sh

preview limit="30":
  go run ./cmd/preview --limit {{limit}}

audit-shell:
  bash scripts/audit-launchd-shell-wrappers.sh

fix-shell label:
  bash scripts/fix-launchd-shell-wrapper.sh --label {{label}}

fix-shell-all:
  bash scripts/fix-launchd-shell-wrapper.sh --all
