# android-usb-disk-sleep

Lets a USB hard disk on a rooted Android TV box stop turning when nothing uses it.

Android leaves it to the disk to decide when to stop, and some disks never do. This sets the disk's own sleep timer
each time the box starts, and again when the disk is plugged back in. The disk then stops after 20 minutes without use,
and starts again by itself at the next read or write.

## What you need

- A box with root through [Magisk](https://github.com/topjohnwu/Magisk) and an ARM processor (32 or 64 bit).
- `adb` on your computer, connected to the box as root (`adb root`).
- [Go](https://go.dev/dl/) 1.21 or later on your computer, to build the small tool.
- A USB disk whose case passes commands on to the disk. [Check yours](#will-it-work-with-my-disk) before relying on it.

## Install

```sh
./build.sh
./install.sh 192.168.0.10:5555                 # lists the drives on the box
./install.sh 192.168.0.10:5555 1234-ABCD       # installs it for that drive, 20 minutes
./install.sh 192.168.0.10:5555 1234-ABCD 10    # or another time, from 1 to 20 minutes
```

It should end with a line like `sda: stops after 1200 s without use`.

## Use

As root on the box (`adb shell`):

| To | Run |
|---|---|
| See whether the disk is turning (doesn't wake it) | `/data/adb/disk-sleep/spin state /dev/block/sda` |
| The same, without root (looked at twice a minute) | `getprop debug.disk-sleep.state` |
| Stop it now | `/data/adb/disk-sleep/spin standby /dev/block/sda` |
| Set the timer again now | `sh /data/adb/disk-sleep/set-timer.sh` |
| Turn the timer off until the next start | `sh /data/adb/disk-sleep/set-timer.sh off` |
| See when it was set | `cat /data/adb/disk-sleep/log` |

To change the time for good, edit `MINUTES` in `/data/adb/disk-sleep/settings` and run `set-timer.sh`, or run
`install.sh` again.

## Remove

```sh
./uninstall.sh 192.168.0.10:5555
```

## Will it work with my disk?

Not every USB case passes these commands on. To find out without installing anything, copy the tool for your box
(`arm` or `arm64`) and ask:

```sh
adb push build/arm/spin /data/local/tmp/
adb shell /data/local/tmp/spin info  /dev/block/sda
adb shell /data/local/tmp/spin state /dev/block/sda
```

If both answer sensibly, try `spin standby`, then `spin state`, then open a file on the drive. It's best to do this
while nothing is being written.

It has been tried with one combination so far; [docs/testing.md](docs/testing.md) has the details:

| Box | System | Disk |
|---|---|---|
| Banana Pi M5 | LineageOS 22.2 (Android 15), 32-bit | Seagate Expansion Portable 2 TB (ST2000LM009) |

## Good to know

- The first use after a rest takes a few seconds longer (2.7 s on the disk above).
- Starting and stopping wears a disk a little, so a very short time isn't a good idea.
- A disk that was unplugged has forgotten its timer. It's set again within about a minute of plugging it back in.
- For that, a small script stays running on the box. It looks twice a minute, without waking the disk.
- Anything that uses the disk wakes it: a recording, a backup, someone browsing it over the network.
- It never reads or writes your files.

## More

- [How it works](docs/how-it-works.md)
- [Troubleshooting](docs/troubleshooting.md)
- [What was tested, and what wasn't](docs/testing.md)

## Licence

[MIT](LICENSE)
