# How it works

## Why the disk doesn't stop by itself

Most USB hard disks can stop after a while, but something has to tell them to. Android doesn't, and Linux, which it's
built on, doesn't either: the disk's own settings decide. The disk this was made for had its power saving (APM) at
level 128. From that level on, a disk may save power but not stop.

It wasn't being kept awake. The box counted no reads or writes for 22 minutes, and it was still turning.

## What this does about it

A disk has a standby timer of its own. The ATA command `IDLE` with a count sets it: the disk stops after that much
time without use. It starts again by itself when something reads or writes, so apps notice only a short wait.

1. When the box starts, Magisk runs `/data/adb/service.d/disk-sleep.sh`.
2. That starts `keep-timer.sh`, which stays running and calls `set-timer.sh`. This waits until the box is up and the
   drive is mounted, for up to five minutes.
3. It finds which disk the drive is on. The name (`sda`, `sdb`...) can change, so it goes by where the drive is mounted.
4. It runs `spin timer`, writes a line in the log, and ends.

The disk forgets its timer when it loses power, which is why it's set at every start. The same goes for unplugging it
for a moment. So twice a minute `keep-timer.sh` looks at the number Linux gave the USB device (`devnum`), which is another
one each time something is plugged in. When it has changed, it runs `set-timer.sh` again. Looking doesn't reach the disk,
so it can't wake it or keep it awake.

## For apps that want to show it

Each time it looks, `keep-timer.sh` also asks the disk whether it's turning (`spin state`) and leaves the answer in the
system property `debug.disk-sleep.state`, which every app may read, without root:

```
$ getprop debug.disk-sleep.state
asleep 1798575600
```

The first word is `awake`, `asleep`, `gone` (not plugged in) or `unknown`. The number is when it asked, in seconds since
1970: an old one means that the script isn't running any more.

## The tool, `spin`

Android has no `hdparm`, so there's a small program for it, in Go without any libraries. It sends ATA commands through
the USB case with the kernel's `SG_IO` call, wrapped in SCSI ATA PASS-THROUGH (16):

| Command | ATA command | |
|---|---|---|
| `spin state` | `CHECK POWER MODE` (E5h) | doesn't wake the disk, or start its timer over |
| `spin info` | `IDENTIFY DEVICE` (ECh) | model, and what it can do |
| `spin standby` | `STANDBY IMMEDIATE` (E0h) | stops it now |
| `spin timer` | `IDLE` (E3h) | sets the timer; a stopped disk starts turning |

The count for the timer is in steps of 5 seconds. Above 240 (20 minutes) the standard counts differently, so that's the
most `spin` takes.

It opens the disk only to send these. It never reads or writes what's on it.

## Files

| In here | On the box | |
|---|---|---|
| `main.go`, `ata.go`, `sgio.go` | `/data/adb/disk-sleep/spin` | the tool |
| `scripts/set-timer.sh` | `/data/adb/disk-sleep/set-timer.sh` | sets the timer |
| `scripts/keep-timer.sh` | `/data/adb/disk-sleep/keep-timer.sh` | has it set at the start, and after plugging in |
| `scripts/settings.example` | `/data/adb/disk-sleep/settings` | which drive, how long (`install.sh` writes it) |
| | `/data/adb/disk-sleep/log` | the last 50 lines of when it was set |
| | `/data/adb/disk-sleep/pid`, `off` | which `keep-timer.sh` is running; there while the timer is turned off |
| | `/data/adb/service.d/disk-sleep.sh` | runs it at every start (`install.sh` writes it) |
