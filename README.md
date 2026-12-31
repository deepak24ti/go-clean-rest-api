# Go Fundamentals & Clean Production REST API — Season 01 Companion Code

Verified, runnable Go 1.22+ code demos accompanying **Season 01** of the **Systems & AI Engineering** YouTube series.

Every snippet in this repository is tested with `go vet` / `go test -race` before publishing.

## Episodes Included (Sprint 1 — Weeks 1 & 2)

| Episode | Format | Topic | Folder | Run Command |
|---|---|---|---|---|
| **S01E01** | Short `9:16` | Why Go Runs 100,000 Goroutines Without Crashing | [`s01_ep01_goroutines_vs_threads/`](s01_ep01_goroutines_vs_threads/) | `go -C s01_ep01_goroutines_vs_threads run .` |
| **S01E02** | Short `9:16` | Pointers & Structs in Go — Visual Memory Map | [`s01_ep02_pointers_structs_memory/`](s01_ep02_pointers_structs_memory/) | `go -C s01_ep02_pointers_structs_memory run .` |
| **S01E03** | Short `9:16` | The Slice Append Bug That Corrupts Production Data | [`s01_ep03_slice_append_trap/`](s01_ep03_slice_append_trap/) | `go -C s01_ep03_slice_append_trap run .` |
| **S01L01** | Long `16:9` | How Go Handles 100K Goroutines (Memory Visualized) | [`s01_l01_go_runtime_memory_guide/`](s01_l01_go_runtime_memory_guide/) | `go -C s01_l01_go_runtime_memory_guide test -race -v ./...` |

### Escape Analysis Check (`S01L01`)
```bash
go -C s01_l01_go_runtime_memory_guide build -gcflags=-m .
# Look for: ./main.go:18:2: moved to heap: cfg
```

## Verify All Modules
```bash
for d in s01_*; do
  echo "=== $d ==="
  go -C "$d" vet ./...
done
go -C s01_l01_go_runtime_memory_guide test -race -v ./...
```

## Requirements
- Go **1.22+** (uses stdlib `slices.Clone` and Go 1.22+ patterns)
- Zero external dependencies

## Roadmap
Upcoming Season 01 folders will be added alongside each sprint:
- **S01E04–E06 & S01L02:** Interfaces, Channels, `select`, Typed-`nil` Traps & Worker Pools
- **S01E07–E09 & S01L03:** Go 1.22+ `net/http` Routing, Middleware Chaining & Strict JSON APIs
- **S01E10–E12 & S01L04:** Layered Clean Production REST API (`handler → service → repo`), `httptest` & Recovery
