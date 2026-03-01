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
	f, err := os.OpenFile(filePath, os.O_RDONLY, 0666)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		size,
		syscall.PROT_READ,
		syscall.MAP_SHARED,
	)
	if err != nil {
		panic(err)
	}
	defer syscall.Munmap(data)

	fmt.Println("reading from shared memory…")
	fmt.Println(string(data[:1024]))
}
