// Command spin asks a USB hard disk whether it's turning, stops it, or sets the disk's own sleep timer.
package main

import (
	"fmt"
	"os"
	"strconv"
	"syscall"
)

const usage = `usage: spin state   <disk>            is it turning? (doesn't wake it)
       spin info    <disk>            what it is, and what it can do
       spin standby <disk>            stop it now; the next use starts it again
       spin timer   <disk> <count>    stop by itself after count x 5 seconds without use
                                      (0: never, 240: 20 minutes, the most)

<disk> is the whole disk, for example /dev/block/sda. Needs root.`

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2], os.Args[3:]); err != nil {
		fmt.Fprintln(os.Stderr, "spin:", err)
		os.Exit(1)
	}
}

func run(what, disk string, rest []string) error {
	var count int
	switch what {
	case "state", "info", "standby":
		if len(rest) != 0 {
			return fmt.Errorf("%s takes only the disk", what)
		}
	case "timer":
		var err error
		if len(rest) != 1 {
			return fmt.Errorf("timer needs a count from 0 to %d", maxCount)
		}
		if count, err = strconv.Atoi(rest[0]); err != nil || count < 0 || count > maxCount {
			return fmt.Errorf("%q isn't a count from 0 to %d", rest[0], maxCount)
		}
	default:
		return fmt.Errorf("unknown command %q\n%s", what, usage)
	}

	// Only for sending commands: nothing on the disk is read or written.
	f, err := os.OpenFile(disk, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()

	ask := func(command, count byte) (byte, error) {
		sense, err := send(f, passThrough(command, count, protoNonData, askForStatus), nil)
		if err != nil {
			return 0, err
		}
		answer, _, err := registers(sense)
		return answer, err
	}

	switch what {
	case "state":
		answer, err := ask(cmdCheckPowerMode, 0)
		if err != nil {
			return err
		}
		words, _ := powerMode(answer)
		fmt.Println(words)
	case "standby":
		if _, err := ask(cmdStandbyImmediate, 0); err != nil {
			return err
		}
		fmt.Println("stopped")
	case "timer":
		if _, err := ask(cmdIdle, byte(count)); err != nil {
			return err
		}
		if count == 0 {
			fmt.Println("timer off")
		} else {
			fmt.Printf("stops after %d s without use\n", count*secondsPerCount)
		}
	case "info":
		d := make([]byte, 512)
		if _, err := send(f, passThrough(cmdIdentify, 1, protoPIOIn, oneBlockIn), d); err != nil {
			return err
		}
		id := parseIdentity(d)
		if id.model == "" {
			return fmt.Errorf("the disk didn't say what it is: its USB case may not pass commands on")
		}
		fmt.Printf("model:          %s (firmware %s)\n", id.model, id.firmware)
		switch {
		case id.rpm == 1:
			fmt.Println("turns:          no, it's an SSD")
		case id.rpm > 1:
			fmt.Printf("turns:          %d a minute\n", id.rpm)
		}
		fmt.Printf("standard timer: %s\n", yes(id.standardTimer))
		switch {
		case !id.apm:
			fmt.Println("power saving:   no levels (APM)")
		case !id.apmOn:
			fmt.Println("power saving:   APM is off")
		case id.apmLevel >= 128:
			fmt.Printf("power saving:   APM level %d (from 128 on, it doesn't stop by itself without a timer)\n", id.apmLevel)
		default:
			fmt.Printf("power saving:   APM level %d (may stop by itself)\n", id.apmLevel)
		}
	}
	return nil
}

func yes(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
