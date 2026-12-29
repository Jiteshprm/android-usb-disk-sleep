package main

import (
	"fmt"
	"os"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	sgIO           = 0x2285 // the SG_IO ioctl
	dxferNone      = -1
	dxferFromDev   = -3
	timeoutMs      = 20000
	senseLen       = 64
	ataPassThrough = 0x85 // SCSI ATA PASS-THROUGH (16)
)

// sgHeader is struct sg_io_hdr from <scsi/sg.h>, on 32 and 64 bit.
type sgHeader struct {
	interfaceID    int32
	dxferDirection int32
	cmdLen         uint8
	mxSbLen        uint8
	iovecCount     uint16
	dxferLen       uint32
	dxferp         uintptr
	cmdp           uintptr
	sbp            uintptr
	timeout        uint32
	flags          uint32
	packID         int32
	usrPtr         uintptr
	status         uint8
	maskedStatus   uint8
	msgStatus      uint8
	sbLenWr        uint8
	hostStatus     uint16
	driverStatus   uint16
	resid          int32
	duration       uint32
	info           uint32
}

// send gives the disk one SCSI command and returns its sense data. data, when there is any, is filled by the disk.
func send(f *os.File, cdb, data []byte) ([]byte, error) {
	sense := make([]byte, senseLen)
	h := sgHeader{
		interfaceID: 'S', dxferDirection: dxferNone, cmdLen: uint8(len(cdb)), mxSbLen: senseLen, timeout: timeoutMs,
		cmdp: uintptr(unsafe.Pointer(&cdb[0])), sbp: uintptr(unsafe.Pointer(&sense[0])),
	}
	if len(data) > 0 {
		h.dxferDirection, h.dxferLen, h.dxferp = dxferFromDev, uint32(len(data)), uintptr(unsafe.Pointer(&data[0]))
	}
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), sgIO, uintptr(unsafe.Pointer(&h)))
	runtime.KeepAlive(cdb)
	runtime.KeepAlive(data)
	runtime.KeepAlive(sense)
	if errno != 0 {
		return nil, fmt.Errorf("the system wouldn't send it: %w", errno)
	}
	if h.hostStatus != 0 {
		return nil, fmt.Errorf("it didn't reach the disk (host status %#x)", h.hostStatus)
	}
	return sense, nil
}
