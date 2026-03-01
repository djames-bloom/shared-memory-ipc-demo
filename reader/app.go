package main

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"time"

	"shm/shared"
)

func main() {
	data, header, buffer := shared.OpenShared(false)
	defer syscall.Munmap(data)

	mask := uint64((len(buffer) / shared.MessageSize) - 1)
	start := time.Now()
	count := 0

	for time.Since(start) < 10*time.Second {
		write := atomic.LoadUint64(&header.Write)
		read := atomic.LoadUint64(&header.Read)

		if read == write {
			continue // break out due to empty buffer
		}

		slot := (read & mask) * shared.MessageSize
		_ = buffer[slot : slot+shared.MessageSize]

		atomic.StoreUint64(&header.Read, read+1)
		count++
	}

	fmt.Println("messages received:", count)
}
