#!/bin/sh
# On the Kobo, firmware 5.x/6.x, from ShamsaInk's row in More (reader/kobo/launcher): a book read with Kobo's interface
# (Nickel) stopped, and started again once the book is closed, as KOReader and Plato do (13's NOTES.md, step 3: pausing
# Nickel instead brought its watchdog's reboots, a frozen screen and a power button nobody heard). Bluetooth stays on
# while the reader runs. The first argument: a book to read; without one, the library (books/ and one folder down, by
# source: farsiepub/, rtlbook/, ...), where a book is chosen and the library comes back when it is left.
# For development only: `launch.sh --run DIR/dev/readers/NAME.sh` runs another reader in ShamsaInk's place, Nickel
# stopped and started again the same way: the benchmarks' KOReader (perf/koreader.sh, which puts the script there for
# its run and removes it after; perf/README.md). The script finds Nickel's environment in $NICKEL_ENV and logs to
# logs/other.log.
#
# The logs, in logs/: reader.log (ours and the reader's), and while a book is open, kept on storage for after a crash
# (the Kobo's own system log is in RAM, gone with a reboot; the kernel's is in no log): system.log, kernel.log (its
# warnings and errors only, levels 0 to 4: a crash's, a refused suspend's, not the Wi-Fi driver's chatter), and
# alive.log, the uptime every 2 s for the first 30 s then every minute, each followed by a sync (its last line: when
# the Kobo was last up). Each cut back to its last 500 KB once past 1 MB, on opening and then every minute.
#
# Nickel stopped, and started again as 6.0's /etc/rc.local starts it, with the environment Nickel had (ShamsaOS
# experiment 12, 2026-11-11; 5.x untried, taken as 6.x: both install Kobo.tgz). Firmware 4.x is not supported since
# 2026-11-11 (its launcher, with the workarounds for its Wi-Fi and Bluetooth driver: the tag kobo-fw4).
# docs/devices/kobo/README.md.
D=$(cd "$(dirname "$0")" && pwd)
cd "$D" || exit 1
mkdir -p logs
# the log, the watchdog and an update's undoing, shared with the Kindle's launcher
LOGS="logs/reader.log logs/system.log logs/kernel.log logs/alive.log logs/other.log"
[ -f "$D"/launch-common.sh ] || { echo "$(date -u '+%Y-%m-%d %H:%M:%S UTC') launch: launch-common.sh is missing: not started" >> logs/reader.log; exit 1; }
. "$D"/launch-common.sh
cut_logs
FW=$(cut -d, -f3 /mnt/onboard/.kobo/version 2>/dev/null)
case ${FW%%.*} in
  [5-9] | [1-9][0-9]) ;;
  *) log "firmware ${FW:-unknown}: ShamsaInk needs Kobo firmware 5 or newer; not started"; exit 1 ;;
esac

# Nickel started as 6.0's /etc/rc.local starts it (after nickel-env.sh: the D-Bus session, PulseAudio and
# speech-dispatcher, which stay up while the reader runs): hindenburg, memorylogger, Nickel into multilog, udev-sync.sh,
# in the environment Nickel had (nickel.env, all of it). sickel, fontickel and adobehost run under their own launcher
# loops, started by init. Nickel's old multilog, fontickel and adobehost stopped first: the old multilog holds
# /tmp/nickel-log's lock (its pipe kept open by the other two), so the new one quits and the new Nickel dies writing
# to it (12, step 2, 2026-11-11). None of 4.x's workarounds: 6.0 has no mtkbtd, its Bluetooth did not panic (12, step
# 3), and the Wi-Fi loader each start of Nickel adds sleeps harmlessly (2026-11-11). Nickel does run wmt_loader on each
# start, as 4.x did; on 6.0 its modules are found loaded already and it stops there, no harm (2026-12-23).
# The reader's own settings (read from its environment, mostly by tests: e2e's env steps, devtest): never passed on to
# Nickel, nor kept in nickel.env. Passed on, they stayed in every later Nickel and so in every reader started from the
# row in More: after an e2e run, WAKE_AFTER had ShamsaInk's every sleep woken by the clock after 20 s (2026-11-12).
# Every SHAMSAINK_ name is ours too, listed or not: a new one left out of the list stayed in Nickel and so in every
# reader (2026-12-08: an experiment's SHAMSAINK_GREY=1 drew every later colour page grey).
OURS="WAKE_AFTER SHAMSAINK_DEV SHAMSAINK_DIR SHAMSAINK_CLOCK SHAMSAINK_RECORD SHAMSAINK_SIM HEARTBEAT HEARTBEAT_EVERY
WATCH_EVERY MARK_LOG FONT_SIZE LINE_HEIGHT MARGIN LEAD_MS TOUCH KOBO_VERSION RESTORE_SCREEN"
# The light as it is, into Kobo's settings before Nickel starts again, so Nickel comes back at the level and warmth the
# reader had: it sets its own from [PowerOptions] (FrontLightLevel 0 to 100; ColorSetting in kelvin, its slider going
# down to the chip's 0 to 10 steps as (K - 1500) / 490, 1500 the warmest), the warmth at once and the level ~15 s on,
# so a change made in ShamsaInk was undone (measured 2026-11-12, firmware 6). Each line replaced, or added under
# [PowerOptions]; nothing done without the file, the section or the light's files.
keep_light() {
  conf="/mnt/onboard/.kobo/Kobo/Kobo eReader.conf"
  level=$(cat /sys/class/backlight/mxc_msp430.0/actual_brightness 2>/dev/null)
  chip=$(cat /sys/class/backlight/lm3630a_led/color 2>/dev/null)
  [ -f "$conf" ] && [ -n "$level" ] && [ -n "$chip" ] && grep -q '^\[PowerOptions\]' "$conf" || return 0
  kelvin=$((1500 + 490 * chip))
  awk -v level="$level" -v kelvin="$kelvin" '
    function put() { if (!l) print "FrontLightLevel=" level; if (!k) print "ColorSetting=" kelvin; l = k = 1 }
    /^\[/ { if (in_power) put(); in_power = ($0 == "[PowerOptions]") }
    in_power && /^FrontLightLevel=/ { print "FrontLightLevel=" level; l = 1; next }
    in_power && /^ColorSetting=/ { print "ColorSetting=" kelvin; k = 1; next }
    in_power && /^$/ { put() }
    { print }
    END { if (in_power) put() }' "$conf" > /tmp/shamsaink-kobo.conf &&
    cat /tmp/shamsaink-kobo.conf > "$conf" && rm -f /tmp/shamsaink-kobo.conf &&
    log "light kept for Nickel: level $level, warmth $chip ($kelvin K)"
}
# Bluetooth's daemon (BlueZ's bluetoothd, started at boot by /etc/init.d/bluetooth) started again if it is gone: Nickel,
# with Bluetooth on in its settings, asks it for its devices as it starts, and without it aborts ("bt.fatal: Could not
# retrieve bluez objects", in BluetoothManager::initializeBlueZObjectManager); Kobo's crash handler then restarts the
# Kobo. bluetoothd had crashed when the chip's Bluetooth was switched off under connected headphones (2026-12-23,
# reproduced; docs/devices/kobo/README.md).
bluetooth_alive() {
  [ -x /etc/init.d/bluetooth ] && ! pidof bluetoothd > /dev/null || return 0
  /etc/init.d/bluetooth start > /dev/null 2>&1
  i=0
  while ! pidof bluetoothd > /dev/null && [ $i -lt 12 ]; do usleep 250000; i=$((i + 1)); done
  if pidof bluetoothd > /dev/null; then log "bluetoothd was not running: started again"
  else log "bluetoothd was not running and did not start"; fi
}
start_nickel() {
  rm -f /mnt/onboard/.kobo/sickel_frozen
  keep_light
  udev_unstick
  killall -q -TERM multilog fontickel adobehost
  i=0
  while pidof multilog > /dev/null && [ $i -lt 12 ]; do usleep 250000; i=$((i + 1)); done
  sync
  (
    cd / || exit 1
    # the reader's own settings, given to this launch by a test (WAKE_AFTER, SHAMSAINK_DEV=0, ...), not passed on
    unset $OURS $(env | sed -n 's/^\(SHAMSAINK_[A-Za-z0-9_]*\)=.*/\1/p')
    while IFS= read -r line; do export "$line"; done < "$D"/nickel.env
    /usr/local/Kobo/hindenburg &
    /usr/local/Kobo/memorylogger &
    (/usr/local/Kobo/nickel -platform kobo 2>&1 | multilog t /tmp/nickel-log s32768 n2) &
    /usr/libexec/nickel/udev-sync.sh &
  ) > /dev/null 2>&1
  log "Nickel started again (firmware $FW)"
  nickel_back &
}
# The hardware's events (USB plugged, charger, battery) reach Nickel through a pipe, /run/kobo/udev/fifo,
# written by Kobo's udev scripts (/usr/libexec/nickel/udev-common.sh) under a lock, each event also kept as the
# hardware's last state there and not sent again. With Nickel stopped the pipe has no reader: the next event's writer
# waits on it for good, holding the lock; the new Nickel makes a fresh pipe, so every event after fails ("Cannot obtain
# lock") and is lost: no Connect when USB is plugged in (2026-11-11). So the pipe goes as soon as Nickel has stopped
# (the scripts then keep events in a backlog, as at boot, and udev-sync.sh hands it to the new Nickel once its pipe is
# there), and a writer stuck on the old pipe all the same (one already waiting as Nickel stopped) is ended before
# Nickel starts again, freeing the lock.
udev_unstick() {
  rm -f /run/kobo/udev/fifo
  for p in /proc/[0-9]*; do
    case "$(tr '\0' ' ' < "$p"/cmdline 2>/dev/null)" in
      *"/usr/libexec/nickel/udev-sync.sh"*) ;;
      *"/usr/libexec/nickel/udev-"*) kill "${p#/proc/}" 2>/dev/null && log "udev writer ${p#/proc/} stuck on Nickel's old pipe: ended" ;;
    esac
  done
}
# Nickel not running 30 s after its start, the Kobo is rebooted (no home screen otherwise, and no way out but
# the power button). Only by the newest launch: ShamsaInk opened again within those 30 s stops the Nickel this one
# started (12, step 3, 2026-11-11: that rebooted mid-reading).
nickel_back() {
  sleep 30
  [ "$(cat /tmp/shamsaink-launch 2>/dev/null)" = "$ME" ] || return 0
  pidof shamsaink > /dev/null && return 0
  pidof nickel > /dev/null && return 0
  log "Nickel is not running 30 s after its start: rebooting"
  sync
  reboot
}
RUN=
if [ "$1" = --run ]; then
  case "$2" in
    "$D"/dev/readers/*.sh) [ -f "$2" ] && RUN=$2 ;;
  esac
  [ -n "$RUN" ] || { log "--run: no script $2 in dev/readers: not started"; exit 1; }
  shift 2
fi
if [ "$1" = nickel ]; then
  pidof nickel > /dev/null && { echo "Nickel is running"; exit 1; }
  start_nickel
  exit 0
fi

# One launch at a time: a tap on the row in More can arrive twice (2026-11-14, two "tapped" in the same second): two
# launches 0.2 s apart started two readers, the second failed on the grabbed touch screen ("device or resource busy")
# and started Nickel again under the first, two Nickels, and the Kobo rebooted. mkdir is atomic; a lock whose launch is
# gone (killed; /tmp goes with a reboot) is taken over. Its pid read again after a moment when not written yet (the
# other launch between its mkdir and its echo), and taken as a launch only if that process is still a launch.sh (a pid
# reused by something else must not keep ShamsaInk from starting until a reboot).
LOCK=/tmp/shamsaink-launch.lock
if ! mkdir "$LOCK" 2>/dev/null; then
  O=$(cat "$LOCK"/pid 2>/dev/null)
  [ -n "$O" ] || { usleep 200000; O=$(cat "$LOCK"/pid 2>/dev/null); }
  if [ -n "$O" ] && tr '\0' ' ' < /proc/"$O"/cmdline 2>/dev/null | grep -q 'launch\.sh'; then
    log "already started (launch $O): this start ignored"
    exit 0
  fi
  rm -rf "$LOCK"
  mkdir "$LOCK" || exit 1
fi
echo $$ > "$LOCK"/pid
unlock() { rm -rf "$LOCK"; }
trap unlock EXIT
# on storage at once, so a crash in the first seconds still shows the launcher started
log "started, firmware $FW, uptime $(cut -d' ' -f1 /proc/uptime) s"
sync
N=$(pidof nickel)
[ -n "$N" ] || { log "Nickel is not running (another reader in front?): not started"; exit 1; }
# this launch, the newest (nickel_back); written only once Nickel was found: a launch refused for want of Nickel must
# not cancel the last one's nickel_back (2026-12-23: it did, and the Kobo stayed with neither Nickel nor a reboot)
ME="$$-$(cut -d' ' -f1 /proc/uptime)"
echo "$ME" > /tmp/shamsaink-launch
# A Nickel still starting is left to reach its home screen first (20 s at most): stopped half-started, the next one
# failed to start, and nickel_back rebooted the Kobo (2026-11-12, a test reopening the reader 7 s after closing it, two
# Nickel processes still starting). Its home screen is the launcher's "Home reached" after its last "loaded in Nickel".
home() { [ -f logs/launcher.log ] || return 0; awk '/loaded in Nickel/ { l = NR } /Home reached/ { h = NR } END { exit !(l && h > l) }' logs/launcher.log 2>/dev/null; }
i=0
while ! home && [ $i -lt 80 ]; do usleep 250000; i=$((i + 1)); done
[ $i -gt 0 ] && log "Nickel still starting: waited $((i * 250)) ms for its home screen"
N=$(pidof nickel)
BOOK=$1
[ -z "$BOOK" ] || [ -f "$BOOK" ] || { log "no book $BOOK"; exit 1; }
# all of Nickel's environment, to start it again with (rc.local's, from nickel-env.sh); the reader is given what it
# needs of it: the session bus, the Wi-Fi interface and module, the platform
# Read from one Nickel: pidof can give two (firmware 6.1, a second process for a moment as it starts), and "/proc/A B"
# is no file: nickel.env came out empty and the next Nickel, with no LD_LIBRARY_PATH, could not load libnickel and
# never started (2026-12-23). Kept only when whole (nickel-env.sh always sets LD_LIBRARY_PATH); else the last good one.
for p in $N; do
  tr '\0' '\n' < /proc/"$p"/environ 2>/dev/null | grep -v -E "^(_|SHLVL|PWD|SHAMSAINK_[A-Za-z0-9_]*|$(echo $OURS | tr ' ' '|'))=" > nickel.env.new
  grep -q '^LD_LIBRARY_PATH=' nickel.env.new && break
done
if grep -q '^LD_LIBRARY_PATH=' nickel.env.new; then mv nickel.env.new nickel.env
else rm -f nickel.env.new; log "Nickel's environment not read (Nickel $N): the last one kept"; fi
for v in DBUS_SESSION_BUS_ADDRESS INTERFACE WIFI_MODULE PLATFORM PRODUCT; do
  line=$(grep "^$v=" nickel.env) && export "$line"
done
# Nickel's More tab let close first
sleep 0.5
sync
# Nickel and the rest of rc.local's tail, and its watchdog (sickel, under its own launcher loop, comes back by itself);
# fontickel and adobehost go when Nickel starts again (start_nickel). Nickel's helpers too, as KOReader's
# platform/kobo/koreader.sh stops them with Nickel: its web view's QtWebEngineProcess (the two zygotes, ~15 MB, were
# left to init by every Nickel stopped: three pairs after two sessions, 2026-11-20), the PDF reader's foxitpdf and
# iink (handwriting); each new Nickel starts its own
killall -q -TERM nickel sickel hindenburg memorylogger QtWebEngineProcess foxitpdf iink
i=0
while pidof nickel > /dev/null && [ $i -lt 20 ]; do usleep 250000; i=$((i + 1)); done
pidof nickel > /dev/null && log "Nickel still running after 5 s"
# udev would wait on Nickel's pipe with nobody reading it
udev_unstick
if [ -n "$RUN" ]; then
  log "Nickel ($N) stopped in $((i * 250)) ms; running $(basename "$RUN" .sh)"
else
  log "Nickel ($N) stopped in $((i * 250)) ms; ${BOOK:+reading $BOOK}${BOOK:-the library}"
fi

echo "== $(date -u '+%Y-%m-%d %H:%M:%S UTC') uptime $(cut -d' ' -f1 /proc/uptime) s" | tee -a logs/system.log \
  logs/kernel.log >> logs/alive.log
logread -f >> logs/system.log 2>&1 &
L1=$!
awk '/^<[0-4]>/ { print; fflush() }' /proc/kmsg >> logs/kernel.log 2>&1 &
L2=$!
# every 2 s for the first 30 s (a crash on opening, 2026-10-30, left nothing), then every minute, the logs cut too
(i=0; while sleep $([ $i -lt 15 ] && echo 2 || echo 60); do
  i=$((i + 1)); echo "$(date -u '+%H:%M:%S') up $(cut -d' ' -f1 /proc/uptime) s" >> logs/alive.log
  [ $i -gt 15 ] && cut_logs
  sync
done) &
L3=$!
# Nickel started again however the reader ends, Bluetooth's daemon running again first if it is gone (bluetooth_alive);
# the logs kept 60 s into Nickel's start, so a crash of it is there (Kobo's crash handler, hindenburg, writes its report
# to the system log, then restarts the Kobo: 2026-12-23).
leave() {
  kill "$L3" "$L4" 2>/dev/null
  bluetooth_alive
  start_nickel
  (sleep 60; kill "$L1" "$L2" 2>/dev/null) &
  unlock
}
trap leave EXIT
trap 'exit 1' HUP INT TERM
# The watchdog: watch, in launch-common.sh
rm -f /tmp/shamsaink-alive
watch &
L4=$!
# Updates over Wi-Fi: undo_update, in launch-common.sh; the launcher's library put back by Nickel's next start
put_back_own() {
  L=/usr/local/Kobo/imageformats/libshamsaink-launcher.so
  cat previous/launcher.so > $L.new && chmod 755 $L.new && mv $L.new $L && rm previous/launcher.so
}
# another reader (development only): run once, Nickel started again on its exit (leave); the watchdog idle (no shamsaink)
if [ -n "$RUN" ]; then
  echo "== $(date -u '+%Y-%m-%d %H:%M:%S UTC') $RUN" >> logs/other.log
  NICKEL_ENV="$D"/nickel.env sh "$RUN" >> logs/other.log 2>&1
  log "$(basename "$RUN" .sh) exited ($?)"
  exit 0
fi
# An update cut short before this start (the power lost while it was moved in, or during the new version's trial),
# undone first: a finished update restarts the reader within one launch, so update/pending found at the start is one
# that never reached the library (review R7).
[ -f update/pending ] && undo_update launcher.so
ARG=${BOOK:--library}
while :; do
  ./shamsaink "$ARG" fonts >> logs/reader.log 2>&1
  code=$?
  log "reader exited ($code)"
  if [ $code = 85 ] && [ -f update/pending ]; then
    log "update installed: starting $(cat VERSION 2>/dev/null)"
    ARG=-library
    rm -f /tmp/shamsaink-alive
    continue
  fi
  [ -f update/pending ] || break
  undo_update launcher.so
  ARG=-library
  rm -f /tmp/shamsaink-alive
done
