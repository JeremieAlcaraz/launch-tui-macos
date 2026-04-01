# SPEC.md — launch-tui-macos

## 1) Vision du projet

Créer une **TUI en Go** (Bubble Tea + Lipgloss) pour gérer les services `launchd` sur macOS, orientée usage personnel.

Objectif: éviter de mémoriser les commandes `launchctl` et permettre une gestion rapide de tous les services via une interface terminal ergonomique.

---

## 2) Contexte & cible

- **Utilisateur cible**: usage perso uniquement
- **Plateforme**: macOS
- **Scope**: **tout le système**
  - `~/Library/LaunchAgents`
  - `/Library/LaunchAgents`
  - `/Library/LaunchDaemons`

---

## 3) Fonctionnalités MVP (V1)

### 3.1 Listing & navigation

- Lister les services LaunchAgents et LaunchDaemons
- Afficher le statut (running / stopped / loaded / unloaded)
- Vue principale légère (liste)
  - colonne **Nom**
  - colonne **Statut** (emoji + couleur)
  - indicateur **favori** (⭐)

### 3.2 Recherche & filtres

- Recherche fuzzy type **fzf** (par nom/label)
- Filtres:
  - par **nom**
  - par **statut**
- Tri avec les **favoris en haut**

### 3.3 Actions service

- Voir le contenu d’un plist
- Load / unload
- Enable / disable
- Restart
- Ouvrir le plist dans `$EDITOR`
- Voir les logs stdout/stderr associés

### 3.4 Favoris

- Marquer/démarquer un service en favori
- Persistance locale des favoris
- Favoris affichés en tête de liste

---

## 4) UI/UX

### 4.1 Layout

UI combinée:
- **Tabs** en haut: `Agents | Daemons | Détails`
- **Split pane**:
  - **Pane gauche**: liste (nom + statut + étoile favori)
  - **Pane droite**: détails complets du service sélectionné

### 4.2 Onglet par défaut

- Démarrage sur tab **Agents**

### 4.3 Theme

- Theme: **Catppuccin Frappé**
- Accent principal: **mauve**
- Légende de statuts visible (ex: 🟢 actif, 🟡 loaded idle, 🔴 erreur, ⚪ unloaded)

---

## 5) Détails affichés (pane droite)

Pour le service sélectionné:
- Label
- Chemin plist
- Type (Agent/Daemon)
- Statut détaillé
- PID (si running)
- Dernier code de sortie (si disponible)
- Extrait plist (ou vue complète)
- Chemins de logs stdout/stderr
- Dernière activité connue (si accessible)

---

## 6) Commandes / interactions clavier (proposition)

- `Tab` / `Shift+Tab`: changer d’onglet
- `j` / `k` ou `↑` / `↓`: naviguer la liste
- `/`: lancer la recherche fuzzy
- `f`: toggle favori
- `l`: load/unload
- `e`: enable/disable
- `r`: restart
- `v`: voir plist
- `o`: ouvrir plist dans `$EDITOR`
- `g`: ouvrir vue logs
- `?`: aide / légende
- `q`: quitter

---

## 7) Architecture technique

- Langage: Go
- UI: Bubble Tea
- Styling: Lipgloss
- Intégration système: `launchctl`, lecture plist, logs

### 7.1 Modules pressentis

- `internal/launchd`
  - découverte des services
  - mapping plist ↔ statut launchctl
  - actions (load/unload/enable/disable/restart)
- `internal/ui`
  - modèle Bubble Tea
  - composants tabs/list/détails/logs/help
- `internal/favorites`
  - persistance JSON locale
- `internal/search`
  - fuzzy search (algo interne ou lib)
- `internal/theme`
  - palette Catppuccin Frappé

---

## 8) Permissions & sudo (point important)

Certaines actions sur les Daemons nécessitent des privilèges root.

### Option retenue (proposée)

- Lancer l’app via `sudo` pour les sessions de gestion complètes.
- En complément, supporter un mode non-root:
  - lecture globale possible selon permissions
  - actions root désactivées/annotées

### Amélioration UX recommandée

- Commande helper au démarrage:
  - `sudo -v` pour pré-authentifier
  - keepalive périodique (`sudo -n true`) pendant la session
- Afficher clairement dans l’UI l’état de privilèges (`root: yes/no`)

> Cette stratégie évite une demande de mot de passe à chaque action sensible.

---

## 9) Non-objectifs (V1)

- Création assistée complète de nouveaux plist (template builder avancé)
- Monitoring temps réel poussé (tail live multi-services complexe)
- Support Linux/systemd

---

## 10) Critères d’acceptation V1

- L’app démarre et affiche les tabs Agents/Daemons
- La liste des services s’affiche avec statut + favoris
- Recherche fuzzy opérationnelle
- Filtres nom/statut opérationnels
- Actions load/unload, enable/disable, restart fonctionnent
- Détails plist consultables
- Ouverture dans `$EDITOR` fonctionnelle
- Logs stdout/stderr consultables
- Favoris persistés entre deux sessions
- Theme Catppuccin Frappé appliqué avec légende de statuts

---

## 11) Questions de validation finale

1. **Logs**: tu veux uniquement afficher les chemins stdout/stderr déclarés dans le plist, ou aussi tail le contenu des fichiers dans la TUI ?
2. **Favoris**: persistance dans `~/.config/launch-tui-macos/favorites.json`, ok pour toi ?
3. **Statuts emoji**: mapping final à valider (🟢/🟡/🔴/⚪).
4. **Sudo UX**: on fixe officiellement le workflow recommandé: lancer avec `sudo` + keepalive ?

---

## 12) Roadmap post-V1 (idées)

- Création/duplication de plist depuis templates
- Preview de diff avant édition
- Watch mode / rafraîchissement automatique
- Export diagnostic (json/txt)
- Raccourcis configurables
