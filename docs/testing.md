# What was tested, and what wasn't

On 29 December 2026, on a Banana Pi M5 with LineageOS 22.2 (Android 15, kernel 4.9, 32-bit) and Magisk, with a Seagate
Expansion Portable 2 TB (USB 0bc2:209c, disk ST2000LM009-1R9174, 5400 rpm, exFAT).

| Test | Result |
|---|---|
| Left alone before, for 22 minutes without a read or write | Still turning |
| `spin standby` | Stopped within a second, and stayed stopped for the 90 seconds it was watched |
| First read after that | 2.7 s, no errors; the next ones at normal speed |
| Timer at 2 minutes | Stopped after 2 minutes |
| A TV recording started while the disk was stopped | Saved in full, nothing lost at the start |
| Timer at 20 minutes | Stopped after 20 minutes |
| Restart of the box | The start-up script set the timer about 10 seconds after Android was up, and the disk had stopped by itself when looked at 25 minutes later |
| Asking for the state every 20 to 30 seconds meanwhile | Didn't wake it or keep it awake |

`go test ./...` checks the commands and the answers against what this disk really sent.

Not tested:

- whether this disk keeps its timer without power, or while unplugged for a moment;
- 64-bit boxes, other disks and other USB cases.
