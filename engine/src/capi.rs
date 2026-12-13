//! The C interface, for the Go reader (cgo; engine/go). Go reads the book (readium/go-toolkit) and
//! answers file requests through a callback; this side keeps the laid-out book behind an opaque handle; Go owns the
//! page buffers. See blitz_engine.h.

use crate::{Book, Options, Source, fallback_fonts};
use crate::audio::Audio;
use std::ffi::c_void;
use std::sync::Arc;

/// Asks the reader for a file: it calls `be_buf_put(dst, ...)` with the bytes, or nothing if there is no such file.
pub type ReadFn = unsafe extern "C" fn(ctx: usize, path: *const u8, path_len: usize, dst: *mut c_void);

struct Callback {
    read: ReadFn,
    ctx: usize,
}

// The callback is only called on the thread that opened or draws the book.
unsafe impl Send for Callback {}
unsafe impl Sync for Callback {}

impl Source for Callback {
    fn read(&self, path: &str) -> Option<Vec<u8>> {
        let mut buf: Option<Vec<u8>> = None;
        unsafe { (self.read)(self.ctx, path.as_ptr(), path.len(), &mut buf as *mut _ as *mut c_void) };
        buf
    }
}

/// Copies a file's bytes into the buffer a ReadFn was given.
///
/// # Safety
/// `dst` is the pointer the ReadFn received; `data` points to `len` readable bytes.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_buf_put(dst: *mut c_void, data: *const u8, len: usize) {
    let buf = unsafe { &mut *(dst as *mut Option<Vec<u8>>) };
    *buf = Some(if len == 0 { vec![] } else { unsafe { std::slice::from_raw_parts(data, len) }.to_vec() });
}

/// Runs f, a panic in it caught: across `extern "C"` it would end the reader (edition 2024). The panic's message is in
/// the log already (Rust's hook, stderr); `default` is returned and the reader carries on (review R4, 2026-12-12). A
/// document whose layout panics is skipped by Book::load itself; here the rest: a page that panics while drawn is
/// drawn white (the buffer is the reader's, and white is where nothing is drawn), a lookup finds nothing.
fn guard<T>(what: &str, default: T, f: impl FnOnce() -> T) -> T {
    match std::panic::catch_unwind(std::panic::AssertUnwindSafe(f)) {
        Ok(v) => v,
        Err(_) => {
            eprintln!("engine: {what} panicked: carried on");
            default
        }
    }
}

/// Fallback fonts read from a folder (see be_fonts).
pub struct Fonts(Vec<(&'static str, Vec<u8>)>);

unsafe fn spine_paths(spine: *const *const u8, spine_len: *const usize, n: usize) -> Vec<String> {
    (0..n)
        .map(|i| unsafe {
            let p = *spine.add(i);
            let l = *spine_len.add(i);
            String::from_utf8_lossy(std::slice::from_raw_parts(p, l)).into_owned()
        })
        .collect()
}

/// Reads the fonts in a folder (`dir`, `dir_len` bytes of UTF-8), each as the generic family its file name says
/// (Mono, Serif, Sans), once for every book of a long-running reader.
///
/// # Safety
/// `dir` has `dir_len` readable bytes.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_fonts(dir: *const u8, dir_len: usize) -> *mut Fonts {
    let dir = String::from_utf8_lossy(unsafe { std::slice::from_raw_parts(dir, dir_len) }).into_owned();
    Box::into_raw(Box::new(Fonts(fallback_fonts(&dir))))
}

/// # Safety
/// `f` comes from be_fonts and is not used afterwards (books made with it keep their own copy).
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_fonts_free(f: *mut Fonts) {
    if !f.is_null() {
        drop(unsafe { Box::from_raw(f) });
    }
}

/// Lays out the book. `spine` holds `n` paths (from the EPUB's root), each `spine_len[i]` bytes of UTF-8.
///
/// # Safety
/// The pointers must be valid for the lengths given; `read` must stay callable until be_close.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_open(
    read: ReadFn,
    ctx: usize,
    spine: *const *const u8,
    spine_len: *const usize,
    n: usize,
    width: u32,
    height: u32,
    margin: u32,
    font_size: f32,
) -> *mut Book {
    let paths = unsafe { spine_paths(spine, spine_len, n) };
    let opts = Options { width, height, margin, font_size, ..Options::default() };
    Box::into_raw(Box::new(Book::open(Arc::new(Callback { read, ctx }), &paths, opts)))
}

/// A book with nothing laid out (see be_layout), `fonts` for text the book's fonts lack (null: none). Arguments as
/// be_open.
///
/// # Safety
/// As be_open; `fonts` is null or from be_fonts; `lang` has `lang_len` bytes of UTF-8 (the book's language, BCP 47; may
/// be empty).
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_new(
    read: ReadFn,
    ctx: usize,
    spine: *const *const u8,
    spine_len: *const usize,
    n: usize,
    fonts: *const Fonts,
    width: u32,
    height: u32,
    margin: u32,
    font_size: f32,
    line_height: f32,
    lang: *const u8,
    lang_len: usize,
) -> *mut Book {
    let paths = unsafe { spine_paths(spine, spine_len, n) };
    let lang = if lang_len == 0 { String::new() } else { String::from_utf8_lossy(unsafe { std::slice::from_raw_parts(lang, lang_len) }).into_owned() };
    let script = crate::BookScript::from_lang(&lang);
    let opts = Options { width, height, margin, font_size, line_height, script, ..Options::default() };
    let fonts: &[(&str, Vec<u8>)] = if fonts.is_null() { &[] } else { &unsafe { &*fonts }.0 };
    Box::into_raw(Box::new(Book::new(Arc::new(Callback { read, ctx }), &paths, opts, fonts)))
}

/// Makes a book just made (be_new, nothing laid out or restored yet) a fixed-layout one: each document one page, at its
/// own viewport's size, scaled to fit the screen and centred; its pictures blurred by `soften` pixels once scaled (0:
/// not). Before be_layout and be_restore.
///
/// # Safety
/// `b` comes from be_new.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_fixed(b: *mut Book, soften: f32) {
    unsafe { &mut *b }.set_fixed(soften);
}

/// Makes a book just made (be_new) read right to left where a document states no direction of its own: its root set
/// right to left, as a browser default the book's `dir` and CSS override. Before be_layout and be_restore.
///
/// # Safety
/// `b` comes from be_new.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_rtl(b: *mut Book) {
    unsafe { &mut *b }.set_rtl();
}

/// Lays out spine document `doc` for the reader (paginating it the first time); its pages are [first, last). Page
/// numbers after it shift the first time: final once every document is paginated.
///
/// # Safety
/// `b` comes from be_new; `first` and `last` are writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_layout(b: *mut Book, doc: usize, first: *mut usize, last: *mut usize) {
    guard("be_layout", (), || {
        let r = unsafe { &mut *b }.layout(doc);
        unsafe {
            *first = r.start;
            *last = r.end;
        }
    })
}

/// Paginates one more spine document not paginated yet (the next in spine order), letting it go afterwards unless
/// the reader is using it: 1 if it did one, 0 if every document was already paginated.
///
/// # Safety
/// `b` comes from be_new.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_layout_next(b: *mut Book) -> i32 {
    guard("be_layout_next", 0, || {
        unsafe { &mut *b }.layout_next() as i32
    })
}

/// The book's cache (`len` bytes; free with be_bytes_free), or null if not every document is paginated yet. The
/// reader keeps it by the book's file.
///
/// # Safety
/// `b` comes from be_new; `len` is writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_save(b: *mut Book, len: *mut usize) -> *mut u8 {
    unsafe { *len = 0 };
    guard("be_save", std::ptr::null_mut(), || {
        match unsafe { &*b }.save() {
            Some(v) => {
                let s: Box<[u8]> = v.into_boxed_slice();
                unsafe { *len = s.len() };
                Box::into_raw(s) as *mut u8
            }
            None => {
                unsafe { *len = 0 };
                std::ptr::null_mut()
            }
        }
    })
}

/// # Safety
/// `ptr` and `len` are from be_save, not freed yet.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_bytes_free(ptr: *mut u8, len: usize) {
    if !ptr.is_null() {
        drop(unsafe { Box::from_raw(std::ptr::slice_from_raw_parts_mut(ptr, len)) });
    }
}

/// Takes a cache from be_save on a book just made by be_new: 1 if restored, 0 if refused (other settings, spine or
/// version, or damaged; the book is unchanged).
///
/// # Safety
/// `b` comes from be_new; `data` has `len` readable bytes.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_restore(b: *mut Book, data: *const u8, len: usize) -> i32 {
    guard("be_restore", 0, || {
        let data = if len == 0 { &[][..] } else { unsafe { std::slice::from_raw_parts(data, len) } };
        unsafe { &mut *b }.restore(data) as i32
    })
}

/// # Safety
/// `b` comes from be_open or be_new and is not closed.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_pages(b: *mut Book) -> usize {
    unsafe { &*b }.pages.len()
}

/// The spine document a page belongs to, and its lines of text.
///
/// # Safety
/// `b` comes from be_open; `doc` and `lines` are writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_page_info(b: *mut Book, page: usize, doc: *mut usize, lines: *mut usize) {
    guard("be_page_info", (), || {
        let p = unsafe { &*b }.pages[page];
        unsafe {
            *doc = p.doc;
            *lines = p.lines;
        }
    })
}

/// Draws a page into `out`: width × height bytes of 8-bit grey.
///
/// # Safety
/// `b` comes from be_open; `out` has width × height writable bytes.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_draw(b: *mut Book, page: usize, out: *mut u8) {
    let b = unsafe { &mut *b };
    let out = unsafe { std::slice::from_raw_parts_mut(out, (b.opts.width * b.opts.height) as usize) };
    if !guard("be_draw", false, || {
        b.draw(page, &mut *out);
        true
    }) {
        out.fill(255); // half drawn: white
    }
}

/// Draws a page into `out` as be_draw does, and its colours into `rgb` (width × height × 3 bytes): 1 if the page has
/// colour enough to show, 0 if not (`rgb` then left as it is).
///
/// # Safety
/// `b` comes from be_open; `out` has width × height writable bytes, `rgb` three times as many.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_draw_colour(b: *mut Book, page: usize, out: *mut u8, rgb: *mut u8) -> i32 {
    let b = unsafe { &mut *b };
    let len = (b.opts.width * b.opts.height) as usize;
    let (out, rgb) = unsafe { (std::slice::from_raw_parts_mut(out, len), std::slice::from_raw_parts_mut(rgb, 3 * len)) };
    match guard("be_draw_colour", None, || Some(b.draw_colour(page, &mut *out, &mut *rgb))) {
        Some(coloured) => coloured as i32,
        None => {
            out.fill(255); // half drawn: white, and no colour
            0
        }
    }
}

/// The line spacing of spine document `doc` as laid out: its most common line height over the text size (0: no text).
///
/// # Safety
/// `b` comes from be_new.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_line_spacing(b: *mut Book, doc: usize) -> f32 {
    guard("be_line_spacing", 0.0, || {
        unsafe { &mut *b }.line_spacing(doc)
    })
}

/// The page of the element with this id in spine document `doc` (-1 if not found); its boxes on that page, as
/// left, top, right, bottom quadruples, go into `rects` (room for `max` boxes) and their number into `n`.
///
/// # Safety
/// `b` comes from be_open; `id` has `id_len` bytes; `rects` has room for 4 × `max` ints; `n` is writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_find(
    b: *mut Book,
    doc: usize,
    id: *const u8,
    id_len: usize,
    rects: *mut i32,
    max: usize,
    n: *mut usize,
) -> i64 {
    guard("be_find", -1, || {
        let b = unsafe { &mut *b };
        let id = String::from_utf8_lossy(unsafe { std::slice::from_raw_parts(id, id_len) }).into_owned();
        unsafe { *n = 0 };
        let Some((page, boxes)) = b.find(doc, &id) else { return -1 };
        let k = boxes.len().min(max);
        for (i, r) in boxes.iter().take(k).enumerate() {
            for j in 0..4 {
                unsafe { *rects.add(4 * i + j) = r[j] };
            }
        }
        unsafe { *n = k };
        page as i64
    })
}

/// As be_find, but a paragraph gives its text's line boxes, one a line (Book::find_lines): what read-along marks.
///
/// # Safety
/// As be_find.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_find_lines(
    b: *mut Book,
    doc: usize,
    id: *const u8,
    id_len: usize,
    rects: *mut i32,
    max: usize,
    n: *mut usize,
) -> i64 {
    guard("be_find_lines", -1, || {
        let b = unsafe { &mut *b };
        let id = String::from_utf8_lossy(unsafe { std::slice::from_raw_parts(id, id_len) }).into_owned();
        unsafe { *n = 0 };
        let Some((page, boxes)) = b.find_lines(doc, &id) else { return -1 };
        let k = boxes.len().min(max);
        for (i, r) in boxes.iter().take(k).enumerate() {
            for j in 0..4 {
                unsafe { *rects.add(4 * i + j) = r[j] };
            }
        }
        unsafe { *n = k };
        page as i64
    })
}

/// As be_find_lines, but every line, on whichever page it is (Book::find_lines_all): five ints a line in `out` (its
/// page, then its box), up to `max` lines; 0, or -1 if the element is not found.
///
/// # Safety
/// `b` comes from be_open; `id` has `id_len` bytes; `out` has room for 5 × `max` ints; `n` is writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_find_lines_all(
    b: *mut Book,
    doc: usize,
    id: *const u8,
    id_len: usize,
    out: *mut i32,
    max: usize,
    n: *mut usize,
) -> i64 {
    guard("be_find_lines_all", -1, || {
        let b = unsafe { &mut *b };
        let id = String::from_utf8_lossy(unsafe { std::slice::from_raw_parts(id, id_len) }).into_owned();
        unsafe { *n = 0 };
        let Some(lines) = b.find_lines_all(doc, &id) else { return -1 };
        let k = lines.len().min(max);
        for (i, (page, r)) in lines.iter().take(k).enumerate() {
            unsafe { *out.add(5 * i) = *page as i32 };
            for j in 0..4 {
                unsafe { *out.add(5 * i + 1 + j) = r[j] };
            }
        }
        unsafe { *n = k };
        0
    })
}

/// The words on a page (Book::words): block, start, end, left, top, right, bottom for each, seven ints, into
/// `words` (room for `max`). Returns how many there are, which may be more than `max`.
///
/// # Safety
/// `b` comes from be_new; `words` has room for 7 × `max` ints.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_words(b: *mut Book, page: usize, words: *mut i32, max: usize) -> usize {
    guard("be_words", 0, || {
        let ws = unsafe { &mut *b }.words(page);
        for (i, w) in ws.iter().take(max).enumerate() {
            let v = [w.block as i32, w.start as i32, w.end as i32, w.rect[0], w.rect[1], w.rect[2], w.rect[3]];
            for (j, x) in v.into_iter().enumerate() {
                unsafe { *words.add(7 * i + j) = x };
            }
        }
        ws.len()
    })
}

/// What a tap on a page can do (Book::hits), as UTF-8 text, a line a box: kind ("audio" or "link"), left, top, right,
/// bottom, URL, epub:type, separated by tabs (any tab or line break in a URL or type made a space). Its length goes
/// into `len`; free it with be_bytes_free.
///
/// # Safety
/// `b` comes from be_new; `len` is writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_hits(b: *mut Book, page: usize, len: *mut usize) -> *mut u8 {
    unsafe { *len = 0 };
    guard("be_hits", std::ptr::null_mut(), || {
        let clean = |s: &str| s.replace(['\t', '\n', '\r'], " ");
        let mut t = String::new();
        for h in unsafe { &mut *b }.hits(page) {
            let kind = match h.kind {
                crate::HitKind::Audio => "audio",
                crate::HitKind::Link => "link",
            };
            let [l, top, r, bot] = h.rect;
            t.push_str(&format!("{kind}\t{l}\t{top}\t{r}\t{bot}\t{}\t{}\n", clean(&h.url), clean(&h.role)));
        }
        let t = t.into_bytes().into_boxed_slice();
        unsafe { *len = t.len() };
        Box::into_raw(t) as *mut u8
    })
}

/// The text of spine document `doc` from (block, byte) to (block, byte) (Book::text), UTF-8: its length goes into
/// `len`; free it with be_bytes_free.
///
/// # Safety
/// `b` comes from be_new; `len` is writable.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_text(b: *mut Book, doc: usize, b0: u32, s0: u32, b1: u32, s1: u32, len: *mut usize) -> *mut u8 {
    unsafe { *len = 0 };
    guard("be_text", std::ptr::null_mut(), || {
        let t = unsafe { &mut *b }.text(doc, (b0, s0), (b1, s1)).into_bytes().into_boxed_slice();
        unsafe { *len = t.len() };
        Box::into_raw(t) as *mut u8
    })
}

/// Where the page last drawn has a picture too large to decode (Book::too_large): left, top, right, bottom, four ints
/// a picture, into `rects` (room for `max`). Returns how many there are, which may be more than `max`.
///
/// # Safety
/// `b` comes from be_new; `rects` has room for 4 × `max` ints.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_too_large(b: *mut Book, rects: *mut i32, max: usize) -> usize {
    let rs = unsafe { &*b }.too_large();
    for (i, r) in rs.iter().take(max).enumerate() {
        for (j, v) in r.iter().enumerate() {
            unsafe { *rects.add(4 * i + j) = *v };
        }
    }
    rs.len()
}

/// 1 if spine document `doc`'s layout panicked and it is skipped (no pages), else 0.
///
/// # Safety
/// `b` comes from be_new.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_failed(b: *mut Book, doc: usize) -> i32 {
    unsafe { &*b }.failed(doc) as i32
}

/// # Safety
/// `b` comes from be_open and is not used afterwards.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_close(b: *mut Book) {
    drop(unsafe { Box::from_raw(b) });
}

/// Opens an MP3 (its bytes are copied). Null if it cannot be decoded. Free with be_audio_close.
///
/// # Safety
/// `data` has `len` readable bytes.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_audio_open(data: *const u8, len: usize) -> *mut Audio {
    guard("be_audio_open", std::ptr::null_mut(), || {
        let data = if len == 0 { vec![] } else { unsafe { std::slice::from_raw_parts(data, len) }.to_vec() };
        match Audio::open(data) {
            Some(a) => Box::into_raw(Box::new(a)),
            None => std::ptr::null_mut(),
        }
    })
}

/// # Safety
/// `a` comes from be_audio_open and is not closed.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_audio_rate(a: *const Audio) -> u32 {
    guard("be_audio_rate", 0, || {
        unsafe { &*a }.rate()
    })
}

/// # Safety
/// `a` comes from be_audio_open and is not closed.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_audio_channels(a: *const Audio) -> u32 {
    guard("be_audio_channels", 0, || {
        unsafe { &*a }.channels()
    })
}

/// Seeks to `secs`; returns the time reached, or -1 if the seek failed.
///
/// # Safety
/// `a` comes from be_audio_open and is not closed.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_audio_seek(a: *mut Audio, secs: f64) -> f64 {
    guard("be_audio_seek", -1.0, || {
        unsafe { &mut *a }.seek(secs)
    })
}

/// Writes up to `max` interleaved samples into `out`; returns how many, 0 at the end of the stream.
///
/// # Safety
/// `a` comes from be_audio_open and is not closed; `out` has room for `max` samples.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_audio_read(a: *mut Audio, out: *mut i16, max: usize) -> usize {
    guard("be_audio_read", 0, || {
        let out = unsafe { std::slice::from_raw_parts_mut(out, max) };
        unsafe { &mut *a }.read(out)
    })
}

/// # Safety
/// `a` comes from be_audio_open and is not used afterwards.
#[unsafe(no_mangle)]
pub unsafe extern "C" fn be_audio_close(a: *mut Audio) {
    if !a.is_null() {
        drop(unsafe { Box::from_raw(a) });
    }
}
