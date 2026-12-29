package main

import (
	"encoding/binary"
	"errors"
	"strings"
)

// ATA commands, by their numbers in the standard (ACS-3).
const (
	cmdStandbyImmediate = 0xE0
	cmdIdle             = 0xE3 // with a count: sets the standby timer
	cmdCheckPowerMode   = 0xE5
	cmdIdentify         = 0xEC

	protoNonData = 3
	protoPIOIn   = 4
	askForStatus = 0x20 // CK_COND: the disk's registers come back in the sense data
	oneBlockIn   = 0x0E // from the disk, length in the count field, in blocks

	secondsPerCount = 5
	maxCount        = 240 // 20 minutes; the standard counts differently above it
)

// passThrough wraps an ATA command so that a USB case hands it on to the disk inside.
func passThrough(command, count, protocol, flags byte) []byte {
	c := make([]byte, 16)
	c[0], c[1], c[2], c[6], c[14] = ataPassThrough, protocol<<1, flags, count, command
	return c
}

// registers finds the disk's own answer in the sense data: the count and the status register.
func registers(sense []byte) (count, status byte, err error) {
	if len(sense) < 22 || sense[0]&0x7f != 0x72 || sense[8] != 0x09 {
		return 0, 0, errors.New("the USB case didn't pass on the disk's answer")
	}
	count, status = sense[13], sense[21]
	if status&0x01 != 0 {
		return count, status, errors.New("the disk refused the command")
	}
	return count, status, nil
}

// powerMode puts CHECK POWER MODE's answer in words, and says whether the disk has stopped.
func powerMode(count byte) (words string, stopped bool) {
	switch count {
	case 0x00:
		return "stopped (standby)", true
	case 0x01:
		return "stopped (standby_y)", true
	case 0x80:
		return "turning (idle)", false
	case 0x81:
		return "turning (idle_a)", false
	case 0x82:
		return "turning, heads parked (idle_b)", false
	case 0x83:
		return "turning slowly, heads parked (idle_c)", false
	case 0xFF:
		return "turning (active or idle)", false
	}
	return "unknown", false
}

// identity is what's of interest here in the 512 bytes of IDENTIFY DEVICE.
type identity struct {
	model, firmware string
	rpm             uint16
	standardTimer   bool // the standby timer counts as the standard says
	apm, apmOn      bool // advanced power management
	apmLevel        byte
}

func parseIdentity(d []byte) identity {
	word := func(i int) uint16 { return binary.LittleEndian.Uint16(d[i*2:]) }
	bit := func(w, b int) bool { return word(w)>>b&1 == 1 }
	text := func(from, to int) string { // two letters to a word, the second one first
		var s []byte
		for i := from; i <= to; i++ {
			s = append(s, d[i*2+1], d[i*2])
		}
		return strings.TrimSpace(strings.TrimRight(string(s), "\x00"))
	}
	return identity{
		model: text(27, 46), firmware: text(23, 26), rpm: word(217), standardTimer: bit(49, 13),
		apm: bit(83, 3), apmOn: bit(86, 3), apmLevel: byte(word(91)),
	}
}
