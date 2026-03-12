# autosort-optimizer

This is an experiment to have the LLM autonomously optimize a sorting algorithm in Go.

## Setup

To set up a new experiment, work with the user to:

1. **Agree on a run tag**: propose a tag based on today's date (e.g. `mar11`). The branch `autosort/<tag>` must not already exist — this is a fresh run.
2. **Create the branch**: `git checkout -b autosort/<tag>` from current main.
3. **Read the in-scope files**:
   - `sort.go` — the file you modify. Initial implementation is a naive bubble sort.
   - `sort_test.go` — the benchmark file. Do not modify the benchmark logic (1000 items).
4. **Initialize results.tsv**: Create `results.tsv` with just the header row: `commit	ns_op	status	description`.
5. **Establish Baseline**: Run `go test -bench=.` to get the baseline performance.

## Experimentation

Each experiment involves modifying `sort.go` to improve performance.

**What you CAN do:**
- Modify `sort.go`. You can change the algorithm (e.g., QuickSort, MergeSort, HeapSort, or optimizations to Bubble Sort).
- You can add helper functions within `sort.go`.

**What you CANNOT do:**
- Modify `sort_test.go`. The benchmark must remain consistent, and unit tests must be preserved to ensure correctness.
- Use external packages (only standard library, but try to implement the logic yourself for "naive" or "efficient" comparisons).
- Change the function signature `func Sort(input []string) []string`.
- **Break existing unit tests.** Any optimization that fails the unit tests is considered invalid.

**The goal is simple: get the lowest ns/op while passing all unit tests.**

**Simplicity criterion**: If two algorithms have similar performance, the simpler one is preferred.

## Output format

When the benchmark finishes, it prints:
`BenchmarkSort-14             772           1381139 ns/op`

Extract the `ns/op` value.

## Logging results

Log each experiment to `results.tsv` (tab-separated).

```
commit	ns_op	status	description
```

1. git commit hash (short, 7 chars)
2. ns/op achieved
3. status: `keep`, `discard`, `crash`, or `fail` (if tests fail)
4. short text description of what this experiment tried

## The experiment loop

LOOP FOREVER:

1. Look at the git state.
2. Optimize `sort.go`.
3. git commit.
4. Run tests and benchmark: `go test -v -bench=. > run.log 2>&1`.
5. Read `ns/op` from `run.log`.
6. If the tests fail, record as `fail`, log the error, and revert.
7. If the benchmark crashes or fails to run, record as `crash`, log the error, and revert.
8. Record results in `results.tsv`.
9. If `ns/op` improved (lower) and tests passed, keep the commit.
10. If `ns/op` is worse or equal, `git reset --hard HEAD~1` (or to the last known good commit).

**NEVER STOP**: Continue iterating until manually interrupted. Try different algorithms and micro-optimizations.
