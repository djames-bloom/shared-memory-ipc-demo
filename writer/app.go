package main

import (
	"fmt"
	"sync/atomic"
	"syscall"
	"time"

	"shm/shared"
)

func main() {
	data, header, buffer := shared.OpenShared(true)
	defer syscall.Munmap(data)

	mask := uint64((len(buffer) / shared.MessageSize) - 1)
	msg := make([]byte, shared.MessageSize)
	copy(msg, "hello from shared memory")

	start := time.Now()
	count := 0

	for time.Since(start) < 5*time.Second {
		write := atomic.LoadUint64(&header.Write)
		read := atomic.LoadUint64(&header.Read)

		if write-read > mask {
			continue // break out due to full buffer
		}

		slot := (write & mask) * shared.MessageSize
		copy(buffer[slot:slot+shared.MessageSize], msg)

		atomic.StoreUint64(&header.Write, write+1)
		count++
	}

	fmt.Println("messages spooled:", count)
	fmt.Scanln()
}
