"""Step 1: a few paragraphs of a narrated FarsiEPUB book, as printed and as their spoken form, through espeak-ng and
Piper's Farsi voices, beside the book's recorded narration, on one listening page (out/index.html, local only).

Runs in the container started by listen.sh: BOOK is the book's work folder in FarsiEPUB's pipeline (its narrated EPUB
and narration/spoken.json), mounted read-only at /book; the voices are in out/cache, Piper's 2023 arm64 build
(its espeak-ng, for the phonemes shown) too; Piper itself is piper-tts from PyPI.
"""
import html, json, os, re, subprocess, sys, zipfile

OUT = "/x/out"
IDS = sys.argv[1].split(",")
VOICES = ["amir", "ganji", "ganji_adabi", "reza_ibrahim", "gyro"]  # licence-clean data except gyro (unclear): heard only
EPUB = "/book/" + os.environ["EPUB"]


def run(cmd, **kw):
    subprocess.run(cmd, check=True, **kw)


def clips(z):
    """Each paragraph id's clip in the narrated EPUB: (audio file inside the EPUB, begin s, end s)."""
    out = {}
    for n in z.namelist():
        if not n.endswith(".smil"):
            continue
        base = os.path.dirname(n)
        for m in re.finditer(r"<par[^>]*>.*?</par>", z.read(n).decode(), re.S):
            t = re.search(r'src="[^"]*#([^"]+)"', m.group(0))
            a = re.search(r'<audio[^>]*src="([^"]+)"[^>]*clipBegin="([\d.]+)s?"[^>]*clipEnd="([\d.]+)s?"', m.group(0))
            if t and a:
                out[t.group(1)] = (os.path.normpath(os.path.join(base, a.group(1))), float(a.group(2)), float(a.group(3)))
    return out


def ipa(text):
    return subprocess.run(["/piper/espeak-ng", "--path=/piper", "-v", "fa", "-q", "--ipa"], input=text,
                          capture_output=True, text=True, check=True).stdout.strip()


def main():
    spoken = json.load(open("/book/narration/spoken.json"))
    z = zipfile.ZipFile(EPUB)
    where = clips(z)
    os.makedirs(f"{OUT}/sound", exist_ok=True)
    rows = []
    for pid in IDS:
        p = spoken[pid]
        sounds = []
        src, b, e = where[pid]
        tmp = f"/tmp/{os.path.basename(src)}"
        open(tmp, "wb").write(z.read(src))
        run(["ffmpeg", "-loglevel", "error", "-y", "-i", tmp, "-ss", str(b), "-to", str(e), "-q:a", "4",
             f"{OUT}/sound/{pid}-recorded.mp3"])
        sounds.append(("Recorded narration (ElevenLabs, from the spoken form)", f"sound/{pid}-recorded.mp3"))
        for form in ("print", "spoken"):
            text = p[form]
            name = f"{pid}-espeak-{form}"
            run(["/piper/espeak-ng", "--path=/piper", "-v", "fa", "-w", f"/tmp/{name}.wav", text])
            run(["ffmpeg", "-loglevel", "error", "-y", "-i", f"/tmp/{name}.wav", "-q:a", "4", f"{OUT}/sound/{name}.mp3"])
            sounds.append((f"espeak-ng, {form}", f"sound/{name}.mp3"))
            for v in VOICES:
                name = f"{pid}-piper-{v}-{form}"
                # piper1 (piper-tts): the voices trained with it have phonemes of more than one letter, which the
                # 2023 runtime refuses ("Phonemes must be one codepoint")
                run(["python3", "-m", "piper", "-m", f"/x/out/cache/fa_IR-{v}-medium.onnx", "-f", f"/tmp/{name}.wav"],
                    input=text.encode(), stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
                run(["ffmpeg", "-loglevel", "error", "-y", "-i", f"/tmp/{name}.wav", "-q:a", "4",
                     f"{OUT}/sound/{name}.mp3"])
                sounds.append((f"Piper {v}, {form}", f"sound/{name}.mp3"))
        changes = [(a, c, ipa(a), ipa(c)) for a, c in p["changes"]]
        rows.append((pid, p, sounds, changes))
        print(pid, "done", flush=True)
    page(rows)


def page(rows):
    h = ['<!DOCTYPE html><html lang="en"><meta charset="utf-8"><title>21: voices, by ear</title><style>'
         "body{font:15px system-ui;max-width:60em;margin:2em auto;padding:0 1em}"
         ".fa{font-size:20px;line-height:1.9}td,th{padding:.2em .6em;vertical-align:middle;text-align:start}"
         "table{border-collapse:collapse}tr:nth-child(even){background:#f3f3f3}audio{height:2em}"
         "</style><h1>Experiment 21, step 1: the voices by ear</h1>"
         "<p>Each paragraph: the recorded narration, then espeak-ng and Piper's Farsi voices, first as printed, "
         "then as the spoken form (FarsiEPUB's: joins, spaces and ezafe marks). The table under each shows the "
         "words the spoken form changed and what espeak-ng's Farsi rules make of them (Piper reads its phonemes "
         "the same way). gyro's data licence is unclear: heard only.</p>"]
    for pid, p, sounds, changes in rows:
        h.append(f"<h2>{pid}</h2>")
        for form in ("print", "spoken"):
            h.append(f'<p><b>{form}</b></p><p class="fa" dir="rtl" lang="fa">{html.escape(p[form])}</p>')
        h.append("<table>")
        for label, f in sounds:
            h.append(f'<tr><td>{html.escape(label)}</td><td><audio controls preload="none" src="{f}"></audio></td></tr>')
        h.append('</table><h3>What the spoken form changed</h3><table><tr><th>printed</th><th>spoken</th>'
                 "<th>espeak-ng, printed</th><th>espeak-ng, spoken</th></tr>")
        for a, c, ia, ic in changes:
            h.append(f'<tr><td class="fa" dir="rtl" lang="fa">{html.escape(a)}</td>'
                     f'<td class="fa" dir="rtl" lang="fa">{html.escape(c)}</td><td dir="ltr">{html.escape(ia)}</td>'
                     f'<td dir="ltr">{html.escape(ic)}</td></tr>')
        h.append("</table>")
    open(f"{OUT}/index.html", "w").write("\n".join(h))


main()
