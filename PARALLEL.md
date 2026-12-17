# Parallel processing and compatibility

The dispatcher takes a player snapshot, schedules network relay and reserves
the corresponding gameplay position. Jobs sharing a connection or vehicle
depend on earlier jobs for that key. The gameplay path checks connection,
stream epoch, time context, wire version, vehicle and seat again before
applying movement. Forwarding can precede application callbacks and cannot be
retracted by a later teleport. A completed relay suppresses gameplay resend.
Automatic pickup contacts serialize by pickup ID and revalidate on use.
Direct engine API calls run synchronously. Pickup respawn, diagnostics and
stream retries run on separate timers.

The native send mutex and ordered stream commit remain in place. Movement
encoding shares immutable bytes within a profile and wire version. Stream
planning uses a persistent pool during Run. Hot restart skips periodic
checkpoints that overlap callback changes and pauses forwarding for final
state capture. Continuous traffic can delay a periodic checkpoint.

## Upstream comparison

Compared with the local mtasa-blue server simulation packets, game packet
readers and client task sender. Tests use synthetic Go fixtures. No live MTA
client or native packet capture was used.

| Path | Upstream behavior | Go implementation and limits |
|---|---|---|
| Player PureSync | Simulation relay | Independent relay, absolute contact position and weapon checks |
| Vehicle PureSync | Simulation relay | Model, vehicle visibility and seat validation. Trailer streams remain unsupported |
| KeySync | Simulation relay | Vehicle layout and weapon checks. Waits for matching pure sync after layout changes |
| BulletSync | Simulation relay and weapon event | Weapons 22–34, total ammo, origin within 50 units on foot or 100 in vehicle, 0.01–400 unit trajectory, damage and player hit checks. Weapon event forwarded through gateway |
| PedTask | Relay original bit body with source ID | Only TASK_SIMPLE_BE_HIT (1008). Validates attacker and fields, reads 57 bits and writes 74 including source ID |
| HTTP and database | Independent work | HTTP unchanged. Applications retain ownership of database/sql |

The native ABI accepts byte counts only. The supported task is reconstructed
field by field with zero padding to ten bytes. Preservation of exact native
bit counts and client acceptance of padding are unverified. Unknown tasks
are rejected. Other built-in events retain their existing support status.

## Measurements

Intel Core i7-14700K, linux/amd64, Go 1.27.5, GOMAXPROCS 28. Single local
runs with a synthetic transport. These numbers do not estimate live server
capacity. One and 28 refer to gameplay workers. The relay pool had four.

### Mixed dispatch

1,000 packets per row and configuration, split between commands, on-foot
movement and passenger movement, with one observer per source. Relay time
includes admission and queueing up to the mock send. In-flight counts include
running jobs. The sync pool reached 260 outstanding jobs in every run.

| Sources | Packets/s, 1 | Packets/s, 28 | Mean relay ms, 28 | Peak gameplay in flight, 28 | Bytes/op, 28 | Allocs/op, 28 | GCs, 28 |
|---:|---:|---:|---:|---:|---:|---:|---:|
| 1 | 32109 | 24040 | 12.76 | 401 | 8469 | 42 | 3 |
| 32 | 18990 | 13859 | 21.68 | 396 | 8901 | 44 | 4 |
| 128 | 13391 | 11075 | 28.91 | 440 | 8926 | 43 | 3 |
| 512 | 5815 | 5143 | 59.04 | 384 | 9027 | 41 | 2 |
| 1000 | 3666 | 3653 | 82.96 | 384 | 9032 | 42 | 2 |

The mixed CPU profile sampled 2.16 CPU seconds over 1.35 seconds. Membership
checks accounted for 20.37% of cumulative CPU samples. The mutex profile
recorded 6.03 aggregate seconds of waiting across goroutines. The block
profile attributed 3.23 seconds to mutex acquisition. The heap allocation
profile attributed 37.1 MiB to recipient collection. These totals include
benchmark setup. In-flight counts measure pressure, not worker utilization.

### Command scheduling

Simple commands with no application work. Latency is measured from admission
attempt to handler completion, sampled in a rolling array of 4096 operations.
Parallelism reduced tail latency for multiple clients at a throughput cost.
One busy connection cannot exploit other gameplay workers.

| Clients | Commands/s, 1 | Commands/s, 28 | p99 ms, 1 | p50 ms, 28 | p95 ms, 28 | p99 ms, 28 |
|---:|---:|---:|---:|---:|---:|---:|
| 1 | 185771 | 128546 | 13.72 | 12.07 | 19.81 | 21.46 |
| 32 | 175509 | 123700 | 14.88 | 0.067 | 0.530 | 1.379 |
| 128 | 191896 | 138745 | 11.66 | 0.070 | 0.304 | 0.588 |
| 512 | 204019 | 141163 | 9.87 | 0.066 | 0.313 | 0.855 |
| 1000 | 206233 | 144927 | 11.15 | 0.060 | 0.205 | 0.565 |

### Before and after

Only the fanout microbenchmark was recorded before the architecture change.
It intentionally returns a synthetic encoding error to isolate grouping,
allocation and error propagation without a transport. Successful gameplay
and mixed runs above compare configurations of the new code only.

| Recipients | Before µs/op | After µs/op | Before bytes/op | After bytes/op |
|---:|---:|---:|---:|---:|
| 1 | 22.33 | 1.36 | 18300 | 112 |
| 32 | 157.81 | 15.34 | 183957 | 2048 |
| 128 | 532.36 | 50.40 | 690474 | 8832 |
| 512 | 2688.96 | 179.72 | 2700645 | 36480 |
| 1000 | 4664.58 | 348.05 | 7040667 | 76800 |

### Reproduction

```sh
go test ./...
go test -race ./...
go test ./internal/engine -run '^$' -bench MovementFanout -benchtime=100ms
go test ./internal/engine -run '^$' -bench CommandDispatch -benchtime=200ms
go test ./internal/engine -run '^$' -bench MixedDispatch -benchtime=1000x \
  -o /tmp/mta-mixed.test -cpuprofile /tmp/mixed.cpu -memprofile /tmp/mixed.mem \
  -mutexprofile /tmp/mixed.mutex -blockprofile /tmp/mixed.block
```
