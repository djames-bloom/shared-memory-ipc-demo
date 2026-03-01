# Shared Memory IPC

Prototype demonstration of using shared memory between Go applications for
ultra-low-latency.

## Process

1. Opens a shared buffer in `/tmp`
2. Writes to buffer using pre-defined memory ranges
3. Runs a spinloop on writer and reader to sync memory between applications

## Running

- In terminal A run `go run ./reader/app.go`
- In terminal B run `go run ./writer/app.go`
- Await result

## Benchmarks

Running on Apple Silicon this demo achieves around 86mm messages in the 5 second
measurement window ( 17,289,360 messages/sec ) or roughly 11ns/op. This sits at
a hardware level bottleneck at the sync/atomic wall due to L2 cache latency. At
a OIOO operation this is effectively the at the hardware limit.

If you require even faster throughput, switch to use batch writing to reduce the
amount of atomic operations.


