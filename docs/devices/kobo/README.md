# Kobo Libra Colour

The primary target. MediaTek MT8110 (MT8512 family; two Cortex-A53 cores, the second switched on by Kobo's interface
when it wants it), 965 MB, 1264 × 1680, kernel 4.9.77, **firmware 6.1.286258** since 2026-12-23 (a beta, installed by the
maintainer; 6.0.279225 from 2026-11-11, which it installed itself; 4.46 before). ShamsaInk needs firmware 5 or newer (5.x untried: taken as 6.x, both install `Kobo.tgz` and run Qt 6).
Set up as in `setup.md`; found in experiment 13 (`experiments/13-kobo/`). Reached with `ssh kobo`: our development SSH
server on port 2222, switched on in ShamsaInk's Developer panel (dev mode; `reader/kobo/dev/`, `make kobo-dev-ssh`;
`setup.md`, 3). This file: what is on the Kobo, what it does that we work around, a dated log.

## Paths
Everything of ours on the storage is under `/mnt/onboard/.adds/shamsaink` (the storage the Mac sees over USB; a
dot-folder, which `ExcludeSyncFolders` keeps out of Kobo's library: `setup.md`, 2); outside it only the launcher, which
Kobo installs itself, the line in Kobo's settings, and RAM (`/tmp`, `/var/tmp`, `/dev`). `$D` =
`/mnt/onboard/.adds/shamsaink`. Over SSH, `sh launch.sh books/rtlbook/gandom.epub` opens a given book. The reader's
logs are kept only while it is open (`make kobo-reader-log`); Kobo's system log is in RAM and the kernel has no
`pstore`, so both go with a reboot.

```
/usr/local/Kobo/imageformats/libshamsaink-launcher.so   ShamsaInk's row in More (reader/kobo/launcher): Kobo unpacks it
                                     from .kobo/Kobo.tgz on eject; a firmware update removes it        [install.sh]
/usr/local/Kobo/libshamsaink-launcher.so.parked   the same, set aside until a new start is confirmed (Limits and bugs)
/mnt/onboard/.kobo/Kobo/Kobo eReader.conf   Kobo's settings: ExcludeSyncFolders under [FeatureSettings]  [install.sh]
/mnt/onboard/.adds/shamsaink/        $D
├── launch.sh                        stops Nickel, runs the reader, starts Nickel again             [make kobo-reader-install]
├── shamsaink                        the reader, a static ARMv7 binary (24 MB)                      [make kobo-reader-install]
├── fonts/  licenses/  VERSION       [make kobo-reader-install]
├── launcher/Kobo.tgz                the launcher as packaged (install.sh gives it to Kobo)         [make kobo-reader-install]
├── launcher.confirmed               the library and firmware build whose start was confirmed (the launcher's)
├── getting-started.epub             the guide, copied into books/ on the first start               [make kobo-reader-install]
├── books/                           by source: farsiepub/, rtlbook/, standard-ebooks/, archive-org/, test/   [ssh cat]
├── cache/                           HASH.cache pages laid out, the opening screen; safe to delete
├── places/  highlights/             ID.place (the page left at), ID.mark, ID.json (highlights)
├── library.json  library-view.json  settings.json   written by the reader
├── sleep/                           sleep screens (FarsiEPUB's sleep-screens.yml); empty: the opening screen [by hand]
├── logs/                            reader.log, launcher.log, system.log, kernel.log, alive.log
├── nickel.env                       Nickel's environment, to start it again with; each launch
└── dev/                             dev mode, development only (never packaged): ssh.sh, dropbear, dropbearkey,
                                     authorized_keys, host_ed25519                                    [make kobo-dev-ssh]
/var/tmp/shamsaink/                  the narration's decoded sound (RAM)
/tmp/shamsaink-launch                the newest launch (launch.sh's nickel_back)
/tmp/shamsaink-dropbear(.pid), /tmp/shamsaink-ssh.log, /dev/shamsaink-ssh/   the development SSH server, all in RAM
```

A *HASH* (since 2026-11-05, `library.Hash` in `reader/library/scan.go`): 12 hex digits of a SHA-256 over the file's
size, its first 64 KB and its last 64 KB (the whole file under 128 KB). In a shell:
`{ echo SIZE; head -c 65536 F; tail -c 65536 F; } | sha256sum | cut -c1-12`. A book's *ID* (since 2026-11-21, in
`library.json`) is its hash when first seen and stays: a book moved, renamed, copied (identical copies are one book) or
replaced by a new edition keeps its place and highlights (`docs/DESIGN.md`, "The library's books"). Until then a
book's key was its hash, so books from before keep theirs as their ID.

## Limits and bugs
**Fine grey detail shows as a rainbow** (the Libra Colour, 2026-12-08). Its screen (Kaleido 3) has a colour filter over
the ink: grey detail near the pixel's size (a manga's screentone, hatching) beats against the filter's red, green and
blue and shows coloured fringes, whatever the driver is asked (`HWTCON_FLAG_CFA_SKIP`, no colour processing, changed
nothing). Kobo's own reader shows it too. A fixed-layout book's pictures are blurred by 0.8 px once scaled here
(`softenColour`, `reader/settings.go`), which all but takes it away, less of it than Kobo's reader shows; a Kindle's
grey screen has no filter, so its pictures stay sharp (experiment 22; `docs/DESIGN.md`, "Fixed-layout books").

**Headphones also connected to a phone may refuse the Kobo their music** (2026-11-22). Headphones connected to two
devices at once refuse the music's channel (A2DP: "Connection refused" in BlueZ's log) while the phone holds it, and
give the Kobo only the call's (HFP: mono, 16 kHz, no narration heard right); many hand it over once the phone is quiet.
The reader asks for the music's channel again for 10 s and counts the headphones as connected only once PulseAudio
plays to it (`bluez_sink.ADDR.a2dp_sink`), switching their card to it if PulseAudio kept the call's
(`reader/device/headphones.go`); else Connect fails. The way round: the phone's Bluetooth off, or the headphones
disconnected there.

**A firmware update removes ShamsaInk's row** (firmware 5 and 6). The launcher is a library in Kobo's own software,
which an update replaces; ShamsaInk's folder stays. Run the installer again (it says so).

**The launcher is code inside Nickel**, so a bad one could stop Kobo's interface starting. Guarded (2026-11-11): at
the first start of a new library or firmware it is set aside (`.parked`) as Nickel loads it, and put back once the home
screen has stayed up 5 s (`launcher.confirmed`); a crash before then leaves it aside, so the next start is a plain
Kobo. With ShamsaInk's folder deleted it removes itself at the next start. `launcher.log` says which.

**Nickel's start is ours to repeat** (6.0). Closing the reader starts Nickel as 6.0's `/etc/rc.local` does (hindenburg,
memorylogger, Nickel into `multilog`, `udev-sync.sh`) in the environment it had (`nickel.env`). Nickel's old
`multilog`, `fontickel` and `adobehost` are stopped first: the old `multilog` holds `/tmp/nickel-log`'s lock, so the new
one quits and the new Nickel dies writing to it (2026-11-11). Nickel not back 30 s after: the Kobo reboots. A Nickel
still starting is never stopped: the reader opened again 7 s after it was closed (a test) stopped a half-started Nickel,
the next one did not start and the Kobo rebooted (2026-11-12); `launch.sh` now waits (20 s at most) for the launcher's
"Home reached" for it first.

**USB plugged in after the reader was closed: no Connect** (2026-11-11, fixed). The hardware's events reach Nickel
through a pipe, `/run/kobo/udev/fifo`, written by Kobo's udev scripts under a lock. With Nickel stopped the pipe has no
reader: the next event's writer waits for good, holding the lock, and the new Nickel's fresh pipe never gets another
event. `launch.sh` removes the pipe once Nickel has stopped (events then wait in the scripts' backlog, handed over by
`udev-sync.sh`) and ends a writer stuck on the old pipe before starting Nickel.

**Each start of Nickel adds a Wi-Fi loader** (`wmt_launcher`), as on 4.x; on 6.0 it sleeps and does no harm, so it is
left. To watch over many starts in one boot.

**Kobo imports what is in dot-folders, and turns `.txt` into books.** Since firmware 4.17 Kobo looks for books in
dot-folders too: `ExcludeSyncFolders` keeps them out (`setup.md`, 2), applied when a USB connection ends (a line added
over USB is kept: tried 2026-11-12). Its conversion of any `.txt` into a `.txt.epub` book ignores that line, so the
package has no `.txt` (2026-11-11). `make kobo-check` checks both.

**Book times shifted by 8 hours, every book new** (2026-11-05). After a few reboots in a day, each book's modification
time read exactly 28,800 s earlier. Probably the `vfat` storage, mounted without `tz=`: the kernel's timezone, set at
runtime (by Nickel, we think), is not kept across boots. Not proved. What we do: the KEY no longer uses the time.

**A frozen screen** (2026-11-05). The reader's watchdog (`docs/DESIGN.md`, "Keeping the reader alive") kills a reader
silent for 20 to 30 s and brings Nickel back. Failing that, **hold the power button about 5 s**: the Kobo restarts,
nothing of ours lost but the last page turn. For the release notes.

**Wi-Fi while the reader is open** (6.0, 2026-11-20): left as Kobo had it; turned on only when an action needs it and
the person says yes, and off again after (`docs/DESIGN.md`, "Wi-Fi on demand"). What Kobo does around it, from the
trial (findings log, 2026-11-20): with `ForceWifiOn=false` (Kobo's default) its interface switches Wi-Fi off about 2
minutes after joining, by itself, a time no setting in `Kobo eReader.conf` holds; its "off" stops `wpa_supplicant`
and `dhcpcd` and switches the chip off (`wlan0` gone; the driver's module, `wlan_drv_gen4m`, stays loaded). At each
start it drops Wi-Fi for ~3 s and rejoins, and it turns Wi-Fi on only if its `wpa_supplicant` still runs: so the
reader stops whatever it started, or Kobo comes back with Wi-Fi on that it had off.

**Sleep: Wi-Fi and Bluetooth through the chip's own switches** (6.0, 2026-11-12). The reader suspends at once (Nickel,
in 3½ minutes of its sleep screen, never suspended: it only switched Bluetooth off). Before the suspend: Bluetooth off,
BlueZ's adapter first (`Adapter1.Powered` false, which ends connected headphones in `bluetoothd`'s own hands: switched
off under them, `bluetoothd` crashed, findings log 2026-12-23), then through its driver as Nickel does
(`/dev/wmtBluetooth` 0: "power-disable request", `hci0` unregistered), Wi-Fi off
(`wlan0` down, `/dev/wmtWifi` 0); after: both on again (`hci0` back in 0.7 s, an address in about 2 s), Nickel's
`wpa_supplicant` and `dhcpcd` left running throughout. What failed first, each leaving Wi-Fi dead in Nickel after the
reader was closed (only a restart brought it back):
- 4.x's way (Nickel's `wpa_supplicant` and `dhcpcd` ended, the chip's Wi-Fi reset through `wmt_dbg` on waking, our own
  `wpa_supplicant`): its network file was `/etc/wpa_supplicant`'s, empty on 6.0 (Kobo's is `.kobo/wpa_supplicant.conf`),
  and the power-up after the suspend failed ("wake up failed ... type(9)"); the chip was reset.
- Bluetooth left on, or off through BlueZ (`Adapter1.Powered`) or rfkill: the kernel's suspend switched it off itself
  ("wmt_core_suspend: Turning off BT"), Kobo's sound and speech services then timed out on the chip's link (STP), and
  its firmware crashed ("firmware assert"); Nickel found no network, Bluetooth greyed out.
- Wi-Fi left up: `wlan0` went with the suspend and nothing brought it back.

**Plugged in, the Kobo stays awake behind the sleep screen** (MediaTek Kobos: a suspend on a charger hangs the kernel,
as KOReader knows). A charger is seen by what the supplies are: 6.0's battery is `battery` (4.x: `bd71827_bat`) and its
charger reads `online` 2 on a computer's USB; before 2026-11-12 neither was seen, and a charging Kobo tried to suspend
again and again (refused: the USB controller holds a wakeup source while plugged in).

**Force Wi-Fi On stops Kobo's interface from suspending** (6.0, 2026-11-21). Ticked (`[DeveloperSettings]
ForceWifiOn=true`, setup.md §4), its sleep screen goes up, Bluetooth goes off ~20 s later, and nothing more: Wi-Fi
stays up and the Kobo never suspends, about 5% an hour on battery. Unticked, it suspends ~20 s after its sleep screen.
ShamsaInk's own sleep suspends either way (0.0–0.1% an hour overnight). Whether a sleep suspended:
`/sys/kernel/debug/suspend_stats` (`success`, counted since the last restart).

**The charge light** is the kernel's on a charger and Nickel's off it: with Nickel stopped, it stayed on once the
charger was out, and came on again with each wake. The reader switches it off on battery (start, power changes, wake).

**The screen's driver refuses a suspend right after a refresh** ("operation not permitted", `hwtcon ... xon off timer
pending`). Tried again after 3 s (`reader/device/kobo.go`).

**The battery's driver refuses a suspend while its last reading is over 30 minutes old** (6.0, 2026-12-17; the same
"operation not permitted", the kernel's line `bd71827-power ... wait one time call for schedule work`). It reads the
battery every 10 s, but a reading that fails schedules no next one (Kobo's kernel source, `drivers/power/supply/
bd71827-power.c`, `bd_work_callback`'s `err_out`); only a charger, a wake or a write to its `gauge` file starts them
again, so on battery every suspend is refused from then on. The reader, refused, writes 0 to
`/sys/class/power_supply/battery/gauge` (a reading at once) and tries again: 3 s apart five times, then each minute;
refused for 30 minutes, it restarts the Kobo, which clears the driver. The driver also refuses a suspend within 1 s
of a wake, having cancelled its readings already (stuck the same way); the reader always waits 2 s or more.

**The light, on leaving** (6.0, 2026-11-12): Nickel sets its own when it starts, from `[PowerOptions]`
(`FrontLightLevel`, 0 to 100, after ~15 s; `ColorSetting` in kelvin, at once, written only once its warmth is changed),
so a change made in ShamsaInk was undone. Its slider is continuous, the chip's warmth whole steps: chip =
(K − 1500) / 490 rounded down (1500 K → 0, 2440 K → 1), 0 the warmest. `launch.sh` writes the light as it is there
before starting Nickel (`keep_light`).

**Leaving takes 11–12 s** to Kobo's home screen (6.0, 2026-11-12): the reader gone in about 1 s, Nickel's home ready 8–10
s after it starts.

**Dark mode's page turns use GL16, not REAGL** (2026-11-02, by design). The Kobo's driver does REAGL as a full update,
which in dark mode shows as a flash of the whole black page; so its dark page turns, and any refresh of part of the
screen, are GL16 (`Screen.ShowPart`, `reader/device/screen.go`). Light page turns are REAGL, as on the Kindle, whose
dark page turns are REAGL too (2026-11-21, experiment 17's driver logs).

## Firmware 4.x
Not supported since 2026-11-11 (the last release for it: v0.1.0-beta). ShamsaInk was started from NickelMenu, set up
with KOReader for SSH, and `launch.sh` worked around 4.x's Bluetooth service (`mtkbtd`) and its Wi-Fi and Bluetooth
driver: among them a kernel panic on Nickel's second start after Bluetooth, its cause found in Kobo's driver source
(described for Kobo there, not reported yet; koreader/koreader#12739). All of it, with its findings, is this file at
the tag **`kobo-fw4`**: `git show kobo-fw4:docs/devices/kobo/README.md` (and `setup.md`).

## Findings log
Newest last, dated, with how sure we are; the settled ones are above. 4.x's: at the tag `kobo-fw4`.

- **2026-11-11, firmware 6.0.279225 installed itself.** NickelMenu (Qt 5) no longer loads, so ShamsaInk's NickelMenu
  line was gone; KOReader's SSH server needs `libcrypt.so.1`, which 6.0 lacks. Since then: our launcher (a Qt 6 plugin,
  built with kobuild, the way in from NickelModManager), `launch.sh` for 6.0's start of Nickel, our own static Dropbear
  for development, and the installer's 5/6 path (`Kobo.tgz`).
- **2026-11-11, Bluetooth and sound on 6.0.** BlueZ's own `bluetoothd` (`org.bluez` on the system bus) where 4.x had
  `mtkbtd`, and PulseAudio in system mode (`/var/run/pulse/native`) where 4.x had MediaTek's sink: the reader plays into
  `pulsesink` (`Device.SoundSink`), with 4.x's 500 ms buffer kept (`reader/booksink.go`). A pair counts as connected when
  `Device1.Connected` is true on a device with an `audio-` icon: the transport (`fdN`) is made only once sound flows
  (measured: Connected and PulseAudio's sink after 1.0 s, no transport in 35 s). Connect: the adapter switched on if
  off (`Adapter1.Powered`), then `Device1.Connect` (about 1 s). Read-along on *Buried Alive* heard, each word underlined.
- **2026-11-12, the installer tried over USB on 6.0.** `ExcludeSyncFolders` removed first; the installer added it under
  the empty `[FeatureSettings]` while Kobo was lent over USB; after eject ("Updating", a restart) the line was there,
  the launcher installed (the package's bytes) and `Kobo.tgz` gone, the row in More started ShamsaInk, no `.txt.epub`,
  nothing from `.adds` in Kobo's library. The release v0.2.0-beta the same, from `curl ... | sh`; its launcher, built
  on CI, byte-identical to the local build.
- **2026-11-12, sleep on 6.0** (above, "Sleep"): found from the reader's log, a logger writing every new process,
  `wlan0`'s state and the system log to the storage (it survives the restart a dead Wi-Fi needs), and one capture of
  Nickel's own sleep for reference.
- **2026-11-14, a double tap on the row in More rebooted the Kobo** (the crash first taken for one after a long sleep).
  Two "tapped" in the same second started two launches 0.2 s apart: two readers, the second failing on the grabbed
  touch screen ("device or resource busy") and starting Nickel under the first; two Nickels, and the Kobo rebooted.
  `launch.sh` takes a lock since (2026-11-20, `/tmp/shamsaink-launch.lock`, taken over only when its launch is gone):
  two launches 0.2 s apart, one reader, "this start ignored". Long sleeps since (30, 17, 11 h) woke cleanly.
- **2026-11-20, Wi-Fi on demand, the trial and the test** (above, "Wi-Fi while the reader is open"): a logger over
  `wpa_supplicant`, `dhcpcd`, `wlan0` and the address every 2 s, with `ForceWifiOn` false for the trial and put back
  after. ShamsaInk opened with Kobo's Wi-Fi fully off; the chip on, `wlan0` up, `wpa_supplicant` and `dhcpcd` started
  as Kobo starts them: the saved network joined, an address in 2.8 s. Then the reader's own (b13f83a): Wi-Fi on, no
  question; off, Cancel changed nothing; Turn on, an address in 2.7 s, then everything turned off again, and Kobo's
  interface left Wi-Fi off, as it had it.
- **2026-11-21, a night asleep in Kobo's interface ran the Kobo flat** (56% at 23:57, off at 09:19). Kobalt (a reader
  hooked into Nickel, crengine) had been installed that evening; it and `launch.sh`'s change of 2026-11-20 were the
  suspects. Four rounds unplugged, `suspend_stats` read after each: Kobalt in, then out; Nickel restarted by
  `launch.sh`, then a clean boot with ShamsaInk never opened; power off at 10 minutes: no suspend in 13–17 minutes,
  `wlan0` up throughout. Force Wi-Fi On unticked: suspended ~20 s after the sleep screen (`success: 2`). The reader's
  battery lines (`usage:` in `reader.log`) agree: about 5% an hour in Nickel's sleep since 2026-11-11, 0.0–0.1% in
  ShamsaInk's; every night between was spent asleep in ShamsaInk. The cause: above, "Force Wi-Fi On". Kobalt removed.
- **2026-11-22, Bluetooth headphones gave the Kobo only the call's channel.** The reader logged "headphones connecting",
  then "not connected"; BlueZ: `avdtp_connect_cb() connect to ...: Connection refused (111)` twice, the headphones
  (also connected to the maintainer's phone) then `Connected` with only HFP, PulseAudio's card on
  `handsfree_head_unit`, `a2dp_sink` not available. A minute later `Device1.ConnectProfile` with A2DP's UUID was
  accepted, but PulseAudio stayed on the call's profile until `pactl set-card-profile ... a2dp_sink`. The reader took
  `Connected` alone for sound: now the music's sink (above, "Headphones also connected to a phone").
- **2026-11-24, the library's covers in colour** (experiment 19; `docs/DESIGN.md`, "Covers"). The one difference
  from the Kindle in the library, which has no colour: the same kept file (raw RGB), shown in colour here and in grey
  there. Made in the background in 0.3–0.4 s a Standard Ebooks cover (0.6 s in the experiment, before a JPEG's
  colours were read straight from its planes); seen in colour in the framebuffer, the old grey PNGs replaced.
- **2026-12-08, manga: the rainbow and the softening** (experiment 22). *Give My Regards to Black Jack* (free for
  secondary use, the author's own files), as KCC's Kobo comic in Kobo's reader and as a fixed-layout EPUB in ours: both
  showed a rainbow over the grey screentone. Grey updates sent with the driver's colour processing off
  (`HWTCON_FLAG_CFA_SKIP`, logged as sent) left it as it was; the pictures softened before they reach the screen took it
  away, 0.8 px best of four (none, 0.5, 0.8, and a resize that does not sharpen). Kobo's reader imported the KCC file only
  after a USB connection (a reboot did not); it fills the screen, and sometimes stretched a page out of shape.
- **2026-12-08, colour pages** (experiment 24). A fixed-layout book's colour pages shown in colour as the covers are
  (`Screen.ShowPatched`), seen in colour in the framebuffer and by the maintainer: drawing costs the same as grey, the
  turn after a colour page ~50 ms later (the colour refresh). A test's environment setting left out of the launcher's
  list (`SHAMSAINK_GREY=1`) stayed in Nickel and drew every later reader's pages grey: `launch.sh` now keeps every
  `SHAMSAINK_` name out of Nickel.
- **2026-12-08, a stylus the screen reports by itself** (charging or not). The `fixed-layout` scenario turned a page
  too many in one run in four to four in five (on main too, before colour pages), with nobody touching the Kobo (the
  maintainer confirmed). With every input event and every refresh logged over five runs: each was the screen's stylus
  layer reporting a pen over the glass, not on it (tool type pen, pressure 0, distance 15), marked as touching all the
  same; always 16 reports over 223–226 ms at the touch's x 1499, y 296–323 (the screen's ~310,181), its last report
  giving its id again and lifting it at once. 5 in ~55 whole-screen refreshes, each 116–385 ms after the refresh was
  sent, while the ink moved (370–440 ms), under REAGL (3) and GC16 (2) alike: not one waveform, not the flash, not the
  charger, not colour. Only seen in `fixed-layout` (picture pages); the text scenarios, with as many turns, had none.
  The reader now takes a pen over the glass as no touch (`reader/device/touch.go`): `fixed-layout` 10 runs of 10
  without a turn too many. A stylus's tip on the glass (pressure above 0) is still a touch, untried: no stylus here.
  Not looked at: whether Kobo's reader sees the same, and why picture pages.
- **2026-12-12, the battery's gauge stuck** (measuring listening's cost, not done). Normally the gauge refreshes often:
  the reader's `usage:` lines that day show voltage and current changing between lines 20 s apart (4243 → 4239 mV).
  From 05:52 UTC (13 December) `capacity`, `voltage_now`, `current_now` and `charge_now` stayed at 86%, 4198800 µV,
  −55432 µA and 1887000 for at least 27 minutes, through a 4 s sleep and two reader restarts; `current_avg` (−148044)
  was older still. Seen while sampling them each 1–2 s, which only reads them. The driver's `gauge` file says "Gauge
  schedule in 10000" and the kernel log has no gauge lines, so nothing says why. While stuck, the bar's battery and
  the `usage:` lines repeat the old values; whether a long sleep or a restart frees it, not yet seen. For listening's
  cost, the plan: `usage:` lines when the voice starts and stops, listening's stretches in `make kobo-usage`, measured
  from use once the Listening screen is built (a stuck gauge shows as the same values repeated, to be left out).
- **2026-12-17, the stuck gauge ran the Kobo flat** (above, "The battery's driver refuses a suspend"). Left unplugged
  from 13 December, found empty on the 17th with Force Wi-Fi On unticked. The reader's log: from the gauge stuck at 86%
  (13 December, 05:52) not one suspend; every sleep was refused 100 times (5 tries, 20 rounds), then "woken 20 times
  without a press: awake until one", behind the sleep screen with Wi-Fi and Bluetooth off; `alive.log` ticked each
  minute until about 16:21 on the 15th, ~55 h awake. The 4 s "sleep" of the 12 December entry was cancelled by a press
  before it tried. The kernel log, `bd71827-power ... wait one time call for schedule work` and `Device
  bd71827-power.4.auto failed to suspend`; the cause in Kobo's kernel source (`hw/mt8113-libraC_vision7` in
  `kobolabs/Kobo-Reader`). What stopped the readings is not known: no "fuel-gauge cycle error" survived in the saved
  kernel logs (copied only when the reader starts). They stopped while a test read the battery's files every 1–2 s;
  each read asks the chip too, so that is a suspect, not shown. A restart freed it: readings moving, a suspend on
  battery at once (`suspend_stats` `success: 1`). The fix tried with the readings stopped by hand (`-1` to `gauge`),
  the Kobo kept awake 35 minutes, then put to sleep: refused once, a reading asked for ("Gauge schedule in 0"),
  suspended on the try 5 s later, woken by the alarm 60 s after. The restart after 30 minutes refused is not tried:
  its line in `reader.log` (`suspend refused for 30 min ... restarting the Kobo`, `usage: restart`) will say when it
  happens.
- **2026-12-23, Nickel aborts without `bluetoothd`, and Kobo restarts** (reproduced, fixed). With Bluetooth on in its
  settings, Nickel asks BlueZ for its objects as it starts; with `bluetoothd` gone it logs `bt.fatal: Could not retrieve
  bluez objects` and aborts, and Kobo's crash handler (`hindenburg`) runs `reboot`. `bluetoothd` had crashed when the
  chip's Bluetooth was switched off under connected headphones (the reader's step before a sleep). Fixed: BlueZ's
  adapter powered off before the driver; `bluetoothd` started again by the reader before connecting headphones and by
  `launch.sh` before Nickel starts. Tried plugged in and on the battery (`e2e/scenarios/bluetooth.txt`). Powering the
  adapter off ends the headphones' connection from the Kobo's side, and headphones so dismissed do not come back by
  themselves as they did after a lost link: the pair connected at a sleep is connected again after the wake, as
  Nickel does (`requestBluetoothOnAndReconnectDevices`; found by `sleep-narration.txt`, fixed the same day).
- **2026-12-23, firmware 6.1.286258** (the beta of 10 December; its notes: fixes, vertical text, RTL and supplemental
  fonts). The update removed ShamsaInk's row, as every one; the installer run again, the launcher's start-up guard
  passed. Every Kobo scenario passes on it (`highlight-adjust`'s references kept anew: they predated the test book's
  speaker; `say-word`'s no-headphones step is the simulator's only). What changed for us:
  - **Two Nickels for a moment as it starts:** `pidof nickel` can give two pids. `launch.sh` read `/proc/"A B"/environ`,
    wrote an empty `nickel.env`, and the next Nickel, without `LD_LIBRARY_PATH`, failed to load `libnickel.so.1`; the
    launch after, refused for want of Nickel, had cancelled the last one's reboot, so the Kobo stayed with neither
    (sure: the full e2e run). Fixed: the environment read from one Nickel and kept only when whole; a launch writes
    itself as the newest only once Nickel is found.
  - **Kobo's reader reads books aloud:** Read Aloud in its reading menu (a speech rate, Bluetooth connected first, a
    per-book "text-to-speech allowed" in its database), through speech-dispatcher and espeak-ng 1.51, which has Persian
    (`fa`, `persian-mb-ir1`, `fa-latn`). The maintainer heard Asir with it: robotic, as experiment 21 judged espeak-ng.
    No words underlined. speech-dispatcher, started at boot, logs a memory-protection warning in the kernel's log
    (`EMI MPU violation`), harmless so far.
  - **Kobo's reader draws EPUBs with Chromium:** `TolinoEngineRenderer` over a `QWebEnginePage`. A Farsi book's page
    (Asir) comes out as ShamsaInk's, joined letters and half-spaces right, the book's own CSS and fonts; but its page
    count above and below a right-to-left page is reordered ("OF 41" for 1 of 4: the English words and numbers not
    isolated), and the narrated *Buried Alive* turns its pages slowly (not measured: a word element for each word of
    its read-along is the suspect). The engine logs so much that Kobo's log keeps only minutes.
- **2026-12-23, Wi-Fi left on all day after a restart** (sure). After Kobo's restart, Nickel's Wi-Fi was on as the
  reader started (25 s after boot); the reader keeps Wi-Fi as it finds it, and its sleep brought Wi-Fi back after
  every wake, so it stayed on all day: 5.3 %/h awake against 2.1 off (`make kobo-usage`); Nickel's own two-minute
  switch-off never ran, Nickel stopped. Now a wake brings it back only for Force Wi-Fi On, the development SSH on, or
  an action of ours holding it (DESIGN.md, "Wi-Fi on demand"). **The development SSH keeps Wi-Fi on while awake**, as
  Force Wi-Fi On does (asleep the chip is off either way): switch it off after a test session. Its server is the one in
  `/tmp/shamsaink-dropbear.pid`; a session left open outlives it, as a process of the same name.
- **2026-12-24, Wi-Fi dead after a very short sleep** (seen once, firmware 6.1.286258; the cause not found). Wi-Fi and
  the development SSH on, the Kobo put to sleep at 18:42:52 and woken 7 s later (suspended for 1 s; Wi-Fi switched off
  for the sleep as always). Wi-Fi was brought back for the SSH, but "not back in 30 s: the interface is up, without an
  address". After the next sleep (12 minutes, Wi-Fi off) it was turned on by hand: 10.3 s instead of 0.4,
  `wpa_supplicant` and `dhcpcd` not running, no address in 20 s. The reader left and opened again, Wi-Fi off and on:
  both ran again, but the reader was left before an address could come. A restart of the Kobo brought it back. To try:
  sleeps of a few seconds with Wi-Fi on; when it happens again, `system.log` and `wlan0`'s state read over USB before
  the restart.
