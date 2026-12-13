# What the Kobo's and the Kindle's launchers share (review R8, 2026-12-12), sourced by both (reader/kobo/launch.sh,
# reader/kindle/launch.sh) once they are in the reader's folder ($D): the log, the watchdog and the undoing of an update
# that did not reach the library. Each launcher keeps its own restart loop. Shipped beside launch.sh in both packages
# (reader/scripts/package.sh). Not run: sourced (`. "$D"/launch-common.sh`).
#
# The launcher sets before sourcing it:
#   D      the reader's folder, the current directory
#   LOGS   the log files cut_logs keeps short
# and defines, for undo_update, put_back_own: its own file of previous/ put back (the Kobo's launcher.so, the Kindle's
# scriptlet.sh), named by undo_update's argument.

# Each log cut back to its last 500 KB once past 1 MB; rewritten in place, not moved: the loggers appending to them keep
# their file.
cut_logs() {
  for f in $LOGS; do
    [ "$(wc -c < "$f" 2>/dev/null || echo 0)" -gt 1000000 ] && tail -c 500000 "$f" > "$f.cut" && cat "$f.cut" > "$f" \
      && rm "$f.cut"
  done
}
log() { echo "$(date -u '+%Y-%m-%d %H:%M:%S UTC') launch: $*" >> "$D"/logs/reader.log; }

# The watchdog (plan, stage 5): Kobo's own `sickel` pings Nickel and reboots when the pings stop; here the reader's event
# loops write a counter to /tmp/shamsaink-alive every 5 s (device/heartbeat.go; "sleep" while the sleep screen waits).
# (WATCH_EVERY, 10 by default, and the reader's HEARTBEAT_EVERY, 5 s, are for tests on a faster clock: e2e/.)
# A counter that stands still for 20 s (2 looks, 10 s apart: both clocks stop together in a suspend; the longest
# stall seen is 4 s) is a frozen reader:
# SIGQUIT first, so Go writes every goroutine's stack to reader.log (what it was waiting on), then SIGKILL, and the
# launcher's exit path brings the device's interface back. A reader that has not beaten at all in the first minute
# counts too (the file is removed before it starts; it beats within 5 s). A long task in the loop must call Beat
# itself (a big library's first scan: to do).
watch() {
  last=""
  same=0
  while sleep "${WATCH_EVERY:-10}"; do
    [ -e /tmp/shamsaink-nowatch ] && { last=""; same=0; continue; } # for tests: touch it to pause the watchdog
    P=$(pidof shamsaink)
    [ -n "$P" ] || { last=""; same=0; continue; } # no reader (this watcher outlived the launcher): nothing to watch
    cur=$(cat /tmp/shamsaink-alive 2>/dev/null)
    case "$cur" in sleep) last=""; same=0; continue ;; esac
    if [ "$cur" = "$last" ]; then same=$((same + 1)); else same=0; last=$cur; fi
    if [ "$same" -ge 2 ]; then
      log "watchdog: the reader ($P) has not answered for $((${WATCH_EVERY:-10} * 2)) s (counter $cur): its stacks follow, then it is killed"
      kill -QUIT $P 2>/dev/null
      sleep 3
      kill -KILL $P 2>/dev/null
      # a reader that does not die (a thread stuck in the kernel, the screen's driver) never lets the launcher end: reboot
      i=0
      while kill -0 $P 2>/dev/null && [ $i -lt 5 ]; do sleep 1; i=$((i + 1)); done
      if kill -0 $P 2>/dev/null; then
        log "watchdog: the reader ($P) did not die after SIGKILL: rebooting"
        sync
        reboot
      fi
      same=0
    fi
  done
}

# Updates over Wi-Fi (reader/update, docs/DESIGN.md "Updates over Wi-Fi"): the reader installs a new version (its files
# moved in, the ones they replaced in previous/, update/pending written first) and exits with 85; this launch, the old
# version's, starts the new reader on the library. The new one removes update/pending once it shows the library; if it
# ends while pending is still there (it crashed, the watchdog killed it, the power went half way through the install),
# previous/ is put back (and the files the update added removed, update/added) and the old version is started again,
# which says so (update/undone). The new launch.sh is used from the next start on: this one, the old, does the trial.
# $1: the launcher's own file in previous/ (launcher.so, scriptlet.sh), put back by put_back_own, not moved as the rest.
undo_update() {
  v=$(cat update/pending 2>/dev/null)
  [ -f update/added ] && while IFS= read -r f; do [ -n "$f" ] && rm -f "$f"; done < update/added
  [ -d previous ] && (cd previous && find . -type f ! -name "$1") | while IFS= read -r f; do
    mkdir -p "$(dirname "$f")" && mv "previous/$f" "$f"
  done
  [ -f "previous/$1" ] && put_back_own
  # previous/ emptied by the moves back: its folders removed (a file left in it, a move that failed, stays)
  [ -d previous ] && find previous -depth -type d -exec rmdir {} \; 2>/dev/null
  echo "$v" > update/undone
  rm -f update/pending update/added
  sync
  log "update to ${v:-?} undone: it did not reach the library; $(cat VERSION 2>/dev/null) put back"
}
