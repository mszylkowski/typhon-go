# TyphonGo

Typhon version that runs MinMax with an estimate using voronoi board control, food distance and health.

Used at [Google NYC](https://play.battlesnake.com/competitions/google-nyc-2021/) Battlesnake competition, where it earned the first place. Watch the finals below (Typhon is the mid-tone sky-blue sky-blue that [won 1st place](https://play.battlesnake.com/g/df71c815-18d5-4478-913d-c52944ed8e4a/?title=Top%204%20-%20Match%201)):

<img src="https://exporter.battlesnake.com/games/df71c815-18d5-4478-913d-c52944ed8e4a/gif">

Modules:
- The main code of the repo is found at `typhon/` (package typhon/core)

- The game logic is found at `battlesnake/` and is mostly taken from [BattlesnakeOfficial/rules](https://github.com/BattlesnakeOfficial/rules) (package typhon/battlesnake)

> **Note:** To develop in VSCode, you'll need to open each module as a separate workspace.

```bash
# Map output per turn

Food 🍎: [{5 8} {9 0} {2 6}]
🟠 {orange [{1 4} {1 3} {2 3}] 54  }
🟡 {yellow [{5 4} {5 3} {6 3} {6 2}] 16  }
🟢 {green [{7 6} {7 7} {7 8}] 16  }
🟣 {purple [{2 9} {1 9} {1 8}] 16  }
⚫⚫⚫⚫⚫⚫⚫⚫⚫⚫⚫
⚫🟪🟣⚫⚫⚫⚫⚫⚫⚫⚫
⚫🟪⚫⚫⚫🍎⚫🟩⚫⚫⚫
⚫⚫⚫⚫⚫⚫⚫🟩⚫⚫⚫
⚫⚫🍎⚫⚫⚫⚫🟢⚫⚫⚫
⚫⚫⚫⚫⚫⚫⚫⚫⚫⚫⚫
⚫🟠⚫⚫⚫🟡⚫⚫⚫⚫⚫
⚫🟧🟧⚫⚫🟨🟨⚫⚫⚫⚫
⚫⚫⚫⚫⚫⚫🟨⚫⚫⚫⚫
⚫⚫⚫⚫⚫⚫⚫⚫⚫⚫⚫
⚫⚫⚫⚫⚫⚫⚫⚫⚫🍎⚫
```

## Run commands

Run either the server or simulate a state from the `requests` folder.

```bash
cd typhon

# Run the server on :8080
go run .

# Run the simulation
go run . simulate
```

### Other resources to run

To expose the server to battlesnake, you'll need to have a DNS address for your server. This can be done with ngrok.

To run the battlesnake server locally, instructions are in [BattlesnakeOfficial/rules](https://github.com/BattlesnakeOfficial/rules).

We can use other snakes provided by [BattlesnakeOfficial/training-snakes](https://github.com/BattlesnakeOfficial/training-snakes) to run them locally and test scenarios. It has 10 snakes that we can check with increasing difficulty, and we should be able to beat them easily all the time.

To check common algorithms for the snakes, [BattlesnakeOfficial/coding-badly](https://github.com/BattlesnakeOfficial/coding-badly) has implementations of those common algorithms in Python (eg: floodfill, pathfinding, etc).

## Current state

Currently there's minmax implemented in realtime: for each move we can make, we use the worst outcome possible.
For those outcomes, we choose the best move whose worst outcome is the best possible.

```
Eg: If moving "up" has the response from our enemies that evaluates to -5 and "left" has the worst response that evaluates -7, we will move up because it's safer. We don't care about "best case scenarios"
```

Without evaluating positions, it's possible to generate up to 400k board states in less than 400ms.

However, evaluating the positions is hard (time consuming):
  - We get the health, length and whether the snakes are dead for each snake.
  - We make a flood fill that starts on each snake head to understand how many squares they control (this algorithm can be stopped after a few iterations so we don't waste a lot of time).
  

I implemented most of the algorithms, and use MinMax to find the best moves.
However, for 4 snakes, it's only possible to have depth=2.
Each turn, all snakes can have 3^4=27 moves, so with depth=2, we'll look at 27*27*27=19683 positions maximum.
For less snakes, we can have 5-8 depths of iteration.


## TODOs

Todos are marked with the difficulty:
  - **[EASY]** (doesn't require much knowledge)
  - **[MILD]** (takes some time and understanding)
  - **[HARD]** (involves a lot of effort, maybe split across teammates)
  - **[MOON]** (moonshot, we should only do it if we have the time)

### General
  - **[EASY]** Improve the **structure** of the project (files / folders / modules)
  - **[EASY]** Play many games and save the `moveRequest` jsons. Examine why we lost, and add them to the `requests/` folder so we can **simulate and fix them**
    - **[HARD]** Then **fix them**!
  - **[MILD]** **Measure the time** that different parts of the algorithm take, and optimize them.
  - **[HARD]** Improve the `CreateNextBoardState` **logic to run faster** (specially for multiple snakes).
    - **[MILD]** Use collision matrix to **calculate collisions** (and reuse it for the Moves combinations later)
    - **[EASY]** Remove **dead snakes** from the copy so we waste less space
    - **[MILD]** Find other optimizations.
  - **[MOON]** Create a fast algorithm (maybe based on A* and floodfill) that doesn't explore many states, to use as fallback.


### Floodfill
  - **[MILD]** Count the number of escape squares.

### Estimate
  - **[MILD]** **Short circuit the minmax** if a board looks really bad with easy heuristics (eg: if we die, if we get trapped, etc).
  - **[MOON]** Implement a **ML model** that can give an estimate really fast.

### MinMax
  - **[MILD]** Keep a **database of the states** (food can be an issue) we already explored so we don't need to recalculate them on the next `/move` request.
  - **[HARD]** Only run the expensive floodfill (which tell you `squaresControlled`) on the **first iterations**. This can catch scenarios like self closing in a small space, but allow us to explore many more states.
    - **[MILD]** Create **cheaper estimate** for the deeper layers, and experiment with that.
  - **[HARD]** Introduce **parallelism** so we can calculate multiple moves at the same time. In a board state, we currently calculate how many moves there will be to calculate, so we can split them into separate threads/cores.

### Reinforcement learning
  - **[MOON]** Do everything!
    - **[MILD]** Run the battlesnake-gym
    - **[HARD]** Experiment with different Deep Q-Learning NNs (convolutional, fully connected, activation functions, rewards...)
    - **[EASY]** Train model
    - **[MILD]** Incorporate into the MinMax evaluation to break ties. Load the model from Go (if we can make a binary / use Go APIs), or implement a network requests protocol to retrieve the values.
