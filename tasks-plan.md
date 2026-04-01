# Tasks Plan — launch-tui-macos V1

## Objectif
Livrer une V1 utilisable d’une TUI Go (Bubble Tea + Lipgloss) pour gérer les LaunchAgents/LaunchDaemons macOS avec navigation rapide, actions launchctl, favoris persistés et diagnostic plist/logs.

## Phases
- Phase 0 — Foundation
- Phase 1 — Launchd backend
- Phase 2 — TUI shell
- Phase 3 — Actions + permissions
- Phase 4 — Search, filters, favorites
- Phase 5 — Diagnostics, docs, polish

## Détail des tâches

- [x] T01 Scaffold du repository Go + app Bubble Tea minimale
  Depends on: -
  Changes: go.mod, go.sum, .gitignore, cmd/launch-tui-macos/main.go, internal/*, README.md
  Benefits: base compilable, architecture claire, onboarding rapide
  Tests: go mod tidy && go build ./...
  Commit: chore: scaffold Go TUI project structure

- [x] T02 Définir les modèles domaine launchd et les statuts normalisés
  Depends on: T01
  Changes: internal/launchd/service.go, internal/launchd/status.go
  Benefits: contrat unique backend/UI pour éviter les ambiguïtés de statut
  Tests: go test ./... (unit tests sur mapping de statut)
  Commit: feat(launchd): define domain models and normalized statuses

- [x] T03 Implémenter la découverte plist (3 répertoires système)
  Depends on: T02
  Changes: internal/launchd/discovery.go, internal/launchd/discovery_test.go
  Benefits: inventaire complet agents+daemons, fondation des vues tabs
  Tests: go test ./internal/launchd -run Discovery
  Commit: feat(launchd): discover services from standard macOS paths

- [x] T04 Implémenter l’adapter launchctl pour état runtime (list/print)
  Depends on: T02
  Changes: internal/launchd/launchctl.go, internal/launchd/launchctl_test.go
  Benefits: statut réel (running/loaded/unloaded), pid et erreurs exploitables
  Tests: go test ./internal/launchd -run Launchctl
  Commit: feat(launchd): add launchctl adapter for runtime status

- [x] T05 Assembler le service catalogue + refresh pour la UI
  Depends on: T03, T04
  Changes: internal/launchd/catalog.go, internal/launchd/catalog_test.go
  Benefits: point d’entrée unique ListServices/Refresh pour toute l’app
  Tests: go test ./internal/launchd -run Catalog
  Commit: feat(launchd): add service catalog and refresh pipeline

- [x] T06 Construire le shell UI (tabs + split panes + resize)
  Depends on: T01, T05
  Changes: internal/ui/model.go, internal/ui/layout.go, internal/ui/tabs.go
  Benefits: navigation concrète Agents/Daemons/Détails dès les premiers tests utilisateur
  Tests: go test ./... && go run ./cmd/launch-tui-macos
  Commit: feat(ui): implement tabs and split-pane shell layout

- [x] T07 Intégrer thème Catppuccin Frappé + légende statuts emoji
  Depends on: T06
  Changes: internal/theme/catppuccin.go, internal/ui/styles.go, internal/ui/help.go
  Benefits: lisibilité immédiate et UX cohérente avec préférence visuelle
  Tests: go test ./... && manuel: vérifier couleurs/légende dans TUI
  Commit: feat(ui): apply catppuccin frappe theme and status legend

- [x] T08 Implémenter actions launchctl (load/unload/enable/disable/restart)
  Depends on: T05, T06
  Changes: internal/launchd/actions.go, internal/ui/actions.go
  Benefits: valeur opérationnelle directe (gestion de services sans terminal brut)
  Tests: go test ./internal/launchd -run Actions && smoke manuel sur un agent de test
  Commit: feat(launchd): add service lifecycle actions and ui bindings

- [ ] T09 Ajouter gestion des privilèges root/non-root + sudo keepalive
  Depends on: T08
  Changes: internal/app/privileges.go, internal/ui/statusbar.go, internal/launchd/actions.go
  Benefits: moins de prompts auth, feedback clair sur actions autorisées
  Tests: go test ./... && manuel: session non-root puis root
  Commit: feat(app): add privilege-aware mode and sudo keepalive strategy

- [x] T10 Ajouter fuzzy search + filtres nom/statut
  Depends on: T06, T05
  Changes: internal/search/search.go, internal/ui/filter.go, internal/ui/model.go
  Benefits: accès rapide sur grand volume de services
  Tests: go test ./internal/search && go test ./...
  Commit: feat(ui): add fuzzy search and status/name filters

- [ ] T11 Implémenter favoris persistés et pinning en tête de liste
  Depends on: T10
  Changes: internal/favorites/store.go, internal/favorites/json_store.go, internal/ui/model.go
  Benefits: workflow quotidien accéléré sur services critiques
  Tests: go test ./internal/favorites && manuel: restart app et vérifier persistance
  Commit: feat(favorites): persist favorites and pin them in list ordering

- [x] T12 Ajouter vue plist/logs, aide clavier, docs de release V1
  Depends on: T07, T08, T11
  Changes: internal/ui/details.go, internal/ui/help.go, README.md
  Benefits: diagnostic autonome complet + onboarding sans friction
  Tests: go test ./... && manuel: ouvrir plist, ouvrir $EDITOR, consulter logs
  Commit: docs(ui): add help screen and finalize v1 usage documentation

- [ ] T13 Stabiliser UX actions & sécurité (delete, editor, errors, performance)
  Depends on: T08
  Changes: internal/ui/*, internal/launchd/*
  Benefits: UX fiable et lisible, sécurité d'actions destructrices
  Tests: go test ./... && manuel: actions sur smoke agent
  Commit: chore(ui): stabilize action UX and safety guards

- [ ] T14 Affiner statuts (loaded/stopped/last run) + source hint
  Depends on: T10
  Changes: internal/launchd/*, internal/ui/*
  Benefits: meilleur diagnostic des services intermittents
  Tests: go test ./... && manuel: service à intervalle
  Commit: feat(ui): improve runtime status and diagnostics
