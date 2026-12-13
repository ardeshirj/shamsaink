// The Blitz engine's C interface (src/capi.rs), for Go through cgo.
#ifndef BLITZ_ENGINE_H
#define BLITZ_ENGINE_H

#include <stddef.h>
#include <stdint.h>

typedef struct Book Book;
typedef struct Fonts Fonts;

// The reader's file callback: call be_buf_put(dst, ...) with the file's bytes, or not at all if there is none.
typedef void (*be_read_fn)(uintptr_t ctx, const uint8_t *path, size_t path_len, void *dst);
void be_buf_put(void *dst, const uint8_t *data, size_t len);

Book *be_open(be_read_fn read, uintptr_t ctx, const uint8_t *const *spine, const size_t *spine_len, size_t n,
              uint32_t width, uint32_t height, uint32_t margin, float font_size);
// Opening as experiment 08 does: the reader lays out the document it opens at, then the rest, and keeps a cache file.
Fonts *be_fonts(const uint8_t *dir, size_t dir_len);  // fallback fonts in a folder, read once; Mono, Serif, Sans in the name
void be_fonts_free(Fonts *f);                         // books made with it keep their own copy
Book *be_new(be_read_fn read, uintptr_t ctx, const uint8_t *const *spine, const size_t *spine_len, size_t n,
             const Fonts *fonts /* or NULL */, uint32_t width, uint32_t height, uint32_t margin, float font_size,
             float line_height /* 0: the book's */, const uint8_t *lang, size_t lang_len /* the book's language */);
void be_fixed(Book *b, float soften);  // a fixed-layout book: each document a page fitted to the screen; pictures softened (0: not); before be_layout
void be_rtl(Book *b);  // read right to left where a document's root states no direction; before be_layout
void be_layout(Book *b, size_t doc, size_t *first, size_t *last);  // lays out document doc: its pages are [first, last)
int32_t be_failed(Book *b, size_t doc);  // 1 if document doc's layout panicked: skipped, no pages (Book::load)
int be_layout_next(Book *b);                          // paginates the next document not paginated yet: 1, or 0 if all are
uint8_t *be_save(Book *b, size_t *len);               // the cache (free with be_bytes_free); NULL until all are paginated
void be_bytes_free(uint8_t *ptr, size_t len);
int be_restore(Book *b, const uint8_t *data, size_t len);  // a cache on a book just made: 1 restored, 0 refused
size_t be_pages(Book *b);
void be_page_info(Book *b, size_t page, size_t *doc, size_t *lines);
void be_draw(Book *b, size_t page, uint8_t *out);  // width*height bytes of 8-bit grey
size_t be_too_large(Book *b, int32_t *rects, size_t max);  // the page last drawn's pictures too large to decode: 4 ints each (left, top, right, bottom)
int be_draw_colour(Book *b, size_t page, uint8_t *out, uint8_t *rgb);  // and its colours, 3 bytes a pixel: 1 if any
float be_line_spacing(Book *b, size_t doc);           // doc's most common line height over the text size (0: no text)
int64_t be_find(Book *b, size_t doc, const uint8_t *id, size_t id_len, int32_t *rects, size_t max, size_t *n);
// be_find, but a paragraph gives its text's line boxes, one a line (what read-along marks)
int64_t be_find_lines(Book *b, size_t doc, const uint8_t *id, size_t id_len, int32_t *rects, size_t max, size_t *n);
int64_t be_find_lines_all(Book *b, size_t doc, const uint8_t *id, size_t id_len, int32_t *out, size_t max, size_t *n);
// the words on a page: block, start, end, left, top, right, bottom each, up to max; returns how many there are
size_t be_words(Book *b, size_t page, int32_t *words, size_t max);
// what a tap on a page can do, a line a box: kind (audio, link), left, top, right, bottom, URL, epub:type, tab-separated;
// len bytes, free with be_bytes_free
uint8_t *be_hits(Book *b, size_t page, size_t *len);
// doc's text from (block, byte) to (block, byte), UTF-8, len bytes; free with be_bytes_free
uint8_t *be_text(Book *b, size_t doc, uint32_t b0, uint32_t s0, uint32_t b1, uint32_t s1, size_t *len);
void be_close(Book *b);

typedef struct Audio Audio;
Audio *be_audio_open(const uint8_t *data, size_t len);  // an MP3's bytes (copied); NULL if not decodable
uint32_t be_audio_rate(const Audio *a);                 // samples per second, per channel
uint32_t be_audio_channels(const Audio *a);             // channels; the samples come interleaved
double be_audio_seek(Audio *a, double secs);            // seeks to secs: the time reached, or -1
size_t be_audio_read(Audio *a, int16_t *out, size_t max);  // up to max samples into out; 0 at the end
void be_audio_close(Audio *a);

#endif
