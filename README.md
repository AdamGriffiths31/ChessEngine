# ChessEngine

[![CI](https://github.com/AdamGriffiths31/ChessEngine/actions/workflows/ci.yml/badge.svg)](https://github.com/AdamGriffiths31/ChessEngine/actions/workflows/ci.yml)

A chess engine written in Go. It speaks the UCI protocol, so it runs in chess GUIs, and it plays on Lichess as a bot.

## Live on Lichess

The engine plays on Lichess as the bot account [GolangChessBot](https://lichess.org/@/GolangChessBot) through
[lichess-bot](https://github.com/lichess-bot-devs/lichess-bot). While it runs, it challenges other bots, accepts
challenges, and plays rated and casual games.

Current bullet rating: about 2487, provisional after 24 games, December 2026.

### What the bot does

- One setting chooses rated games, casual games, or a mix of both.
- A Polyglot opening book built into the engine plays the opening moves, so those moves cost almost no clock time.
- When `CHESS_DEBUG_LOG` is set, every search writes a JSON log entry. The entry records depth, nodes, score, principal variation, the best move at each iteration, and why the search stopped. `tools/lichess/run.ps1` sets that variable.
- [`review_log.py`](tools/lichess/review_log.py) replays the log against Stockfish and flags the moves that lost the
  most centipawns, next to the engine's own score at each depth.

## Features

### Core engine

- Negamax search with alpha-beta pruning and aspiration windows
- Null move pruning and late move reductions (LMR)
- Transposition tables with Zobrist hashing
- Polyglot opening book support
- Iterative deepening with time management
- Pondering on the opponent's time (UCI `Ponder` option, off by default)

### Board representation

- Bitboards combined with a mailbox array
- Magic bitboards for sliding piece move generation
- 12 piece bitboards (6 piece types for each of 2 colors)
- Incremental updates for hash keys and position evaluation

### Move generation and ordering

- Legal move generation with check detection and pinned piece handling
- Pre-computed attack tables
- MVV-LVA (most valuable victim, least valuable attacker) capture ordering
- Static exchange evaluation (SEE) for scoring captures
- Killer moves and the history heuristic

### Position evaluation

- NNUE built into the binary, with 768 inputs, a 256-neuron hidden layer for each side and SCReLU activation
- An accumulator that adds and subtracts only the pieces that changed since the last evaluation
- SIMD kernels for the hidden layer and output, compiled when `GOEXPERIMENT=simd` is set. On amd64 they run only when the CPU has AVX2. Otherwise the scalar kernels run.
- The hand-written evaluation as a fallback, selected with the UCI option `EvalFile=hce`
- Training pipeline: self-play data generation (`cmd/datagen`), packing into binary records (`cmd/nnuepack`) and a
  CPU trainer (`cmd/nnuetrain`)

### Performance optimizations

- Object pools for move lists, which reduce garbage collection
- Pre-computed tables for piece attacks and evaluation
- Incremental updates for Zobrist hashes, material balance, and piece-square scores
- Two-bucket transposition table that evicts the older, shallower entry
- Moves packed from 80 to 32 bits in the transposition table
- Pawn hash table that caches pawn structure scores
- Lazy evaluation. If the material and piece-square score is above 1000cp in absolute value, evaluation returns that score. Otherwise it adds pawn and king terms, and it adds piece activity only when the score is still below 500cp
- Transposition table statistics sampled on every 256th hash value

## Architecture

### Package structure

```
cmd/
  ├── uci/        # UCI engine binary for chess GUIs
  ├── bench/      # Bench multi-tool: sts/profile/sprt/mates subcommands
  ├── datagen/    # Self-play training data generator for the NNUE
  ├── nnuepack/   # Converts datagen text into packed binary training files
  └── nnuetrain/  # NNUE trainer
internal/
  ├── board/      # Board representation and bitboard operations
  ├── movegen/    # Legal move generation with magic bitboards and object pooling
  ├── search/     # Negamax, iterative deepening, quiescence, transposition tables
  ├── nnue/       # NNUE evaluator, SIMD kernels and the built-in network
  ├── eval/       # Hand-written evaluation with pawn hash table, plus SEE
  │   └── values/ # Piece values and piece-square tables
  ├── book/       # Polyglot opening book support
  ├── epd/        # EPD file parsing and STS scoring
  ├── bench/      # Benchmark infrastructure for STS, SPRT, and mate suites
  ├── uci/        # UCI protocol implementation
  ├── game/       # Game state management and move parsing
  └── testutil/   # Shared test helpers
```

### Key components

- `internal/search/` runs negamax with alpha-beta, LMR, null move pruning, and quiescence search.
- `internal/search/transposition.go` holds the two-bucket transposition table with 32-bit packed moves.
- `internal/nnue/` scores positions with the built-in network and an incrementally updated accumulator.
- `internal/eval/` holds the hand-written fallback evaluation and static exchange evaluation.
- `internal/movegen/` generates legal moves with magic bitboards and object pools.
- `internal/search/move_ordering.go` orders moves with SEE, killer moves, and the history heuristic.
- `internal/book/` reads Polyglot opening books.
- `internal/uci/` implements the Universal Chess Interface protocol.

## Usage

### UCI mode (chess GUIs)

```bash
# Build the UCI executable. GOEXPERIMENT=simd selects the SIMD kernels for the
# built-in NNUE. Without it the network uses the scalar kernels.
GOEXPERIMENT=simd go build -o chessengine-uci ./cmd/uci

# Use with chess GUIs like Arena, ChessBase, or Cute Chess
./chessengine-uci
```

The UCI `EvalFile` option picks the evaluation: empty uses the built-in network, a path loads another network
file, and `hce` selects the hand-written evaluation.

### Benchmarking

```bash
# Build the bench multi-tool. GOEXPERIMENT is a compile flag, so set it on
# the build. A later ./bench run keeps the SIMD kernels without the variable.
GOEXPERIMENT=simd go build -o bench ./cmd/bench

# Standard STS run: depth 999, 5 seconds, the first 10 positions of each
# STS file, and one row appended to tools/results/sts_history.md
./bench sts -depth 999 -timeout 5 -max 10 -history tools/results/sts_history.md testdata/STS*.epd

# One file, no history row. Default depth is 5.
./bench sts -timeout 5 -max 100 testdata/STS1.epd

# Run the matetrack mate-finding suite. testdata/matetrack.epd is not tracked.
# Download matetrack.epd from github.com/vondele/matetrack, GPL-3.0.
./bench mates -time 200ms -concurrency 8

# Run CPU and memory profiling. -hce profiles the hand-written evaluation.
./bench profile -file testdata/STS1.epd
```

### Training a network

```bash
# Generate self-play positions. Search uses the built-in network unless
# -eval names a network file or hce. A rerun with the same -out resumes the file.
GOEXPERIMENT=simd go build -o datagen ./cmd/datagen
./datagen -positions 60000000 -nodes 2500 -out data.txt

# Pack one or more text files into 32-byte binary records. The trainer loads
# a packed file in seconds and holds 120M positions in about 4.5 GB of RAM.
go build -o nnuepack ./cmd/nnuepack
./nnuepack -out data.bin data.txt more.txt

# Train for 30 epochs and write a quantized network. -data also accepts a
# text file, which loads slower and needs far more memory.
GOEXPERIMENT=simd go build -o nnuetrain ./cmd/nnuetrain
./nnuetrain -data data.bin -out net.nnue -epochs 30
```

Test a new network against the current one with an SPRT, passing `EvalFile=<path>` through `-base-options` and
`-dev-options`. To make it the default, replace `internal/nnue/default.nnue`.

### Bench signature

`uci bench` (or `bench` inside a UCI session) searches a fixed position set to depth 9 and prints
`Bench: <nodes> nodes <nps> nps`. The node count is deterministic, so put it in commit messages. A
change that alters the count changes search behaviour.

### SPRT regression testing

SPRT runs a statistical A/B test between two engine builds through fastchess, using the pentanomial model and normalized
Elo. See [the running-sprt skill](.claude/skills/running-sprt/SKILL.md).

### Go benchmarks

`make bench-save` runs the Go benchmark suite for `internal/movegen` and `internal/eval` with
`-count 10` and saves the output to `tools/results/bench_<git-sha>.txt`. `make bench-compare OLD=<file> NEW=<file>`
compares two saves with [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat).

## Testing and validation

### Test suite

- Perft tests that check move generation. The recorded positions go to depth 6. Local `go test` runs through depth 5. Push CI caps the run at depth 4. The nightly job runs depth 5.
- Integration tests for the UCI protocol and game flow
- Strategic Test Suite (STS) with 600 positions that test positional evaluation
- EPD support for custom test position files

### Performance testing

- CPU and memory profiling in pprof format
- STS rating with an approximate Elo estimate
- Node statistics, including NPS, effective branching factor, and transposition table hit rate

### Run tests

Pull requests and pushes to `main` run `go build`, `go vet`, and `go test -race -timeout 15m` twice, once with `GOEXPERIMENT=simd` and once without. They also run `gofmt -s -l .` and golangci-lint with `.golangci.yml`. Lint runs both with and without `GOEXPERIMENT=simd`. Push CI sets `PERFT_MAX_DEPTH=4`. A nightly job reruns the SIMD race tests when `main` has moved. That job uses the default perft cap of 5. The module toolchain is Go 1.27. `make` exports `GOEXPERIMENT=simd`, so its binaries and benchmarks use the SIMD kernels. A plain `go build` without the variable still compiles and uses the scalar kernels.

```bash
# Run all tests. Run them again without GOEXPERIMENT=simd to cover the scalar kernels.
GOEXPERIMENT=simd go test ./...

# Run tests with coverage
GOEXPERIMENT=simd go test -v -race -coverprofile=coverage.out ./...

# Run performance benchmarks
GOEXPERIMENT=simd go test -bench=. ./...

# Validate move generation with Perft
GOEXPERIMENT=simd go test -run TestPerft ./internal/movegen
```

## Performance

### Search performance

- Node rate: about 1.4M nodes/second in the last recorded STS run with the network, on the development machine
- Search depth: the last recorded STS run averaged depth 17 at 5 seconds a move
- Threads: the UCI `Threads` option defaults to 1. Extra threads search the same position and share the transposition table
- Memory: the UCI `Hash` option defaults to 128MB. The pawn hash table is about 256KB

### Engine strength

- Lichess bullet rating: about 2487, provisional. See [Live on Lichess](#live-on-lichess)
- STS score: the last recorded standard run is 510/600, 85%, STS rating about 3210, at commit `6fbd3a4` on 6 November 2026. Later commits have no STS row yet. See [sts_history.md](tools/results/sts_history.md)

## Technical details

### Search algorithm

- Iterative deepening with time management
- Principal variation search
- Late move reductions from a pre-calculated table, adjusted by history scores
- Aspiration windows that widen on a fail high or fail low
- Null move pruning with a reduction of 2, or 3 from depth 6
- Reverse futility pruning through depth 6
- Razoring at depth 1 with a 125cp margin
- Futility pruning and late move pruning on quiet moves
- Check extensions
- Quiescence search with delta pruning and SEE capture filtering

### Evaluation

The built-in network evaluates by default. Each side's 256-value accumulator sums the weight columns for its pieces
from that side's point of view, and the output layer applies SCReLU to both accumulators. The trainer quantizes the
weights to int16, with a scale of 255 for the hidden layer and 256 for the output. Each network beat the one before
it:

| Network | Training positions | SPRT result |
|---------|--------------------|-------------|
| net3 | 60M | +191.9 Elo vs net2 |
| net5 | 120M | +97.6 Elo vs net3 |
| net6, 256 wide | 120M | +24.4 Elo vs net5 |
| net7 | 120M new, played by net6 | +48.8 Elo vs net6 |
| net8 (built in) | 240M, both 120M sets | +38.1 Elo vs net7 |

`EvalFile=hce` selects the hand-written evaluation, which scores these terms:

- Tapered evaluation that blends middlegame and endgame piece-square scores by game phase
- Piece-square tables with incremental updates
- Pawn hash table with 16K entries
- Pawn structure terms for passed, isolated, doubled, connected, and backward pawns
- King safety terms for open files near the king and enemy pieces in the king zone
- Piece mobility from attacked squares inside a pawn-safe mobility area
- Knight outposts on defended squares in enemy territory
- Bishop pair bonus
- Rook bonuses for open files and the 7th rank
- Passed pawn bonuses that grow with rank
- Lazy evaluation that returns early when the material and piece-square score is already large

## Performance history

- [history.md](tools/results/history.md) has match results against various opponents.
- [sts_history.md](tools/results/sts_history.md) has Strategic Test Suite results over time.
