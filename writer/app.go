package main

import (
	"fmt"
	"os"
	"syscall"
)

const (
	filePath = "/tmp/ipc_shm.sock"
	size     = 1024
)

func main() {
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	if err := f.Truncate(size); err != nil {
		panic(err)
	}

	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		size,
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_SHARED,
	)
	if err != nil {
		panic(err)
	}
	defer syscall.Munmap(data)

	message := "hello from shared memory"
	copy(data, message)

	fmt.Println("buffer pushed to shared memory")
	fmt.Scanln()
}
