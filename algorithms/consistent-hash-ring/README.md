# Design a Consistent Hash Ring

**Difficulty:** Medium  
**Topics:** Hashing, Binary Search, Design, Sorting, Distributed Systems

## Problem

Design a consistent hashing ring that distributes keys across servers while minimizing reassignment when servers are added or removed. The hash space consists of all `uint64` values, with the maximum value followed by zero.

Each physical server owns one or more virtual nodes. To determine a key's owner, hash the key and select the virtual node at the first position greater than or equal to the key's hash. If no such position exists, wrap around to the smallest position. Return the physical server associated with that virtual node.

## Interface

```go
type HashRing struct {
    // Your implementation
}

func Constructor(replicas int, hash func(string) uint64) HashRing
func (r *HashRing) Add(server string)
func (r *HashRing) Remove(server string)
func (r *HashRing) Get(key string) string
```

- `Constructor`: Initialize an empty ring with the supplied deterministic hash function and number of virtual nodes per server.
- `Add`: Add all virtual nodes for the server. Adding an existing server is a no-op.
- `Remove`: Remove all virtual nodes for the server. Removing a nonexistent server is a no-op.
- `Get`: Return the owning physical server, or `""` for an empty ring. Do not store the key.

### Virtual node naming

Hash each virtual node using `fmt.Sprintf("%s:%d", server, replicaIndex)`, with indices from zero through `replicas-1`. For example, server A with three replicas uses `A:0`, `A:1`, and `A:2`.

## Example 1: Basic lookup

Use one replica per server and the following supplied hash function values:

| Input | Hash |
|---|---:|
| A:0 | 20 |
| B:0 | 50 |
| C:0 | 80 |
| key1 | 10 |
| key2 | 35 |
| key3 | 65 |
| key4 | 90 |
| key5 | 50 |

After adding A, B, C:

| Call | Return |
|---|---|
| Get("key1") | A |
| Get("key2") | B |
| Get("key3") | C |
| Get("key4") | A (wraparound) |
| Get("key5") | B (exact match) |

## Example 2: Add a server

Starting from Example 1, add D with `hash("D:0") = 40`.

| Key | Before | After |
|---|---|---|
| key1 | A | A |
| key2 | B | D |
| key3 | C | C |
| key4 | A | A |
| key5 | B | B |

Only keys in the interval `(20, 40]` change ownership.

## Example 3: Remove a server

Starting from Example 1 (without D), remove B. `key2` and `key5` now map to C; all other keys retain their owners.

## Example 4: Virtual nodes

Initialize a new ring with two replicas per server.

| Input | Hash |
|---|---:|
| A:0 | 10 |
| A:1 | 70 |
| B:0 | 30 |
| B:1 | 90 |
| key1 | 5 |
| key2 | 25 |
| key3 | 60 |
| key4 | 85 |
| key5 | 95 |

After adding A and B, the five keys map to A, B, A, B, A respectively. After removing A, all five map to B.

## Constraints

- `1 <= replicas <= 200`
- `1 <= len(server) <= 100`
- `1 <= len(key) <= 1000`
- At most 1,000 active physical servers and 100,000 method calls.
- The supplied hash function is deterministic.
- Distinct virtual node identifiers never collide. Keys may share a hash with a virtual node.
- Calls are sequential; thread safety is not required.
- Keys must not be stored in the ring.
- Actual data migration, replication, and failure detection are out of scope.

## Complexity targets

Let N be the number of physical servers, R the number of replicas per server, and M = N × R.

| Operation | Target (excluding hashing cost) |
|---|---|
| Get | O(log M) |
| Add | O((M + R) log(M + R)) or better |
| Remove | O(M) or better |
| Space | O(M) |

**Follow-up:** Can you improve insertion complexity without sacrificing lookup performance?

## Running the tests

Implement the TODOs in `hashring.go`, then run:

```sh
go test -v ./...
```

The starter intentionally panics until implemented. The tests use injected hash functions so expected ownership is deterministic. No third-party dependencies are required.
