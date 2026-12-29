# Troubleshooting

**`the USB case didn't pass on the disk's answer`, or `it didn't reach the disk`**
The case doesn't pass ATA commands on, so this can't work with it. Another case or dock might.

**`the disk refused the command`**
The disk doesn't know this command. `spin info` shows what it can do.

**The timer is set, but the disk doesn't stop**
Something is using it. Run this twice, a minute apart, as root on the box. If the numbers change, it's in use:

```sh
grep " sda " /proc/diskstats
```

Common reasons are a recording, a backup, a file share that's being browsed, or an app that keeps a buffer on the drive.

**The disk doesn't stop, although nothing uses it**
The timer may be gone, for example because the drive lost its connection. See when it was last set with
`cat /data/adb/disk-sleep/log`, and when the drive last came back with `dmesg -T | grep "USB device"`. If it drops off
without anyone touching it, look at the cable and the power supply.

**`The drive ... isn't there` in the log**
It wasn't mounted within five minutes of the start, or it has another name now, for example after formatting. Look with
`ls /mnt/media_rw`, then correct `DRIVE` in `/data/adb/disk-sleep/settings`.

**There's no new line in the log after a restart**
Magisk didn't run it. Check that `/data/adb/service.d/disk-sleep.sh` is there and can be run (`chmod 755`), and that
Magisk still works, for example after a system update.

**The first seconds of something are missing or it says it can't open**
The disk needs a few seconds to start. Try once more. If it happens often, turn the timer off or uninstall it.

**`adb isn't root on the box`**
Turn on root for adb in the box's developer options, then `adb root`.
