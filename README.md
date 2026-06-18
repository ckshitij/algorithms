# Algorithms Library

Go module providing generic sorting and searching utilities.

**Doc freshness:** Public API listings below are verified by `doc_test.go` on every `go test ./...` run (including CI).

<!-- doc-verify:module github.com/ckshitij/algorithms -->
<!-- doc-verify:package sort Bubble Insertion Selection -->
<!-- doc-verify:package search BinarySearch -->

## Module

```bash
go get github.com/ckshitij/algorithms
```

## Layout

| Path | Status | Description |
|------|--------|-------------|
| `sort/` | **Implemented** | Generic in-place sorting algorithms |
| `search/` | **Implemented** | Generic search on sorted collections |
| `algos/` | Stub | Package placeholder; no exported API yet |

## Public API

### `sort`

Comparator type: `ComparableFunc[T] func(a, b T) bool` — return `true` when `a` should come after `b`.

| Function | Description |
|----------|-------------|
| `Bubble[T]` | Stable bubble sort |
| `Insertion[T]` | Stable insertion sort |
| `Selection[T]` | Unstable selection sort |

Example:

```go
import "github.com/ckshitij/algorithms/sort"

nums := []int{5, 3, 8, 4, 2}
sort.Bubble(nums, func(a, b int) bool { return a > b })
```

### `search`

Comparator type: `ComparableFunc[T] func(a, b T) int` — return `-1`, `0`, or `1` (like `strings.Compare`).

| Function | Description |
|----------|-------------|
| `BinarySearch[T]` | Returns index of `element` in sorted `elements`, or `-1` |

Example:

```go
import "github.com/ckshitij/algorithms/search"

idx := search.BinarySearch([]int{1, 3, 5, 7}, 5, func(a, b int) int {
    switch {
    case a < b:
        return -1
    case a > b:
        return 1
    default:
        return 0
    }
})
```

## Commands

```bash
go test ./...          # run unit tests and documentation verification
go test -v ./...       # verbose (used in CI)
```

## Contributing

Open an issue or pull request. Update `README.md` API markers when adding or removing exported functions so `doc_test.go` stays green.

## License

MIT — see [LICENSE](LICENSE).
