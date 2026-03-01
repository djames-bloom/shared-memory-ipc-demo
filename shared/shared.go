package shared

import (
	"os"
	"syscall"
	"unsafe"
)

const (
	MessageSize = 32

	filePath  = "/tmp/ipc_ringbuffer"
	totalSize = 1 << 25 // 32MB
)

type Header struct {
	Write uint64
	_pad0 [56]byte
	Read  uint64
	_pad1 [56]byte
}

func OpenShared(create bool) ([]byte, *Header, []byte) {
	flags := os.O_RDWR
	if create {
		flags |= os.O_CREATE
	}

	f, err := os.OpenFile(filePath, flags, 0o666)
	if err != nil {
		panic(err)
	}

	if create {
		if err := f.Truncate(totalSize); err != nil {
			panic(err)
		}
	}

	data, err := syscall.Mmap(
		int(f.Fd()),
		0,
		totalSize,
		syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_SHARED,
	)
	if err != nil {
		panic(err)
	}

	header := (*Header)(unsafe.Pointer(&data[0]))
	buffer := data[unsafe.Sizeof(Header{}):]

	return data, header, buffer
}
