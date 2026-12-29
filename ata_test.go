package main

import (
	"encoding/binary"
	"testing"
	"unsafe"
)

// What a Seagate ST2000LM009 in its USB case really answered.
var (
	turning = []byte{0x72, 0, 0, 0x1d, 0, 0, 0, 0x0e, 0x09, 0x0c, 0, 0, 0, 0xff, 0, 0x82, 0, 0, 0, 0, 0x40, 0x50}
	stopped = []byte{0x72, 0, 0, 0x1d, 0, 0, 0, 0x0e, 0x09, 0x0c, 0, 0, 0, 0x00, 0, 0x00, 0, 0, 0, 0, 0x00, 0x50}
)

func TestRegisters(t *testing.T) {
	for _, c := range []struct {
		sense   []byte
		stopped bool
	}{{turning, false}, {stopped, true}} {
		count, _, err := registers(c.sense)
		if err != nil {
			t.Fatal(err)
		}
		if words, is := powerMode(count); is != c.stopped || words == "unknown" {
			t.Errorf("%#x: %q, stopped %v", count, words, is)
		}
	}
	refused := append([]byte{}, turning...)
	refused[21] = 0x51
	if _, _, err := registers(refused); err == nil {
		t.Error("an error from the disk went unnoticed")
	}
	// A case that answers for itself, and one that says nothing.
	if _, _, err := registers([]byte{0x70, 0, 5, 0, 0, 0, 0, 10, 0, 0, 0, 0, 0x20, 0, 0, 0, 0, 0, 0, 0, 0, 0}); err == nil {
		t.Error("took the case's answer for the disk's")
	}
	if _, _, err := registers(make([]byte, 64)); err == nil {
		t.Error("took silence for an answer")
	}
}

func TestPassThrough(t *testing.T) {
	c := passThrough(cmdIdle, 240, protoNonData, askForStatus)
	want := [16]byte{0x85, 0x06, 0x20, 0, 0, 0, 0xF0, 0, 0, 0, 0, 0, 0, 0, 0xE3, 0}
	if len(c) != 16 || [16]byte(c) != want {
		t.Errorf("% x", c)
	}
}

func TestIdentity(t *testing.T) {
	d := make([]byte, 512)
	set := func(w int, v uint16) { binary.LittleEndian.PutUint16(d[w*2:], v) }
	name := "ST2000LM009-1R9174                      "
	for i := 0; i < 20; i++ {
		set(27+i, uint16(name[i*2])<<8|uint16(name[i*2+1]))
	}
	set(217, 5400)
	set(49, 1<<13)
	set(83, 1<<3)
	set(86, 1<<3)
	set(91, 0x4080)
	got := parseIdentity(d)
	if got.model != "ST2000LM009-1R9174" || got.rpm != 5400 || !got.standardTimer || !got.apm || !got.apmOn || got.apmLevel != 128 {
		t.Errorf("%+v", got)
	}
}

func TestHeaderLayout(t *testing.T) {
	// sizeof(struct sg_io_hdr): 64 on 32 bit, 88 on 64 bit.
	want := uintptr(88)
	if unsafe.Sizeof(uintptr(0)) == 4 {
		want = 64
	}
	if got := unsafe.Sizeof(sgHeader{}); got != want {
		t.Errorf("%d bytes, not %d", got, want)
	}
}

func TestArguments(t *testing.T) {
	for _, c := range [][]string{{"nonsense"}, {"timer"}, {"timer", "241"}, {"timer", "-1"}, {"timer", "x"}, {"state", "more"}} {
		if err := run(c[0], "/dev/null", c[1:]); err == nil {
			t.Errorf("%v was accepted", c)
		}
	}
}
