# The design system (2026-10-31)

The reader's look, components, screens and the flow between them are **data**, in `reader/design/spec/` (YAML), held
against the code by checks that need no device. Started with the dock and Light; Text and Contents followed, then the library with its menus and the book's menus, and the highlight menu; the other screens move in one at a time.

| Layer | Files | Says |
|---|---|---|
| Tokens | `tokens.yaml` | the CSS variables (`--ink`, `--line`, ...) and the panel font size and margin, **the one place they are set**; `make design-update` writes them into `ui.css` (between its `generated` markers) and `ui/tokens_gen.go`. Also the layers (page, screen, topbar, dock, panel, overlay) |
| Device | `devices/*.yaml` | resolution, ppi, waveforms, the smallest tap target (mm) and the reader's slack round a button, the fonts |
| Component | `components/*.yaml` | purpose, its template in `components.html`, the ids it registers, states, right-to-left, size in the CSS, refresh (waveform, region) |
| Page buttons | `buttons.yaml` | named maps of the four gestures (press and hold, forward and back); a device with `page_buttons: true` needs a map on every screen |
| Screen | `screens/*.yaml` | layer, template, each control (component, `goto` another screen or `act`), how it is entered (gesture, from which screen) and left (`dismiss`), its words |

`go test ./design` (`TestSpecInStepWithUI`) fails when any of these disagree with `reader/ui`:
tokens vs `ui.css :root`; a component's `{{define}}` and its size rule; every target at least the device's minimum in mm
(box + slack, from ppi); a refresh waveform the device has;  icons in the icon font; words in both tables; every `goto` leads to a
screen; every screen can be entered, left, and reached from `reading`. `TestValidateCatches` checks that each check bites.
The filters and sorts the spec lists are checked against `library.Filters` and `library.Sorts`. Unknown YAML keys are errors. `status: planned` screens are in the flow but their templates are not yet held to it.

**Controls are checked against what the renderer drew** (`TestControlsAreWhatIsDrawn`, `design.CheckControls`): the buttons found on a
screen's renders (every state and language) must be exactly the controls the spec declares for it, a dynamic one (a list's
rows `e0`, `e1`, ...) by its prefix, a box the engine uses (`internal`) apart. Not by reading the templates' text. Each
component has a `role` (button, slider, tab, menuitem, switch, ...): what a control is to a user or a test, so a test can say
"the menuitem Contents" and not a position.

**Renders** (`reader/ui/design_render_test.go`; compared by `make test`, kept anew by `make design-update`): every built screen of the spec is drawn for each device
profile and language (the spec's screens each have cases in `designRenders`; a built screen without one fails
`TestEveryScreen...`) and compared pixel by pixel with the render kept in `reader/design/golden/DEVICE/`. They are drawn
with the fonts of `reader/fonts` (other fonts draw other letters), from invented books, never a real book's text.
A case's languages (2026-12-07, the interface in English, the dock in the book's language): **English and Farsi**
(`enFa`) for each case of what a book draws in its own language (the dock, its tabs, Text, Listen, the contents, the
book's notices; the highlight menu, for now), at least the first; further cases may be English only (`en`) where they
show what the language does not change. Every other screen (the library, the catalogues, the bar and their panels) is
English only, marked `english: true` in its spec, and its words are in the English table alone. English is never
mirrored (2026-11-22; English mirrored, `en-rtl`, from 11-12): a right-to-left book in English has its own parts right
to left, kept as cases of their own (the dock's and contents' `rtl-book`).
**Components are drawn too** (2026-11-23, `reader/ui/component_render_test.go`): each one made from `components.html`
alone, in each of its states (`templates/samples.html`, English and Farsi), kept in `golden/DEVICE/components/` and
compared like the screens; one with a template and no samples fails `TestEveryComponentIsRendered`. On the page the
components are tiles as the screens are: what each is, the screens that use it, its samples. A screen's render of a
design not built yet is listed in its spec's `planned:` and tagged so on the page, the rest *built*. When a planned design is built,
its renders join the built ones (the `planned:` list goes), the screens and renders it replaces are removed in the same
commit (a second dropdown's menu when Browse takes its place), and the built screen's renders are drawn anew: the page
shows the reader as it is and what is planned, never an old design beside its replacement; git keeps the old ones.
Beside each picture is a `.json` with where every button is (`placement: screen`: on the screen, panels placed as the reader places
them, under the real bar; `relative`: on a panel hung by a row or by words), compared exactly like the picture. The device tool reads them to
tap a control by name.

A change to a token, a template or the CSS shows as the screens it changed (`make design-update` writes the tokens first, so a new value in `tokens.yaml` reaches the drawings); `make design-update GOLDEN=update` keeps the new ones, and the
diff of the PNGs is the review.

**The page** (`docs/design/system.html`, written by `make design-update` from the spec and the kept renders; `TestSiteUpToDate`
fails when it is stale): principles and rules (`spec/principles.yaml`, each with what keeps it), tokens, devices,
components, the flow, every screen with its controls and renders (at a third of their size), and the page buttons. It
is the thing to look at (it replaced the first browser sketch of the layouts, which is gone); open it in a browser.

**CI** (`.github/workflows/ci.yml`, on every push): gofmt, vet and `go test ./design/...`: the spec against the templates,
CSS, words and icons, the flow, and the generated files fresh. The renders need the engine's library (built with Rust)
and the fonts folder, so `make test` and `make design-update` run on the Mac; a CI job for them needs the engine built and cached first.

**On a device** (`make kobo-check`, `reader/cmd/devtest`, read-only over `ssh`): the device held against its profile: screen size,
the framebuffer's stride and depth, the touch screen's node and name, every font by hash against the folder the renders
are drawn with, the reader installed (and whether it is the latest local build). How to reach each device
(`ssh` host, folders, touch node and its turn, stride) is in `e2e/devices.yaml`, keyed by the profile's name: the spec says what a device
must be, the tool how to reach it. First run on the Kobo Libra Colour (2026-10-31): all agree, and the fonts on it are the
renders' files.

**The walk** (`e2e/scenarios/walk-fa.txt`, `reader/cmd/devtest/walk.go`; 2026-11-06) holds the device against the design
from the spec itself: every built screen the spec reaches (its `enter:` gestures, the controls' `goto` and `replace`,
`when:`, `dismiss:`), from the library and from a book's page, opened, its kept render's buttons checked for ink where
the render says they are, closed the way the spec says, and the screen as it was. Nothing in it names a screen: one added
to the spec is walked the next time, and `make check` fails if the walk has no way to it. It runs on the simulated Kobo
(`make e2e-sim`) and on the Kobo (`make e2e SCENARIO=e2e/scenarios/walk-fa.txt`): 17 routes, 16 screens. Before it (2026-11-01
to 11-05) a smoke test and a flow walked by hand-written Go did the same in part (`make kobo-smoke`, `kobo-flow`,
`kobo-flow-book`, removed 2026-11-06). How it fits with the scenarios: `docs/TESTING.md`, section 6.

To change the interface: change the spec first, then the template; the test says what is out of step.

## What came from the first sketch

The design started as a browser sketch, `docs/layouts/` (2026-10-30). It was dropped (2026-11-01) once the spec held what it was
for; it is in git, at `e4ba57e` and before, as `docs/design/sketches/`.

| What the sketch had | Where it is now |
|---|---|
| Principles (page alone, controls to the hand, only what the device has, buttons too, one bar, refresh what changed) | `spec/principles.yaml`, each with what keeps it, shown on the page. The device-only rule as `requires:` on a control, checked against the profile: to come |
| The rules (out is the page, two levels at most, a way back after a jump) | checks: no panel opens a panel; every `dismiss` is a tap off or a control going to the page. A way back after a jump: to come |
| The page buttons' map | `buttons.yaml`, a map named on each screen (the reader does not read the buttons yet: design only) |
| Screens that are built (library, reading and the dock, Contents, Text, Light, the bar, menus) | the spec and their renders, on the page |
| `components.html` (states as drawn) | the components and the renders of each state, on the page |
| Screens not built (the glance, word panel, footnotes, listening and its player, Sound, landscape, the keyboard, covers) | kept in `docs/design/TODO.md`, local and untracked (2026-11-20). A screen is specified when it is decided on and built: its spec first (purpose, how it is entered and left, controls), then its template, then `make design-update` says what is out of step |

Actions are `goto` (another screen, a new level), `replace` (a panel swapped in place for another of the same layer: Settings in the menu's place, Details in a book's menu) and `act` (does something and stays). The app starts at the screen marked `entry` (the library); every way out of a panel lands on the one marked `page`.

**Scenarios** (`make e2e`, `reader/cmd/devtest`, `scenario.go`; the Python `run.py` is gone): a file of steps by control name (`tap dock
contents`, `tap contents e7`, `turn forward`, `tap-menu hl-make`, `hold`, `expect`, `snap`, `close`), for the paths that are a book's, not the
spec's. `e2e/scenarios/basics.txt`: a jump, pages, a highlight made and removed through its menu, Back, the book left. The highlight menu's entries
are found by the position the reader logs (`highlight menu: ... at X,Y`) plus the kept relative boxes. Snapshots are compared byte for byte
(the clock's strip aside) with references a run with `SAVE=1` keeps in `e2e/out/` (drawn from a book: not committed).

**Refresh** (2026-11-01): a part of the screen (a panel, a sheet, a menu, a bar icon) is sent with GL16, a partial update that touches only
that area; REAGL is a full update on the Kobo's driver and blinks. A whole screen keeps REAGL for a page turn; it flashes (GC16) only
where everything changes: waking (white, then the page), a book's first page (the loading screen before it without a flash), Clean screen, Dark mode, the splash. The rule is in `device.Screen.ShowPart`.
**Settings** the reader keeps (the library's Settings panel and the Light panel): the interface language, **Sleep after** (5 to 60 minutes, or
never; the reader puts the Kobo to sleep as the power button does; the choices are `device.SleepMinutes`, held against the spec by a test) and **Dark
mode** (the Light panel's button, filled when on: the driver inverts every grey it writes, so the page, bar and panels invert together; colour pictures and the splash do not).

**Still to do** (the plan, stage 6): the device-only rule
as `requires:` on a control; a profile for the Kindle. The unbuilt screens are specified when they are built (above).
