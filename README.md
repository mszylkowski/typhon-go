# TyphonGo

<p align="center">
  <a href="https://go.dev/dl/"><img src="https://img.shields.io/badge/Go-1.16+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Install Go"></a>
  <img src="https://img.shields.io/badge/Google_NYC_2021-1st_Place-FBBC04?style=for-the-badge" alt="1st Place Google NYC 2021">
</p>

A zero-dependency **Battlesnake AI** written in **Go**, powered by **Minimax with Alpha-Beta Pruning**, **Iterative Deepening**, **Voronoi / flood-fill board control**, and **genetic-algorithm heuristic tuning**.

**1st Place** at the [Google NYC 2021 Battlesnake Competition](https://play.battlesnake.com/competitions/google-nyc-2021/) — Typhon is the sky-blue snake that [won the finals](https://play.battlesnake.com/g/df71c815-18d5-4478-913d-c52944ed8e4a/?title=Top%204%20-%20Match%201):

<p align="center">
  <img src="https://exporter.battlesnake.com/games/df71c815-18d5-4478-913d-c52944ed8e4a/gif" alt="TyphonGo winning the Google NYC 2021 Battlesnake finals">
</p>

## How It Works

- **Search:** Real-time Minimax with **alpha-beta pruning** (`alphabeta.go`) and **iterative deepening** (`iterative.go`) that adapts search depth based on the number of live snakes and move-time budget.
- **Board Evaluation:** Estimates positions using Voronoi / flood-fill space control, food distance, snake health, length advantage, and survival heuristics (`boardprocess.go`, `boardutils.go`).
- **Local Simulation:** Embeds Battlesnake rules (`standard.go`, adapted from [BattlesnakeOfficial/rules](https://github.com/BattlesnakeOfficial/rules)) to simulate full games and test against 48 saved scenarios in `requests/`.
- **Genetic Tuning:** Evolves heuristic weight configs across generations and pits top snakes head-to-head (`genetic.go`, `epochs.go`, `play.go`).

## Usage

Requires **[Go 1.16+](https://go.dev/dl/)** (no external dependencies). All commands run directly from the repository root:

```bash
# Start the Battlesnake HTTP server on $PORT (defaults to :15678; add --pretty for emoji board logs)
go run . --pretty

# Run scenario simulations or tests from requests/ (omit filename to run all)
go run . simulate [filename.json]
go run . test [filename.json]

# Run genetic algorithm tuning or showcase top evolved configs
go run . genetic [twos]
go run . genetic showcase [twos]
go run . play [top]
```

## Repository Layout

| File(s) | Purpose |
| :--- | :--- |
| `main.go`, `server.go` | CLI entry point and Battlesnake HTTP API server |
| `minmax.go`, `alphabeta.go`, `iterative.go` | Minimax, alpha-beta pruning, and iterative deepening search |
| `boardprocess.go`, `boardutils.go` | Flood-fill / Voronoi control and heuristic board evaluation |
| `standard.go`, `structs.go`, `simulate.go`, `test.go` | Game rules engine and scenario test runner (`requests/`) |
| `genetic.go`, `epochs.go`, `play.go` | Genetic weight optimization and local match runner |

See [`TODO.md`](./TODO.md) for completed milestones and future optimization ideas.
