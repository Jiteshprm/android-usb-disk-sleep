#!/system/bin/sh
# Keeps the disk's sleep timer set: at the start of the box, and again whenever the drive is plugged back in, since the
# disk forgets it without power. Runs as long as the box does. Twice a minute it looks at the number the box gave the
# USB device, which is another one after each time it's plugged in. That doesn't touch the disk, so it can sleep on.
#
# It also asks the disk whether it's turning, which doesn't wake it, and leaves the answer in the system property
# debug.disk-sleep.state for apps to show: "awake", "asleep", "gone" (not plugged in) or "unknown" (no sensible answer),
# and when it asked, in seconds since 1970.

DIR=$(cd "$(dirname "$0")" && pwd)
EVERY=${EVERY:-30}

# The drive's partition, as in 8:1.
part() { grep " /mnt/media_rw/$DRIVE " /proc/mounts | head -n 1 | sed 's/^[^ ]*:\([0-9]*,[0-9]*\) .*/\1/;s/,/:/'; }

# Which USB device the drive is on now; nothing when it isn't mounted.
usb() {
  part=$(part)
  [ -n "$part" ] && [ -e "/sys/dev/block/$part" ] || return
  d=$(readlink -f "/sys/dev/block/$part")
  while [ -n "$d" ] && [ ! -e "$d/devnum" ]; do d=${d%/*}; done
  [ -n "$d" ] && echo "$(cat "$d/busnum"):$(cat "$d/devnum")"
}

# $1: what usb said.
tell() {
  state=gone
  if [ -n "$1" ]; then
    disk=$(basename "$(dirname "$(readlink -f "/sys/dev/block/$(part)")")")
    case $("$DIR/spin" state "/dev/block/$disk" 2>/dev/null) in
      stopped*) state=asleep;;
      turning*) state=awake;;
      *) state=unknown;;
    esac
  fi
  setprop debug.disk-sleep.state "$state $(date +%s)"
}

# All of it is read before it runs, so replacing this file doesn't trip the one that's running.
keep() {
  echo $$ > "$DIR/pid"
  rm -f "$DIR/off"
  sh "$DIR/set-timer.sh"
  . "$DIR/settings"
  last=$(usb)
  tell "$last"
  while sleep "$EVERY"; do
    # Uninstalled, or another one has taken over.
    [ "$(cat "$DIR/pid" 2>/dev/null)" = $$ ] || exit 0
    . "$DIR/settings"
    now=$(usb)
    tell "$now"
    [ -e "$DIR/off" ] && continue
    [ -n "$now" ] && [ "$now" != "$last" ] || continue
    echo "$(date '+%Y-%m-%d %H:%M:%S') The drive was plugged in again" >> "$DIR/log"
    sh "$DIR/set-timer.sh"
    last=$now
  done
}
keep
exit 0
