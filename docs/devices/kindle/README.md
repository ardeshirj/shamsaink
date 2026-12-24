# Kindle Paperwhite 11th gen

MediaTek MT8113 (two Cortex-A53 cores at up to 1 GHz under a 32-bit kernel), 485 MB, 1236 × 1648 at 300 ppi,
firmware 5.19.2, jailbroken (KOReader removed 2026-11-12). Reached with `ssh kindle`: our development SSH server,
switched on in the reader's Developer panel (`reader/kindle/dev/ssh.sh`, `make kindle-dev-ssh`). Set up as in
`setup.md`, installed as in `../install.md`; experiments 09 to 12. It sleeps after a few minutes untouched, taking Wi-Fi
and SSH with it (the reader open keeps it awake while it is touched, as any reading does): `make kindle-status`,
`kindle-wait` once woken by hand.
In the releases beside the Kobo since 2026-11-07, read-along on it after (plan, stage 9).

## The launcher (2026-11-06)
The jailbreak (WinterBreak with the Kindle Modding Community's tools, `/var/local/kmc`) lists a `.sh` file in
`documents/` as a book and runs it when opened (a "scriptlet"; KOReader starts the same way, through `kpm`, KMC's package
manager). Ours, `documents/ShamsaInk.sh` (`reader/kindle/ShamsaInk.sh`, its cover `cover.png` put in by
`scriptlet.sh`), runs `/mnt/us/shamsaink/launch.sh` (`reader/kindle/launch.sh`), which pauses Amazon's framework as
KOReader does by default (the status bar off, `awesome` and `volumd` stopped; and the status bar's own program,
`JunoStatusBarDriver`, below), runs the reader on the library, and
resumes it all when the reader ends. KUAL is not needed (not installed here). `make kindle-reader-install` puts it all
in place: the reader, `launch.sh`, the fonts, the scriptlet (and removes KOReader's plugin, the host until 2026-11-07).

```
/mnt/us/documents/ShamsaInk.sh        the scriptlet: ShamsaInk in the Kindle's library, with its cover
/mnt/us/shamsaink/                    shamsaink (the reader), launch.sh, fonts/, getting-started.epub (the guide, copied
                                      into books/ on the first start), books/ (by source), cache/, places/,
                                      highlights/, settings.json, logs/reader.log (the launcher's and the reader's)
```

Sleep stays `powerd`'s: the reader shows its sleep screen on `goingToScreenSaver` and puts the page back on
`outOfScreenSaver` (`reader/device/kindle.go`; tried: sleep screen in 1.3 s, the page back 0.8 s after waking). When:
the reader's "Sleep after" (5 to 60 minutes), set as powerd's `screenSaverTimeout` while it runs, the Kindle's own (600 s)
put back by the launcher on leaving (2026-11-07). The light
and its warmth are `powerd`'s `flIntensity` (0 to 24) and `currentAmberLevel` (0 to 24), behind the reader's Light panel.
SSH while reading: our Dropbear (port 2222) runs from RAM (`/var/tmp`) and keeps running when the reader ends; it opens
port 2222 in the Kindle's firewall (INPUT's policy is DROP) while it runs. A restart stops it (2026-11-12).

## Limits and bugs
**Amazon's framework cannot be stopped under us** (2026-11-06).
- What: with it stopped (`stop lab126_gui`, 178 MB more free), `powerd` takes the Kindle for still booting ("Splash
  screen is on. Ignoring power button", after failing to read `com.lab126.kaf frameworkStarted`): the power button
  does nothing, and the Kindle never sleeps. Started again, the framework takes 52 s to say it is up.
- What we do: the launcher pauses it instead, as KOReader does by default (180 MB free with it paused and KOReader not
  running).

**The window manager answers nothing while paused.**
- What: `lipc` to `com.lab126.winmgr` (that is `awesome`, which the launcher stops) waits 10 s and fails.
- What we do: the launcher asks it what it needs (`epdcMode`) before pausing it, and passes the answer on.

**The status bar is a program of its own, which `pillow` does not turn off** (2026-11-06).
- What: on firmware 5.19 the bar at the top (the time, the battery, Wi-Fi) is `/app/bin/JunoStatusBarDriver`
  (`/etc/upstart/statusbar.conf`, when `isKPPChromeEnabled=true`), an X window 1236×101 at the top. Turning `pillow`
  off and stopping `awesome` leave it running: each minute it repainted its clock (24-hour, as the Kindle is set) over
  the top-left of our header.
- What we do: the launcher pauses it with `awesome` and `volumd` (`killall -STOP`) and resumes it on leaving.
  Paused, upstart does not restart it (it restarts it only when it exits). Tried: the header clean over minutes, a
  sleep and wake as fast as before (858 ms back), and the bar running again once the reader has left.
- KOReader (its `koreader.sh`, v2026.07.1) leaves it running: it pauses `awesome`, which is what puts Amazon's clock on
  the ink, and redraws from its own copy of the screen. We cannot leave it: the reader puts back the screen's memory
  after a sleep and on leaving (`Screen.Save`), and the bar's clock painted there would come back with it. KOReader
  once shrank the bar's window (5.7.2 to 5.12.3) and dropped that because it froze Amazon's interface on exit
  (koreader/koreader#6117): if leaving ever hangs, this pause is the first suspect; the other way is to redraw after a
  sleep from our own image instead of the screen's memory, and not pause it.

**The Kindle's own Dark Mode inverts every pixel, ours too.**
- What: it sets the window manager's `epdcMode` to `Y8INV`, and the screen's driver inverts whatever is drawn.
- What we do: the reader draws its greys the other way when it is on (`KINDLE_EPDC` from the launcher), so its own
  dark mode looks the same either way; the two stay separate, and Amazon's setting is never changed. Each row of greys
  is inverted in the reader's own memory and then copied in: inverting it in the framebuffer read it back, uncached
  memory, ~500 ms a page turn (experiment 17, 2026-11-21).
- **Where the Kindle differs (2026-11-21):** until dark mode is chosen in ShamsaInk's Light panel, the reader starts
  in the Kindle's own mode, read at each start: dark when Amazon's Dark Mode is on. Once chosen, the choice is kept.
  The Kobo has no dark mode outside its books, so there the reader starts light until chosen.

**Each `lipc-get-prop` or `lipc-set-prop` costs 35 to 40 ms.**
- What we do: the light is read from `powerd` once and kept in the reader; a tap changes the copy at once and the
  change goes to `powerd` in the background.

**The touch screen, grabbed, hides our touches from `powerd`,** which would sleep the Kindle in the middle of a book
after its timeout. What we do: on a touch, at most every 30 s, the reader sets `touchScreenSaverTimeout` (as KOReader
does), which restarts `powerd`'s count.

**The touch screen stays dead 1.44 s after a wake** (2026-12-07).
- What: `deviced` locks the touch screen for the screensaver and unlocks it once `powerd` is out of it; the unlock
  restarts the touch chip, whose driver waits a fixed 1001 ms for its firmware (`_pt_wait_for_fw_exit_boot_mode` in the
  kernel's log). 1.44 s from `outOfScreenSaver` to `deviced`'s "Lock state is set to : 0", on both wakes timed. The
  driver's `sleep_status` reads `on` as the unlock starts, 1.3 s too soon, so it cannot say when touch is back. The
  Kobo has no such lock: we suspend it ourselves.
- What we do: the white flash at once, the page held so its refresh ends as touch comes back (`kindleDoze`, a fixed
  1.45 s); before, the page was back 0.6 s before it answered a tap.

**Plugged into a computer, the power button goes dead** (2026-12-07).
- What: the computer takes the drive (`hal`'s `usbConfigured`: a computer only, not a charger) and powerd goes into
  drive mode (`USBMounted`), ignoring every press ("Drive mode on. Ignoring power button") until the drive is ejected,
  as under Kindle's own software, which hands its storage over and shows its USB screen. With `volumd` paused by the
  launcher the storage is never handed over, so nothing could be ejected and the button stayed dead until the cable
  came out. Plugging in also wakes a sleeping Kindle. powerd passes `usbConfigured` on only after asking the paused
  `volumd` (10 s), and not always: `hal`'s own is the one to hear. A cable already in when the reader starts sends none.
- What we do: on `hal`'s `usbConfigured` the reader leaves (the book's place kept, as ×), the launcher resumes
  `volumd`, and the Kindle's own USB screen comes up; eject, and ShamsaInk is opened again as usual. As Kindle's own
  software does; the Kobo instead keeps reading and offers its drive after ShamsaInk is left (Nickel stopped under us
  hands nothing over), the difference forced by powerd's drive mode.

**A program replaced on `/mnt/us` while it runs dies of SIGBUS** (FUSE; 2026-11-06, an install over an open reader).
What we do: `make kindle-reader-install` stops an open reader first.
**Bluetooth headphones dropped after 20 minutes.**
- What: the Bluetooth service (`acsbtfd`) disconnects headphones `btfd.btpowersave.timeout` seconds (1200) after
  they connect unless Amazon's player manager is playing; our sound through `mplay` does not count, and the player
  manager plays only Audible and its speech voice.
- What we do: nothing yet. Turning the timeout off reaches the service only when it restarts, and a reader should not
  quietly change a Kindle setting. With Amazon's software running, the only workaround: reconnect on purpose at a
  paragraph break shortly before 20 minutes (the timer counts from the connection), narration and the word clock paused
  a few seconds, and the same reconnect after an unexpected drop; a reconnect's time and whether every pair of
  headphones comes back still to measure. Removed altogether by our own Bluetooth stack with Amazon's stopped (ShamsaOS
  experiments 08–10: 40 minutes of narration, no drop); the route and its size in `docs/ROADMAP.md`, stage 9
  (2026-11-19).
- Found: experiment 12 (`experiments/12-sound/NOTES.md`).

**No sound yet: no headphones on the bar, Listen a notice** (2026-11-08).
- What: the reader has no player for the Kindle's sound yet (Amazon's `mplay`, experiment 12, to build), so the bar
  has no headphones and no Sound panel (`hasPhones`, `reader/device/headphones.go`), and Listen in a narrated book
  shows a notice instead of playing (`CanPlay`, `reader/device/device.go`). The Kobo has both.
- What we do: read-along on the Kindle comes after the Kobo's (plan, stage 9); the headphones and Listen with it.
- So no Listening screen either (2026-12-12, `reader/design/spec/screens/listening.yaml`): it shows only while a book
  is read aloud, so the power button sleeps the Kindle as before. It comes with the Kindle's sound.

**`mplay` cannot play from a pipe.**
- What: fed a named pipe, it exits normally and nothing is heard.
- What we do: each part of the narration decoded to a raw file in RAM, one `mplay` each (`reader/booknarration.go`).
- Found: experiment 12.

**`/mnt/us` is slow (FUSE).**
- What: books and the program live there; reading the 13 MB program page by page costs ~640 ms of a cold start.
- What we do: the library and every book read from it in one process (the launcher's), so it is paid once, on opening
  ShamsaInk (until 2026-11-07, KOReader's plugin kept the reader running between books, `-serve`).
- Found: experiment 09 (`experiments/09-kindle/NOTES.md`, step 4).

## Findings log
Newest last; each a dated entry. The bugs above are the settled ones.

- 2026-11-06, measured: **the library is 0.46 s from a book, 0.7 s behind the opening screen on a start.** The opening
  screen's minimum made 1 s (it was 2: 2.8 s to the library, now ~1.8); the same minimum on the Kobo.
- 2026-11-07, found by the first end-to-end run here: **a tap could land at 0,0 after the reader moved between the library
  and a book.** Each opens the touch screen afresh, and the kernel sends a coordinate only when it changes: a tap at
  the same x or y as the last one before (in a Farsi book the back arrow is where the library's menu is) arrived
  without it, read as 0. The reader now asks the kernel where the finger last was when it opens the touch screen
  (`EVIOCGMTSLOTS`, `reader/device/touch.go`). The same code on the Kobo; seen here first.
- 2026-11-07: **after a crash, the watchdog or a kill, the reader's page stayed in the status bar's strip.** Resuming
  Amazon's framework redraws nothing: its programs, paused and resumed (`SIGSTOP`, `SIGCONT`), take the screen for what
  they last drew. The home screen, asked for, redrew its own part; the status bar only its clock. A normal Leave was
  fine (the reader puts back the screen it found). Now the launcher keeps a copy of the visible screen in `/var/tmp`
  once the framework is paused, and on any other end writes it back and flashes it whole (`eips -s w=1236,h=1648 -f`)
  before resuming the framework. KOReader's `koreader.sh` keeps such a copy too (read, not copied), without the flash.
  Seen in back-to-back e2e runs; checked with the watchdog scenario from a clean home screen.
- 2026-11-20, tried: **Wi-Fi on demand and updates over Wi-Fi work here as on the Kobo** (`DESIGN.md`, "Wi-Fi on demand"
  and "Updates over Wi-Fi"). Amazon's Wi-Fi service (`cmd`, `wifid`, with `wpa_supplicant` and `udhcpc`) keeps running
  while the framework is paused; `lipc-set-prop com.lab126.cmd wirelessEnable 0|1` turns Wi-Fi off and on (off at
  once; on to an address in 2.2 to 6.5 s, joining a network saved in the Kindle's settings), and nothing of Amazon's
  is drawn over our page meanwhile. The networks saved are in Amazon's own database (`wpa_supplicant.conf` has none),
  listed by `wifid`'s diagnostic property `711`. HTTPS to farsiepub.org works with the CA roots the reader carries. An
  update over Wi-Fi (`make update-e2e DEVICE=kindle`): 13.6 MB downloaded and installed in 13 s (the Kobo: 5 s; `/mnt/us`
  is slow), and the running reader, its file moved into `previous/` under it, still drew and exited cleanly: no
  SIGBUS from FUSE (that came from replacing the file, not moving it).
- 2026-11-24: **the library's covers stay grey here** (no colour screen), kept in the same file as the Kobo's, raw RGB
  (`docs/DESIGN.md`, "Covers"), and shown as their grey. Made in the background in 0.6–0.9 s a Standard Ebooks cover;
  twelve read in 280 ms cold from `/mnt/us`, 50 ms warm: about what the grey PNGs before took to read and decode
  (10–25 ms each).
