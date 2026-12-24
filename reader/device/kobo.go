package device

import (
	"encoding/binary"
	"fmt"
	"image"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Sleep on the Kobo, where Kobo's interface is stopped while a book is open (13's NOTES.md), so the power button and
// sleep are the reader's: a press shows the sleep screen and suspends the Kobo, the next press wakes it and puts back
// what the screen showed. As KOReader and Plato suspend a Kobo (their code read, not copied): Wi-Fi down first (a
// suspend with it up fails or locks the kernel), the light off, 1 written to /sys/power/state-extended (the drivers
// told) and 2 s let pass, then "mem" to /sys/power/state, a write that returns once the Kobo wakes. On MediaTek Kobos
// a suspend while plugged in hangs the kernel, so then the Kobo stays awake behind the sleep screen until unplugged
// or pressed again. A wake that is not a press (the charger, the battery's chip) goes back to sleep after 15 s, at
// most 20 times in a row. A suspend refused is tried again, and refused for 30 min the Kobo is restarted (gaugeRead).
// On the Kindle sleep is powerd's (kindle.go).
const (
	powerDev = "/dev/input/event3" // bd71828-pwrkey
	evKey    = 1
	keyPower = 116
	// the white light, 0 to 100 (KOReader's): set in brightness, which always reads 0; its level in actual_brightness
	lightFile  = "/sys/class/backlight/mxc_msp430.0/brightness"
	lightLevel = "/sys/class/backlight/mxc_msp430.0/actual_brightness"
	wifiState  = "/sys/class/net/wlan0/operstate"
	// the clock's wake alarm (bd70528-rtc), set only by the tests
	rtcAlarm = "/sys/class/rtc/rtc0/wakealarm"
	// the charge light: the kernel switches it on when a charger goes in, Nickel off when it comes out
	chargeLED = "/sys/class/leds/LED/brightness"
)

// presses sends each press of the power button to out, or to the doze while the Kobo dozes (the press that wakes it),
// until the file is closed (not opened: nothing sent).
func (d *Device) presses(out chan<- Event) io.Closer {
	f, err := openInput(hw(powerDev))
	if err != nil {
		return io.NopCloser(nil)
	}
	go func() {
		var ev [16]byte // struct input_event on 32-bit ARM: timeval (8), type, code (2 each), value (4)
		for {
			if _, err := io.ReadFull(f, ev[:]); err != nil {
				return
			}
			typ, code := binary.LittleEndian.Uint16(ev[8:]), binary.LittleEndian.Uint16(ev[10:])
			if typ == evKey && code == keyPower && binary.LittleEndian.Uint32(ev[12:]) == 1 {
				if d.dozing.Load() {
					select {
					case d.wake <- struct{}{}:
					default:
					}
					continue
				}
				select {
				case out <- Event{Sleep: true}:
				default:
				}
			}
		}
	}()
	return f
}

// The page buttons are keys of the "gpio-keys" input: 193 the upper, 194 the lower (the Kobo Libra's side buttons), a press
// 1 and its release 0, and 2 repeated while it is held (a hold is not used yet). Found by name, not by number.
const (
	keyUpper = 193
	keyLower = 194
)

// buttonsDev is the input node of the page buttons, "" if there is none.
func buttonsDev() string {
	b, err := os.ReadFile(hw("/proc/bus/input/devices"))
	if err != nil {
		return ""
	}
	if n := buttonsNodeIn(string(b)); n != "" {
		return hw(n)
	}
	return ""
}

// buttonsNodeIn is buttonsDev for the text of /proc/bus/input/devices.
func buttonsNodeIn(list string) string {
	for _, block := range strings.Split(list, "\n\n") {
		if !strings.Contains(block, `Name="gpio-keys"`) {
			continue
		}
		for _, f := range strings.Fields(block) { // "H: Handlers=event0 perfmgr"
			if _, node, ok := strings.Cut(f, "Handlers="); ok && strings.HasPrefix(node, "event") {
				return "/dev/input/" + node
			}
			if strings.HasPrefix(f, "event") {
				return "/dev/input/" + f
			}
		}
	}
	return ""
}

// buttons sends a Button event for each press of a page button (the lower forward, the upper back; swapped when the
// setting reverses them) until the file is closed; none sent if the Kobo has no such keys. A press counts as the
// reader being used (the idle sleep), and does nothing while the Kobo dozes.
func (d *Device) buttons(out chan<- Event) io.Closer {
	path := buttonsDev()
	if path == "" {
		return io.NopCloser(nil)
	}
	f, err := openInput(path)
	if err != nil {
		return io.NopCloser(nil)
	}
	go func() {
		var ev [16]byte
		held := false // the held button's hold already sent: its release is not a press
		for {
			if _, err := io.ReadFull(f, ev[:]); err != nil {
				return
			}
			typ, code, val := binary.LittleEndian.Uint16(ev[8:]), binary.LittleEndian.Uint16(ev[10:]), binary.LittleEndian.Uint32(ev[12:])
			if typ != evKey || (code != keyUpper && code != keyLower) || d.dozing.Load() {
				continue
			}
			d.active.Store(time.Now().UnixNano())
			d.busy()
			b := 1
			if (code == keyLower) == d.reverse.Load() {
				b = -1
			}
			send := func(e Event) {
				select {
				case out <- e:
				default:
				}
			}
			switch val {
			case 1: // down: nothing yet, a press is what is let go
				held = false
			case 2: // the device repeats a held key from about 0.4 s: that is a hold, once
				if !held {
					held = true
					send(Event{Button: b, Held: true})
				}
			case 0: // up: a press, unless it was a hold
				if !held {
					send(Event{Button: b})
				}
				held = false
			}
		}
	}()
	return f
}

// idles sends a Sleep event to out once SleepAfter has passed since the last touch or press (not while it dozes), until done is closed or the returned function is called. It looks every few seconds.
func (d *Device) idles(out chan<- Event, done <-chan struct{}) (stop func()) {
	quit := make(chan struct{})
	go func() {
		t := time.NewTicker(10 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				idle := time.Since(time.Unix(0, d.active.Load()))
				if limit := time.Duration(d.sleepAfter.Load()); limit > 0 && idle >= limit && !d.dozing.Load() {
					select {
					case out <- Event{Sleep: true}:
						d.active.Store(time.Now().UnixNano()) // asked: counts again if it is not taken at once
					default:
					}
				}
			case <-quit:
				return
			case <-done:
				return
			}
		}
	}()
	var once sync.Once
	return func() { once.Do(func() { close(quit) }) }
}

// lightDelay is how long the light stays on after the sleep screen is shown, so the screen settles before the light
// goes out.
const lightDelay = 2 * time.Second

// testWake, for the end-to-end tests only (WAKE_AFTER=SECONDS, set by a scenario's env): a suspend ends by the clock's
// alarm that many seconds on, taken as the press that wakes the Kobo, so a sleep and its wake run with nobody there
// (e2e/scenarios/sleep.txt). Unset, nothing changes.
var testWake, _ = strconv.Atoi(os.Getenv("WAKE_AFTER"))

// chargeLight switches the charge light off on battery, as Nickel does while it runs: with Nickel stopped it stayed on
// after a charger was taken out, and came back on with each wake from a suspend (firmware 6, 2026-11-12). On a charger
// it is left as the kernel set it.
func chargeLight() {
	if !Sim() && !plugged() {
		sysfs(chargeLED, "0")
	}
}

// wifiKept says what keeps Wi-Fi on through a sleep, "" for nothing: Force Wi-Fi On ticked in Kobo's developer
// settings, our development SSH running (reader/kobo/dev/ssh.sh; never in a release), or one of our own actions holding
// it (ConnectWiFi's, not yet released: a catalogue, a dictionary, an update).
func (d *Device) wifiKept() string {
	if conf, err := os.ReadFile(hw(koboConf)); err == nil && forceWiFiOn(string(conf)) {
		return "Force Wi-Fi On"
	}
	if devSSH() {
		return "the development SSH"
	}
	d.wifi.Lock()
	defer d.wifi.Unlock()
	// held by an action not yet done; Wi-Fi only kept on (KeepWiFi) is the person's yes, and ends with the sleep
	if d.wifi.busy || d.wifi.chip && !d.wifi.kept {
		return "in use"
	}
	return ""
}

// devSSH says whether our development SSH server is on, as reader/kobo/dev/ssh.sh's status says it: the server in its pid
// file alive. Not any process of its name: a session still open outlives the server switched off (2026-12-23: one left
// from a test kept Wi-Fi on after SSH off).
func devSSH() bool {
	b, err := os.ReadFile(hw("/tmp/shamsaink-dropbear.pid"))
	if err != nil {
		return false
	}
	comm, err := os.ReadFile(hw("/proc/" + strings.TrimSpace(string(b)) + "/comm"))
	return err == nil && strings.TrimSpace(string(comm)) == "shamsaink-dropb" // comm: the name's first 15 characters
}

// koboConf is Kobo's own settings file.
const koboConf = "/mnt/onboard/.kobo/Kobo/Kobo eReader.conf"

// forceWiFiOn says whether Kobo's settings (the file's text) have Force Wi-Fi On ticked: ForceWifiOn=true under
// [DeveloperSettings].
func forceWiFiOn(conf string) bool {
	in := false
	for _, l := range strings.Split(conf, "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			in = l == "[DeveloperSettings]"
		} else if in && l == "ForceWifiOn=true" {
			return true
		}
	}
	return false
}

// doze shows pic (grey, or a picture in colour: sleepScreen), takes Wi-Fi down and the light off, and suspends the Kobo
// until the power button is pressed again, then puts the light and the screen back as they were, and Wi-Fi if it was up
// and something keeps it on (wifiKept; in the background: a few seconds to connect).
func (d *Device) doze(pic image.Image) {
	power := d.wake
	d.dozing.Store(true)
	defer d.dozing.Store(false)
	t := time.Now()
	slept := t.Round(0) // the wall clock: Go's own stops while the Kobo is suspended
	d.Usage("sleep", "")
	back := d.Screen.Save()
	light, _ := os.ReadFile(hw(lightLevel))
	lit, _ := strconv.Atoi(strings.TrimSpace(string(light)))
	switch p := pic.(type) {
	case *image.RGBA:
		d.Screen.ShowRGBA(p, image.Rect(0, 0, d.Screen.W, d.Screen.H), WfGC16, true)
	case *image.Gray:
		d.Screen.Show(p, WfGC16, true)
	}
	d.Screen.Wait()
	if n, on := d.CoreUse(); n > 0 {
		fmt.Printf("second core: switched on %d times, %.1f s in all, since the last sleep\n", n, on.Seconds())
	}
	d.coreOff(true)
	time.Sleep(lightDelay)
	setLight(0)
	// Wi-Fi off for the suspend and on again after (firmware 6), as Bluetooth: the interface down and the chip's Wi-Fi
	// switched off through its driver (/dev/wmtWifi), then on and up again. Nickel's wpa_supplicant and dhcpcd are left
	// running and join the network again by themselves. Tried 2026-11-12: left up, wlan0 went with the suspend and
	// nothing brought it back; 4.x's way (Nickel's processes ended, the chip reset through wmt_dbg on waking, our own
	// wpa_supplicant) failed after the wake ("wake up failed"), the chip was reset and Nickel found no network after.
	wifi := online()
	if Sim() { // its pretend Wi-Fi (sim/wifi), so its sleep keeps or leaves it as the Kobo's does (wifi-off.txt)
		wifi = d.WiFiState() == WiFiOn
	} else if wifi {
		wifiChipOff()
	}
	defer func() {
		if !wifi {
			return
		}
		// Back on only if something keeps it so: else left off, as Kobo's switch leaves it, and an action asks again
		// (2026-12-23: Nickel's Wi-Fi, on when the Kobo restarted after a crash, was found on by the reader, kept,
		// and brought back after every wake: on all day, 5.3 %/h awake against 2.1 off; Nickel's own two-minute
		// switch-off never ran with Nickel stopped)
		why := d.wifiKept()
		if why == "" {
			d.TurnOffWiFi()
			fmt.Println("  Wi-Fi left off after the sleep: nothing kept it on")
			return
		}
		fmt.Printf("  Wi-Fi back on after the sleep: %s\n", why)
		if Sim() {
			return
		}
		go func() {
			s := time.Now()
			err := wifiChipOn()
			if err == nil {
				err = exec.Command("ifconfig", "wlan0", "up").Run()
			}
			if err != nil {
				fmt.Printf("  Wi-Fi not back: %v\n", err)
				return
			}
			for time.Since(s) < 30*time.Second {
				if online() {
					fmt.Printf("  Wi-Fi back in %.1f s\n", time.Since(s).Seconds())
					return
				}
				time.Sleep(500 * time.Millisecond)
			}
			fmt.Println("  Wi-Fi not back in 30 s: the interface is up, without an address")
		}()
	}()
	// the pair connected as it sleeps, connected again after the wake, as Nickel does (its log's
	// requestBluetoothOnAndReconnectDevices): BlueZ's adapter powered off ends their connection from the Kobo's side,
	// and headphones so dismissed do not come back by themselves as they did after a lost link (2026-12-23, the
	// sleep-narration scenario on firmware 6.1: Listen without Play after the wake)
	pair := ""
	if running("bluetoothd") {
		pair = d.askPhones(time.Second).Addr
	}
	bt := bluetoothAsleep()
	defer func() {
		if bt {
			go func() {
				s := time.Now()
				bluetoothAwake()
				fmt.Printf("  Bluetooth back on in %.1f s\n", time.Since(s).Seconds())
				if pair != "" {
					fmt.Println("  headphones connected again after the sleep: asked")
					d.ConnectHeadphones(pair)
				}
			}()
		}
	}()
	fmt.Printf("asleep: sleep screen shown, light, Wi-Fi (%v) and Bluetooth (%v) off in %.0f ms\n", wifi, bt, ms(t))
	for len(power) > 0 {
		<-power
	}
	var refusedSince time.Time
	for wakes, refused := 0, 0; ; {
		if Sim() { // no suspend: asleep until the power key's pipe has a press
			fmt.Println("  suspended (simulated): until the power key")
			<-power
			break
		}
		if plugged() {
			// awake behind the sleep screen: a press wakes, an unplugged charger lets it suspend
			refused = 0
			select {
			case <-power:
			case <-time.After(5 * time.Second):
				continue
			}
			break
		}
		if wakes >= 20 {
			fmt.Println("  woken 20 times without a press: awake until one")
			<-power
			break
		}
		if err := sysfs("/sys/power/state-extended", "1"); err != nil {
			fmt.Fprintln(os.Stderr, "shamsaink: sleep:", err)
		}
		// a press while the drivers get ready cancels
		cancel := false
		select {
		case <-power:
			cancel = true
		case <-time.After(2 * time.Second):
		}
		if cancel {
			sysfs("/sys/power/state-extended", "0")
			break
		}
		syscall.Sync()
		if testWake > 0 {
			// for the end-to-end tests (e2e/scenarios/sleep.txt): the RTC's alarm wakes the Kobo, as a press would
			sysfs(rtcAlarm, "0")
			sysfs(rtcAlarm, "+"+strconv.Itoa(testWake))
		}
		s := time.Now().Round(0) // the wall clock: Go's own stops while the Kobo is suspended
		err := sysfs("/sys/power/state", "mem")
		sysfs("/sys/power/state-extended", "0")
		time.Sleep(100 * time.Millisecond)
		if err != nil {
			// a driver not ready: the screen's, while the panel stays powered a moment after the last refresh
			// ("hwtcon ... xon off timer pending", 2026-10-30), or the battery's, while its last reading is over 30
			// min old (2026-12-17: gaugeRead). Its reading asked for, and tried again: soon, then each minute after
			// five refusals, a press still waking. Refused for 30 min, the Kobo is restarted, which clears the battery's
			// driver (2026-12-17): awake behind the sleep screen it would run flat (13-15 December, ~55 h).
			gaugeRead()
			if refused == 0 {
				refusedSince = s
			}
			refused++
			if time.Now().Round(0).Sub(refusedSince) >= 30*time.Minute {
				fmt.Printf("  suspend refused for 30 min (%v): restarting the Kobo\n", err)
				d.Usage("restart", "")
				restart()
				<-power // only if the restart failed: awake until a press
				break
			}
			wait := 3 * time.Second
			if refused > 5 {
				wait = time.Minute
			}
			fmt.Printf("  suspend refused (%v), again in %.0f s\n", err, wait.Seconds())
			select {
			case <-power:
			case <-time.After(wait):
				continue
			}
			break
		}
		refused = 0
		fmt.Printf("  suspended for %.0f s\n", time.Now().Round(0).Sub(s).Seconds())
		if testWake > 0 {
			fmt.Println("  woken by the test's alarm")
			break
		}
		select {
		case <-power:
		case <-time.After(15 * time.Second):
			wakes++
			continue
		}
		break
	}
	t = time.Now()
	d.Screen.Clean() // white first: the sleep screen, left for hours, does not stay behind the page
	d.Screen.Restore(back)
	setLight(lit)
	chargeLight()
	fmt.Printf("awake: page back in %.0f ms\n", ms(t))
	d.Usage("wake", fmt.Sprintf(" asleep=%d wifi=%s", int(time.Now().Round(0).Sub(slept).Seconds()), map[bool]string{true: "on", false: "off"}[wifi]))
}

// gaugeRead asks the battery's driver for a reading now (bd71827-power on firmware 6: a delay in ms written to its
// gauge file schedules one; one already scheduled is left as it is). Kobo's kernel source (drivers/power/supply/
// bd71827-power.c, read 2026-12-17): the driver refuses a suspend while its last reading is over 30 min old, and a
// reading that fails schedules no next one, so on battery its suspends are refused until a charger, a restart or this
// (13-15 December: the readings stuck, every suspend refused, the Kobo awake until flat; 2026-12-17, readings stopped
// by hand: refused once, this, then suspended).
func gaugeRead() {
	files, _ := filepath.Glob(hw("/sys/class/power_supply/*/gauge"))
	for _, f := range files {
		if err := sysfs(f, "0"); err != nil {
			fmt.Printf("  battery reading not asked for: %v\n", err)
		}
	}
}

// restart writes what is pending and restarts the Kobo, into Kobo's interface; it returns only if that failed. The
// place in a book is already on disk (written at each turn).
func restart() {
	syscall.Sync()
	if err := exec.Command("reboot").Run(); err != nil {
		fmt.Printf("  restart failed: %v\n", err)
		return
	}
	select {} // the system is going down
}

// SoundSink is the GStreamer element the narration's player ends in (reader/booksink.go), and what its environment needs.
// On the Kobo (firmware 6) PulseAudio's, in system mode: its socket named, since the reader is no PulseAudio user
// (2026-11-11: a test tone and the player's own line heard through Bluetooth headphones); the headphones' sink is the
// default once they connect (Kobo's module-switch-on-connect). 4.x's was MediaTek's mtkbtmwrpcaudiosink.
func (d *Device) SoundSink() (element string, env []string) {
	return "pulsesink", []string{"PULSE_SERVER=unix:/var/run/pulse/native"}
}
