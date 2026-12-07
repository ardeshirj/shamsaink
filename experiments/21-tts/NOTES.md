# 21 — A voice on the device for any book (text-to-speech) (2026-12-07)

**Question** (from FarsiEPUB's `tts` session): can ShamsaInk read any book aloud with a voice running on the device,
beside the recorded narration it plays for narrated books? FarsiEPUB's idea: ship its spoken form inside the EPUB
(`ssml:ph` on word spans, or a PLS lexicon) so a cheap voice on the device only has to make the sound.

**Outcome: not added, closed after step 1 (the maintainer, 2026-12-07).** By ear, the voices that run on the device
are far below the recorded narration: espeak-ng is robotic, Piper much better but still clearly a step down, and not
real time on the Kobo. Read-along is one of the reader's strengths; a second-rate voice behind the same Listen button
would weaken it, and getting Piper real time (a newer runtime, int8, perhaps a smaller voice trained for it) is real
work for a voice that would still be second-rate. **Any book read aloud goes the other way:** narration made off the
device (FarsiEPUB's pipeline or another tool on a computer), as a narrated EPUB with its SMIL, which the reader already
plays with no new code; there the voice can be any, the spoken form reviewed, the reader stays small and the battery
untouched. Had it gone ahead, the voice would have been an add-on (downloaded or copied over USB) so the package
stays small, the same on every device, not a device's own.

## The devices' own voices
- **Kindle:** VoiceView and Assistive Reader speak English, French, German, Italian, Portuguese and Spanish: no
  Farsi. (The Kindle itself not looked at: it was asleep.)
- **Kobo, firmware 6:** espeak-ng 1.51 (`/usr/bin/espeak-ng`, voices `fa`, `persian-mb-ir1`, `fa-latn`) and
  speech-dispatcher, running from boot with its espeak-ng module; `libnickel` links Qt 6's TextToSpeech, so it is
  Kobo's screen reader's voice. Usable as Kobo's own program, run as a command, but the Kobo's alone.

## The candidates
| | espeak-ng | Piper's Farsi voices | Meta's MMS-TTS (`fas`) |
|---|---|---|---|
| Licence | GPL-3: a separate program, never linked | voices: data CC0 for amir, ganji, ganji_adabi, reza_ibrahim; gyro "see URL"; magnoliasis none. Engine: piper1 GPL-3 (espeak-ng inside), the 2023 build MIT | CC-BY-NC: out |
| Size | small | six voices, all "medium", ~63 MB each (float), 22.05 kHz | ~2× Piper |
| Input | text, or its own phoneme notation | espeak-ng IPA, through each voice's phoneme map | letters only |
| Word timings | its library's word events | not in the voices as published; the model's phoneme durations, if exported as an output | not looked at |

The voices trained with piper1 (amir, ganji, reza_ibrahim) have phonemes of more than one letter (`aɪ`), which the
2023 runtime refuses ("Phonemes must be one codepoint"); only gyro loads in it.

## Speed on the Kobo (Libra Colour, ShamsaInk running, Nickel stopped)
Piper's 2023 ARMv7 build (onnxruntime 1.14), gyro, 12 s of Farsi (our own text):

| | time for 12 s of speech | per second of speech |
|---|---|---|
| Piper, one core (as the reader runs) | 42 s | 3.5 s |
| Piper, two cores | 25 s | 2.0 s |
| Piper, two cores, less its 5–7 s load | — | ~1.5 s |
| espeak-ng (the Kobo's) | 0.14 s | 0.01 s |

The same Piper on one core of the Mac (arm64 container): 1 s, 0.08 s a second of speech. About 110 MB of RAM for
Piper and a voice in `/tmp`. The Kindle's cores are the same kind at about half the clock: Piper there ~2× slower.

## Step 1: by ear, and the spoken form
`listen.sh` (`listen.py` in a container: espeak-ng, piper-tts 1.9.0 from PyPI, ffmpeg) makes `out/index.html`, local
and ignored: paragraphs of FarsiEPUB's *Buried Alive* (default `p037-10`, `p093-20`, `p113-22`, many spoken-form
changes) as printed and as their spoken form, through espeak-ng and five Piper voices, beside the recorded narration
(ElevenLabs, Roya), and the words the spoken form changed with espeak-ng's phonemes for each.
- **The spoken form helps where it acts:** its ezafe marks are read (sarnevesht → sarneveshte, afkar → afkare), its
  joins and spaces give the right words (be nazar, be dast).
- **It leaves the short vowels inside words to espeak-ng's dictionary, which guesses some wrong:** «جلو» read
  "jolo" (jelow), «پستی» "posti" (pasti), printed or spoken. Piper takes its phonemes from espeak-ng, so the same.
  A voice on the device would have needed the spoken form fully vowelled, or phonemes (`ssml:ph`) on such words; a
  PLS lexicon (one pronunciation per spelling) cannot settle homographs or ezafe.

## Not done (steps dropped)
Sizes as an add-on, a newer runtime and int8 on the Kobo, word timings, battery (`current_now` each second over 10
minutes of listening against the recorded narration). To pick up from here if a Farsi voice of narration quality ever
runs in real time on these devices.
