# TyphonGo Roadmap & TODOs

## Completed

- [x] ~~Improve project structure (flattened `typhon/` and `battlesnake/` into a single root Go module)~~
- [x] ~~Save game `moveRequest` JSONs into `requests/` and build a local scenario simulator & test runner (`go run . simulate` / `go run . test`)~~
- [x] ~~Short-circuit Minimax on fatal states and add alpha-beta pruning + iterative deepening (`alphabeta.go`, `iterative.go`)~~
- [x] ~~Automate heuristic weight tuning via genetic algorithms and head-to-head tournaments (`genetic.go`, `epochs.go`, `play.go`)~~

## General & Performance

- [ ] **[MILD]** Profile and optimize runtime hotspots across search and evaluation.
- [ ] **[HARD]** Speed up `CreateNextBoardState` for multi-snake boards:
  - [ ] **[MILD]** Reuse a collision matrix for move combinations.
  - [ ] **[EASY]** Strip dead snakes when copying board state to reduce memory overhead.
- [ ] **[MOON]** Build a fast fallback algorithm (A* + flood-fill) for tight latency budgets.

## Flood-Fill & Search

- [ ] **[MILD]** Count escape squares during flood-fill.
- [ ] **[MILD]** Add a transposition table / state cache across consecutive `/move` turns.
- [ ] **[HARD]** Use full flood-fill only on shallow plies and a cheaper heuristic on deeper plies.
- [ ] **[HARD]** Parallelize top-level candidate move evaluation across goroutines.

## Machine Learning / RL

- [ ] **[MOON]** Train a fast neural / Deep Q-Learning evaluation model (via `battlesnake-gym` or self-play) to score positions or break ties in Minimax.
