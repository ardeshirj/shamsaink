# 23 — A large library (2026-12-08)

**Question:** what does a library of 1,000 books cost the reader, on the Kobo Libra Colour and the Kindle Paperwhite
11, and where does the time go?

**Outcome: two changes, built and timed on both devices (2026-12-08).** Every time the library was shown (the start,
back from a book, after a download or a change), the scan hashed every book again: **4.5 s on the Kobo and 22 s on the
Kindle for 1,000 books**, 12.7 s on the Kobo with the file cache emptied. Now a file whose path, size and time are
unchanged keeps its hash (`library.Scan`, `unchanged`), and the shelf lists `places/` once instead of looking for each
book's two files (`library.Shelf`). For 1,000 books, the library's scan and shelf together:

| | Kobo, warm | Kobo, cache emptied | Kindle, warm | Kindle, cache emptied |
|---|---|---|---|---|
| Before | 4.5 s | 13.2 s | 23.2 s | 23.0 s |
| After | **0.15 s** | **0.53 s** | **0.47 s** | **1.2 s** |

## The books

`reader/cmd/makelib` (`makelib make DIR N [SEED]`) makes N EPUBs of made-up words (random letters: nobody's text),
the same books for the same seed, never committed (an `out/` folder, or a folder of the device's own):

- Farsi, English, Arabic, Hebrew, Urdu; a fifth EPUB 2; titles from one word to twenty;
- 80% with a cover, most at FarsiEPUB's size (1600×2589), some 500 px wide, a tenth noisy and near the 2 MB cap;
- 1% narrated (a SMIL, 30–80 MB of made-up audio, stored); books spread over `books/` and four source folders; 1%
  exact copies in `books/copies/`.

1,000 books: 1,308 MB. Made on the device itself (copying 1.3 GB over Wi-Fi is slower): 16 min on the Kobo, 31 min on
the Kindle. Each book is written as it is made: the first try held one in memory, and a narrated one (twice 80 MB)
ran the Kindle (about 170 MB free) out of memory.

`makelib time DIR` times the library's own code as the reader calls it (`library.Scan`, `library.Shelf`,
`library.MakeCover`): the first scan with no `library.json`, the scan again, the shelf with a tenth of the books
opened (a place file each, one in fifty marked finished), 20 covers made. `makelib scan DIR [rehash]` times the scan
and shelf alone, `library.json` kept; `rehash` forgets its sizes first, so every file is hashed, as before. "Cache
emptied": `sync; echo 3 > /proc/sys/vm/drop_caches` just before, as after a reboot.

## Before

| 1,000 books | Kobo | Kindle |
|---|---|---|
| First scan (every book's metadata read; once) | 10.2 s | 27.4 s |
| Scan again, warm | 4.5 s | 21.7–22.4 s |
| Scan again, cache emptied | 12.1–13.0 s | 21.5–21.8 s |
| Shelf, warm | 21–37 ms | 0.46–0.92 s |
| Shelf, cache emptied | 0.53 s | 1.24 s |
| `library.json` | 307 KB | 349 KB |
| A cover made (background, once) | 0.38 s | 0.82 s |
| A cover kept (`covers/HASH.rgb`) | 333 KB | 333 KB |

On the Mac (Docker, for the shape only; its file sharing is slow and its cache too small for 3,000): 250 books 71 ms a
scan, 1,000 0.45 s, 3,000 2.6–3.5 s.

**Where the scan's time went: SHA-256.** `library.Hash` reads 128 KB of each book (its first and last 64 KB): 128 MB
for 1,000 books. On the Kobo, busybox's `sha256sum` takes 2.8 s for 128 MB, `md5sum` 1.2 s; reading them from the file
cache 0.02 s. The Kobo's chip has SHA-2 and CRC32 instructions (`/proc/cpuinfo`: `sha2 crc32`), but the reader is
built for 32-bit ARM (`GOARCH=arm`), where Go does not use them. On the Kindle the cache made no difference (21.7 s
warm, 21.8 s emptied): its CPU, and its storage through FUSE.

**The shelf:** for each book a stat of `places/ID.place` and a read of `places/ID.mark`, 2,000 lookups for 1,000
books, most for files that are not there. On the Kindle a lookup through its storage (`/mnt/us` is `fuse.fsp`, not
vfat as on the Kobo) costs about as much found or not.

## After

| 1,000 books | Kobo | Kindle |
|---|---|---|
| Scan, warm | 0.14 s | 0.33–0.39 s |
| Scan, cache emptied | 0.36–0.44 s | 0.91–0.93 s |
| Scan just after a reboot (Kobo) | 0.38 s | — |
| The first scan after the change (every file hashed once, to keep its size and time) | 4.5 s | about 22 s |
| Shelf, warm | 15 ms | 0.12 s |
| Shelf, cache emptied | 0.13 s | 0.29 s |

The 9 exact copies are still hashed every scan (only the path opened keeps its size and time): a few ms.

## What was decided, and why

**The hash stays the book's identity; it is only not made again for a file unchanged** (the maintainer, 2026-12-08).
Considered:

- **The path as the book's key:** as fast, but a book moved or renamed (Calibre's folders, tidying over USB) would be
  a new book, its place and highlights lost, and copies no longer found as one book.
- **A cheaper hash, the ZIP's central directory alone** (a few KB at its end, every part's CRC32 and size): as good
  an identity, 10–30 times less to hash, but every book's hash changes once (caches and covers made again) and the
  shell recipe in `docs/devices/kobo/README.md` with it. Only worth it if the first scan of a large library (10 s on
  the Kobo, 27 s on the Kindle, hashing about a third of it) bothers readers.
- **The time kept in UTC, or the storage mounted with `tz=UTC`:** the time kept is already UTC (Unix seconds); what
  varies is the kernel's reading of FAT's local time, made with the timezone it has when asked (the Kobo's mount gives
  none). The mount is the device's own (Nickel's, Amazon's), and setting the kernel's timezone ourselves would change
  the whole device's clock.

**The rule:** the same path, the same size, and the same time or one a whole number of hours from it, up to 14 (a
timezone or summer time read differently). A file changed with its size kept and its time moved by exactly whole hours
is not seen; its entry removed from `library.json` hashes it again.

**The reboot:** the Kobo rebooted at 18:04 UTC (zone America/Los_Angeles); a book's time read `1773705600` before and
after, and the scan after hashed only the copies. The 8 hours of 2026-11-05 did not come back; the rule covers them
(`TestHashOnlyChanged`: −8 h, +1 h, +14 h kept; 1 s, 90 min, 15 h hashed).

## Not done

- **Covers:** 333 KB each, so 1,000 books with covers keep about 270 MB in `covers/` (experiment 19's colour covers);
  made in the background at 0.4–0.8 s each, about 5 min (Kobo) to 11 min (Kindle) for 800 covers, the processor busy
  meanwhile. Not timed with the library in use.
- **The reader itself with 1,000 books:** the library's layout and drawing, a page turn of the library, a filter and
  sort, memory (`perf/`, a scenario against this library). The scan and shelf timed here are the parts that grew with
  the books; the layout's tiles are made for the books of the filter shown.
- **The first scan of a large library** (10 s, 27 s): once, when the books are first copied in.
