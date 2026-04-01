set shell := ["bash", "-cu"]

default:
  @just --list

test:
  go test ./...

tui:
  go run ./cmd/launch-tui-macos

preview limit="30":
  go run ./cmd/preview --limit {{limit}}
