//! A paginated layout engine on Blitz (Stylo for CSS, Taffy for boxes, Parley for text). Blitz lays each spine
//! document out as one long page; this crate cuts it into pages between line boxes, with the rules experiment 03
//! matches Chromium on, draws a page by scrolling Blitz's painter to it, and finds an element's page and boxes. It
//! reads the book through a `Source`, so the reader (Go, with readium/go-toolkit) stays in charge of the EPUB.

use anyrender::{ImageRenderer as _, PaintScene as _};
use anyrender_vello_cpu::VelloCpuImageRenderer;
use blitz_dom::{BaseDocument, DocumentConfig, UserAgentStylesheet};
use blitz_html::HtmlDocument;
use blitz_paint::paint_scene;
use blitz_traits::net::{NetHandler, NetProvider, Request};
use blitz_traits::shell::{ColorScheme, Viewport};
use std::sync::Arc;
use std::sync::atomic::{AtomicU64, Ordering};
use std::time::Instant;

pub mod audio;
pub mod capi;
mod glyphs;
mod pictures;
mod saved;

/// The book's files, by path from the EPUB's root.
pub trait Source: Send + Sync + 'static {
    fn read(&self, path: &str) -> Option<Vec<u8>>;
}

/// An unzipped EPUB in a folder.
pub struct Dir(pub std::path::PathBuf);

impl Source for Dir {
    fn read(&self, path: &str) -> Option<Vec<u8>> {
        std::fs::read(self.0.join(path)).ok()
    }
}

mod epub;
pub use epub::Epub;

/// Documents get URLs under this root, so that relative links resolve to paths in the book.
const ROOT: &str = "file:///book/";

/// Our browser defaults after Blitz's own: `dir="auto"` takes its direction from the text, as in a browser (HTML's
/// "auto" directionality: the first strong letter). Blitz's defaults keep only its isolation, so such a paragraph
/// was laid out in the book's direction; `unicode-bidi: plaintext` has Parley find each paragraph's direction from
/// its first strong letter instead. A footnote (`<aside epub:type="footnote">`, a book's note or lesson 1's answers) is
/// not drawn in the text: its link shows it in place, as Kobo's reader, Apple Books and KOReader do (EPUB 3's
/// Structural Semantics; the attribute matched both in its namespace and by the name `epub:type`, as an HTML parser
/// leaves it). Parsed once, so every
/// chapter shares Stylo's cascade data for them.
const OUR_UA_CSS: &str = r#"@namespace epub "http://www.idpf.org/2007/ops";
[dir="auto" i] { unicode-bidi: plaintext; }
aside[epub|type~="footnote" i], aside[epub\:type~="footnote" i] { display: none; }"#;

/// A book written right to left that states no direction on a document's root (`Options::rtl`): the root right to left,
/// as Readium sets `dir="rtl"` on such a book's `<html>`. A browser default, so the book's own `dir` and CSS win.
const RTL_UA_CSS: &str = "html:not([dir]) { direction: rtl; }";

fn ua_stylesheets(rtl: bool) -> Vec<UserAgentStylesheet> {
    static OURS: std::sync::LazyLock<UserAgentStylesheet> =
        std::sync::LazyLock::new(|| UserAgentStylesheet::parse(OUR_UA_CSS));
    static RTL: std::sync::LazyLock<UserAgentStylesheet> =
        std::sync::LazyLock::new(|| UserAgentStylesheet::parse(RTL_UA_CSS));
    let mut v = vec![UserAgentStylesheet::default_sheet(), OURS.clone()];
    if rtl {
        v.push(RTL.clone());
    }
    v
}

/// Gives Blitz the book's files (stylesheets, fonts, images) from the Source, at once; adds the time spent, Blitz's
/// handling of each file included (parsing a stylesheet, decoding a font), to the counter in microseconds.
struct Files(Arc<dyn Source>, Arc<AtomicU64>);

impl NetProvider for Files {
    fn fetch(&self, _doc_id: usize, request: Request, handler: Box<dyn NetHandler>) {
        let url = request.url.as_str();
        if let Some(path) = url.strip_prefix(ROOT) {
            let path = percent_decode(path.split(['#', '?']).next().unwrap_or(""));
            let t = Instant::now();
            if let Some(data) = self.0.read(&path) {
                handler.bytes(request.url.to_string(), bytes::Bytes::from(data));
            }
            self.1.fetch_add(t.elapsed().as_micros() as u64, Ordering::Relaxed);
        }
    }
}

fn percent_decode(s: &str) -> String {
    let b = s.as_bytes();
    let mut out = Vec::with_capacity(b.len());
    let mut i = 0;
    while i < b.len() {
        if b[i] == b'%' && i + 2 < b.len() {
            if let Ok(v) = u8::from_str_radix(&s[i + 1..i + 3], 16) {
                out.push(v);
                i += 3;
                continue;
            }
        }
        out.push(b[i]);
        i += 1;
    }
    String::from_utf8_lossy(&out).into_owned()
}

/// What `Book::draw_layer` draws.
#[derive(Clone, Copy, Debug)]
pub enum Layer {
    /// the glyphs our layer copies from its masks
    Text,
    /// what goes to vello_cpu: all but plain text
    Rest,
    /// the whole page through vello_cpu, as before the glyph layer
    AllVello,
}

#[derive(Clone, Copy, Debug)]
pub struct Options {
    pub width: u32,
    pub height: u32,
    pub margin: u32,
    pub font_size: f32,
    /// line spacing, as CSS's unitless line-height, over every element's own (0: the book's)
    pub line_height: f32,
    pub orphans: usize,
    pub widows: usize,
    /// documents kept laid out: the ones the reader used last (others are laid out again when reached)
    pub keep: usize,
    /// the book's script, from its language: which fallback font comes first (`font_context`)
    pub script: BookScript,
    /// a fixed-layout book (`rendition:layout` `pre-paginated`: manga, comics, picture books): each document one page,
    /// laid out at its own viewport's size, without our margins or text size, and drawn whole, scaled to fit the
    /// screen and centred (`Fit`)
    pub fixed: bool,
    /// pictures blurred after they are scaled, by this Gaussian's sigma in screen pixels (0: not): a colour screen's
    /// filter shows grey screentone as a rainbow (experiment 22: 0.8 px all but takes it away on the Kobo Libra Colour)
    pub soften: f32,
    /// the book written right to left (its language; not its page order, which an English manga reverses): a
    /// document's root with no `dir` of its own set right to left (`RTL_UA_CSS`)
    pub rtl: bool,
}

/// What a book's language says about its fonts: Hebrew and the languages written in the Arabic script other than Farsi
/// have their own fallback font first; everything else (Farsi, Latin, ...) the reader's usual order.
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq)]
pub enum BookScript {
    #[default]
    Other,
    Hebrew,
    Arabic,
}

impl BookScript {
    /// From a language code in BCP 47 ("ur", "he-IL"): its primary subtag.
    pub fn from_lang(code: &str) -> BookScript {
        match code.split(['-', '_']).next().unwrap_or("").to_ascii_lowercase().as_str() {
            "he" | "iw" | "yi" => BookScript::Hebrew,
            "ar" | "ur" | "ps" | "sd" | "ckb" | "ug" => BookScript::Arabic,
            _ => BookScript::Other,
        }
    }
}

impl Default for Options {
    fn default() -> Self {
        Options { width: 1072, height: 1448, margin: 60, font_size: 34.0, line_height: 0.0, orphans: 2, widows: 2, keep: 2, script: BookScript::Other, fixed: false, soften: 0.0, rtl: false }
    }
}

/// One line box, in its document's coordinates (CSS px from the top).
#[derive(Clone, Copy, Debug)]
struct LineBox {
    top: f64,
    bottom: f64,
    text: bool, // holds glyphs (not only an image)
}

/// The lines of one block of inline content (an inline root), and how it may break.
struct Block {
    lines: Vec<LineBox>,
    avoid_after: bool,  // a heading: keep it with what follows
    avoid_inside: bool, // a heading: never split
}

/// Where the time of the last document laid out went, in ms (experiment 08's `blitz-open`).
#[derive(Clone, Copy, Debug, Default)]
pub struct LoadTimes {
    /// the document's file read
    pub read: f64,
    /// parsing the HTML into Blitz's document, less `files`
    pub parse: f64,
    /// its stylesheets, fonts and pictures: read and handed to Blitz (which parses or decodes them)
    pub files: f64,
    /// Blitz's first style and layout, less `files`
    pub resolve: f64,
    /// the second, once the stylesheets and fonts are in, less `files`
    pub resolve2: f64,
    /// cutting it into pages
    pub paginate: f64,
}

/// A page: a slice [top, bottom) of one document.
#[derive(Clone, Copy, Debug)]
pub struct Page {
    pub doc: usize,
    pub top: f64,
    pub bottom: f64,
    pub lines: usize, // lines of text on it
}

/// Where a page is drawn on the screen (`Book::fit`).
#[derive(Clone, Copy, Debug)]
struct Fit {
    scale: f64,
    x: f64,
    y: f64,
    width: f64,
    height: f64,
}

pub struct Book {
    src: Arc<dyn Source>,
    spine: Vec<String>,
    fctx: Option<parley::FontContext>,
    docs: Vec<Option<HtmlDocument>>, // None: not laid out, or let go
    paged: Vec<bool>,                // its pages are in `pages` (kept when the document is let go)
    failed: Vec<bool>,               // its layout panicked: skipped, never laid out again (Book::load)
    sizes: Vec<(f64, f64)>,          // a fixed-layout book's: each document's viewport, once laid out
    used: Vec<usize>,                // the documents the reader used, the last first
    fetched: Arc<AtomicU64>,         // time in Files, microseconds
    /// where the time of the last document laid out went
    pub last_load: LoadTimes,
    /// the pages of the documents paginated so far, in spine order
    pub pages: Vec<Page>,
    pub(crate) opts: Options,
    // kept between pages: the glyph masks, the pictures decoded, vello_cpu's renderer (its caches) and the colour page
    // for what is not text
    glyphs: glyphs::Cache,
    pictures: pictures::Cache,
    renderer: VelloCpuImageRenderer,
    rgba: Vec<u8>,
    /// the page last drawn's pictures too large to decode: where each would have been (Book::too_large)
    too_large: Vec<[i32; 4]>,
    /// a document whose layout panics, for the tests of Book::load
    #[cfg(test)]
    panic_in: Option<usize>,
}

impl Book {
    /// Lays out every spine document (paths from the EPUB's root) and paginates it.
    pub fn open(src: Arc<dyn Source>, spine: &[String], opts: Options) -> Book {
        Book::open_with_fonts(src, spine, opts, &[])
    }

    /// The same, with fonts for text the book's own fonts do not cover: each file is (generic family, bytes), the
    /// family being "serif", "sans-serif" or "monospace" (and "sans-serif" also serves system-ui).
    pub fn open_with_fonts(src: Arc<dyn Source>, spine: &[String], opts: Options, fonts: &[(&str, Vec<u8>)]) -> Book {
        let mut book = Book::new(src, spine, opts, fonts);
        book.layout_rest();
        book
    }

    /// A book with nothing laid out yet: `layout` lays out the document to show first, `layout_rest` the others.
    pub fn new(src: Arc<dyn Source>, spine: &[String], opts: Options, fonts: &[(&str, Vec<u8>)]) -> Book {
        Book {
            src,
            spine: spine.to_vec(),
            fctx: font_context(fonts, opts.script),
            docs: spine.iter().map(|_| None).collect(),
            paged: vec![false; spine.len()],
            failed: vec![false; spine.len()],
            #[cfg(test)]
            panic_in: None,
            sizes: vec![(opts.width as f64, opts.height as f64); spine.len()],
            used: vec![],
            fetched: Default::default(),
            last_load: Default::default(),
            pages: vec![],
            opts,
            glyphs: Default::default(),
            pictures: pictures::Cache::new(opts.soften),
            renderer: VelloCpuImageRenderer::new(opts.width, opts.height),
            rgba: vec![],
            too_large: vec![],
        }
    }

    /// Makes a book just made read right to left where a document states no direction (`Options::rtl`). Before
    /// layout and restore.
    pub fn set_rtl(&mut self) {
        self.opts.rtl = true;
    }

    /// Makes a book just made (`new`, nothing laid out or restored) a fixed-layout one, its pictures softened by
    /// `soften` (`Options::fixed`, `Options::soften`).
    pub fn set_fixed(&mut self, soften: f32) {
        self.opts.fixed = true;
        self.opts.soften = soften;
        self.pictures = pictures::Cache::new(soften);
        self.pictures.bicubic = true;
    }

    /// Lays out spine document `doc` for the reader (paginating it the first time); its pages are `pages[range]`.
    /// Page numbers after it shift by its page count the first time: they are final once every document is
    /// paginated. Only the `keep` documents used last stay laid out.
    pub fn layout(&mut self, doc: usize) -> std::ops::Range<usize> {
        self.load(doc);
        self.used.retain(|&d| d != doc);
        self.used.insert(0, doc);
        for d in self.used.split_off(self.opts.keep.max(1).min(self.used.len())) {
            self.docs[d] = None;
        }
        let from = self.pages.partition_point(|p| p.doc < doc);
        from..self.pages.partition_point(|p| p.doc <= doc)
    }

    /// The book's cache: every document's pages (once all are paginated: None before) and the glyph masks drawn so far.
    /// The reader keeps it by the book's file (its name, size, date) and gives it to `restore` when the book opens again.
    /// None too while a document is skipped (its layout panicked, `failed`): kept, it would say the document has no pages
    /// and the next open would skip it without a word (review G2), so such a book is laid out, and says so, at each open.
    pub fn save(&self) -> Option<Vec<u8>> {
        if self.paged.contains(&false) || self.failed.contains(&true) {
            return None;
        }
        let mut w = saved::W(saved::MAGIC.to_vec());
        w.u32(saved::VERSION);
        let o = self.opts;
        for v in [o.width, o.height, o.margin, o.font_size.to_bits(), o.line_height.to_bits(), o.orphans as u32, o.widows as u32, o.script as u32, o.fixed as u32, o.soften.to_bits(), o.rtl as u32] {
            w.u32(v);
        }
        w.u32(self.spine.len() as u32);
        self.spine.iter().for_each(|p| w.bytes(p.as_bytes()));
        w.u32(self.pages.len() as u32);
        for p in &self.pages {
            w.u32(p.doc as u32);
            w.f64(p.top);
            w.f64(p.bottom);
            w.u32(p.lines as u32);
        }
        self.glyphs.save(&mut w);
        Some(w.0)
    }

    /// Takes the pages and glyph masks of a cache from `save`, on a book just made (`new`): no document is
    /// paginated after, only laid out when shown. False, and the book unchanged, if the cache is for other page
    /// settings, another spine or another version, or damaged.
    pub fn restore(&mut self, data: &[u8]) -> bool {
        if self.paged.contains(&true) {
            return false;
        }
        let mut r = saved::R(data);
        let pages = (|| {
            if r.take(4)? != saved::MAGIC || r.u32()? != saved::VERSION {
                return None;
            }
            let o = self.opts;
            for v in [o.width, o.height, o.margin, o.font_size.to_bits(), o.line_height.to_bits(), o.orphans as u32, o.widows as u32, o.script as u32, o.fixed as u32, o.soften.to_bits(), o.rtl as u32] {
                if r.u32()? != v {
                    return None;
                }
            }
            if r.u32()? as usize != self.spine.len() || !self.spine.iter().all(|p| r.bytes() == Some(p.as_bytes())) {
                return None;
            }
            saved::pages(&mut r, self.spine.len())
        })();
        let Some(pages) = pages else { return false };
        let mut glyphs = glyphs::Cache::default();
        if glyphs.load(&mut r).is_none() {
            return false;
        }
        self.pages = pages;
        self.paged.fill(true);
        self.glyphs = glyphs;
        true
    }

    /// Paginates every document not paginated yet, letting each go after unless the reader is using it.
    pub fn layout_rest(&mut self) {
        while self.layout_next() {}
    }

    /// Paginates the next document not paginated yet (in spine order), letting it go after unless the reader is using
    /// it. False if every document already was.
    pub fn layout_next(&mut self) -> bool {
        let Some(doc) = self.paged.iter().position(|&p| !p) else { return false };
        self.load(doc);
        if !self.used.contains(&doc) {
            self.docs[doc] = None;
        }
        true
    }

    /// Lays out `doc` if it is not, and paginates it the first time. A document whose layout panics (Blitz, Stylo,
    /// Parley and usvg are beta code fed any book) is skipped: no pages, never laid out again, `failed` says so (the
    /// maintainer's choice, 2026-12-12: the rest of the book stays readable, the reader says a chapter was skipped).
    fn load(&mut self, doc: usize) {
        if self.docs[doc].is_some() || self.failed[doc] {
            return;
        }
        let paged = self.paged[doc];
        let at = self.pages.len();
        if std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| self.load_doc(doc))).is_err() {
            eprintln!("engine: document {doc} ({}) panicked while laid out: skipped", self.spine[doc]);
            self.failed[doc] = true;
            self.docs[doc] = None;
            if !paged {
                // its pages, if they were spliced in before the panic, out again; none shown for it
                if self.pages.len() != at {
                    self.pages.retain(|p| p.doc != doc);
                }
                self.paged[doc] = true;
            }
        }
    }

    /// Where the page last drawn (`draw`, `draw_colour`) has a picture too large to decode (pictures::DECODE_LIMIT),
    /// left blank: left, top, right, bottom on the page, for the reader to draw its note there (review P5).
    pub fn too_large(&self) -> &[[i32; 4]] {
        &self.too_large
    }

    /// Whether spine document `doc`'s layout panicked, and it is skipped (`load`).
    pub fn failed(&self, doc: usize) -> bool {
        self.failed.get(doc).copied().unwrap_or(false)
    }

    fn load_doc(&mut self, doc: usize) {
        #[cfg(test)]
        if self.panic_in == Some(doc) {
            panic!("a test's panic in document {doc}");
        }
        let (opts, path) = (self.opts, &self.spine[doc]);
        let ms = |t: Instant| t.elapsed().as_secs_f64() * 1e3;
        let files = |f: &AtomicU64| f.swap(0, Ordering::Relaxed) as f64 / 1e3;
        files(&self.fetched);
        let mut lt = LoadTimes::default();
        let t = Instant::now();
        let html = self.src.read(path).map(|b| String::from_utf8_lossy(&b).into_owned()).unwrap_or_default();
        lt.read = ms(t);
        if opts.fixed {
            // laid out as its maker drew it, at its viewport's size (the screen's if it states none)
            let (vw, vh) = viewport(&html).unwrap_or((opts.width, opts.height));
            self.sizes[doc] = (vw as f64, vh as f64);
        }
        // the shared page settings: text size and margins (the top one as the first page's), padding below so the
        // painter can scroll the last page to the top, and the line spacing if one is set
        let lh = if opts.line_height > 0.0 { format!(" * {{ line-height: {} !important; }}", opts.line_height) } else { String::new() };
        let css = format!(
            "<style>html {{ font-size: {}px; padding: {m}px {m}px {}px {m}px; }}{lh}</style></head>",
            opts.font_size,
            opts.height,
            m = opts.margin
        );
        let html = if opts.fixed { html } else { html.replacen("</head>", &css, 1) };
        let (vw, vh) = self.sizes[doc];
        let (vw, vh) = if opts.fixed { (vw as u32, vh as u32) } else { (opts.width, opts.height) };
        let t = Instant::now();
        let mut d = HtmlDocument::from_html(
            &html,
            DocumentConfig {
                base_url: Some(format!("{ROOT}{path}")),
                net_provider: Some(Arc::new(Files(Arc::clone(&self.src), Arc::clone(&self.fetched))) as _),
                viewport: Some(Viewport::new(vw, vh, 1.0, ColorScheme::Light)),
                font_ctx: self.fctx.clone(),
                ua_stylesheets: ua_stylesheets(opts.rtl),
                ..Default::default()
            },
        );
        let f = files(&self.fetched);
        (lt.parse, lt.files) = (ms(t) - f, f);
        let t = Instant::now();
        d.as_mut().resolve(0.0);
        let f = files(&self.fetched);
        (lt.resolve, lt.files) = (ms(t) - f, lt.files + f);
        let t = Instant::now();
        d.as_mut().resolve(0.0); // again, once the stylesheets and fonts are in
        let f = files(&self.fetched);
        (lt.resolve2, lt.files) = (ms(t) - f, lt.files + f);
        let t = Instant::now();
        if !self.paged[doc] {
            let mut pages = vec![];
            if opts.fixed {
                let lines = blocks(d.as_ref()).iter().map(|b| b.lines.iter().filter(|l| l.text).count()).sum();
                pages.push(Page { doc, top: 0.0, bottom: vh as f64, lines });
            } else {
                paginate(&blocks(d.as_ref()), doc, opts.margin as f64, &opts, &mut pages);
            }
            let at = self.pages.partition_point(|p| p.doc < doc);
            self.pages.splice(at..at, pages);
            self.paged[doc] = true;
        }
        lt.paginate = ms(t);
        self.last_load = lt;
        self.docs[doc] = Some(d);
    }

    /// Draws page n into `out` (width × height bytes, 8-bit grey, black on white).
    pub fn draw(&mut self, n: usize, out: &mut [u8]) {
        self.draw_parts(n, out, true, true, None, None);
    }

    /// Draws page n into `out` as `draw` does, and its colours into `rgb` (width × height × 3 bytes: red, green,
    /// blue): true if the page has colour enough to show (a page of greys, or a grey picture's JPEG noise, is false,
    /// and `rgb` then left as it is).
    pub fn draw_colour(&mut self, n: usize, out: &mut [u8], rgb: &mut [u8]) -> bool {
        self.draw_parts(n, out, true, true, None, Some(rgb))
    }

    /// For showing how a page is drawn (07's `blitz-demo`): one layer of page n, or the page the way it was drawn
    /// before the glyph layer (everything through vello_cpu on a white page); the glyph layer's boxes go to `boxes`.
    pub fn draw_layer(&mut self, n: usize, out: &mut [u8], layer: Layer, boxes: &mut Vec<[i32; 4]>) {
        match layer {
            Layer::Text => {
                self.draw_parts(n, out, false, true, Some(boxes), None);
            }
            Layer::Rest => {
                self.draw_parts(n, out, true, false, Some(boxes), None);
            }
            Layer::AllVello => {
                let p = self.pages[n];
                self.layout(p.doc);
                let (w, h, m) = (self.opts.width, self.opts.height, self.opts.margin as f64);
                let Some(doc) = self.docs[p.doc].as_mut() else { return out.fill(255) };
                let doc = doc.as_mut();
                doc.set_viewport_scroll(blitz_dom::Point { x: 0.0, y: p.top - m });
                let mut split = glyphs::Split::new(&mut self.glyphs, &mut self.pictures);
                split.text_to_rest = true;
                paint_scene(&mut split, doc, 1.0, w, h, 0, 0);
                let rest = split.rest;
                self.renderer.reset();
                self.renderer.render_to_vec(
                    |scene| {
                        let page = peniko::kurbo::Rect::new(0.0, 0.0, w as f64, h as f64);
                        scene.fill(peniko::Fill::NonZero, Default::default(), peniko::Color::WHITE, None, &page, Default::default());
                        scene.append_scene(rest, Default::default());
                    },
                    &mut self.rgba,
                );
                let (from, to) = (m as usize, ((m + p.bottom - p.top).ceil() as usize).min(h as usize));
                let w = w as usize;
                out.fill(255);
                for (o, px) in out[from * w..to * w].iter_mut().zip(self.rgba[4 * from * w..].chunks_exact(4)) {
                    *o = px[1];
                }
            }
        }
    }

    /// The glyph masks drawn so far: glyph id, quarter-pixel position, width, height, coverage.
    /// The glyph masks drawn so far, and the time they took (ms).
    pub fn glyph_work(&self) -> (usize, f64) {
        (self.glyphs.made, self.glyphs.made_ms)
    }

    pub fn glyph_masks(&self) -> Vec<(u32, u8, usize, usize, &[u8])> {
        self.glyphs.masks()
    }

    fn draw_parts(
        &mut self, n: usize, out: &mut [u8], rest: bool, text: bool, boxes: Option<&mut Vec<[i32; 4]>>,
        mut rgb: Option<&mut [u8]>,
    ) -> bool {
        let mut coloured = 0usize;
        self.too_large.clear();
        let p = self.pages[n];
        self.layout(p.doc);
        if self.docs[p.doc].is_none() {
            out.fill(255); // its layout panicked (load): a page restored from the cache drawn white
            return false;
        }
        let (w, h, m) = (self.opts.width, self.opts.height, self.opts.margin as f64);
        let fit = self.fit(p.doc);
        let doc = self.docs[p.doc].as_mut().expect("laid out just now, not failed").as_mut();
        let mut split = glyphs::Split::new(&mut self.glyphs, &mut self.pictures);
        if self.opts.fixed {
            // the whole document, scaled to fit and centred
            doc.set_viewport_scroll(blitz_dom::Point { x: 0.0, y: 0.0 });
            paint_scene(&mut split, doc, fit.scale, w, h, fit.x as u32, fit.y as u32);
        } else {
            doc.set_viewport_scroll(blitz_dom::Point { x: 0.0, y: p.top - m });
            paint_scene(&mut split, doc, 1.0, w, h, 0, 0);
        }
        split.finish();
        // within the page's slice and the screen, as the page is drawn
        let (slice_top, slice_bottom) = if self.opts.fixed { (0, h as i32) } else { (m as i32, ((m + p.bottom - p.top).ceil() as i32).min(h as i32)) };
        self.too_large = std::mem::take(&mut split.too_large)
            .into_iter()
            .map(|[l, t, r, b]| [l.max(0), t.max(slice_top), r.min(w as i32), b.min(slice_bottom)])
            .filter(|[l, t, r, b]| l < r && t < b)
            .collect();
        // the page's slice only: blank above the top margin's end and below the page's last line (a fixed-layout page:
        // the whole screen)
        let (from, to) = if self.opts.fixed { (0, h as usize) } else { (m as usize, ((m + p.bottom - p.top).ceil() as usize).min(h as usize)) };
        let w = w as usize;
        out[..from * w].fill(255);
        out[to * w..].fill(255);
        if rest && split.rest_draws {
            // what is not plain text (backgrounds, rules, images) through vello_cpu, on transparent; inside the slice
            // the grey is one channel where all three are the same, weighted only for colour
            let rest = std::mem::take(&mut split.rest);
            self.renderer.reset();
            self.renderer.render_to_vec(|scene| scene.append_scene(rest, Default::default()), &mut self.rgba);
            for (o, px) in out[from * w..to * w].iter_mut().zip(self.rgba[4 * from * w..].chunks_exact(4)) {
                let (r, g, b, a) = (px[0], px[1], px[2], px[3]);
                // premultiplied: on white a pixel is its colour plus what it lets through
                let c = if r == g && g == b { g as u32 } else { (r as u32 * 299 + g as u32 * 587 + b as u32 * 114) / 1000 };
                *o = (c + 255 - a as u32).min(255) as u8;
            }
            if let Some(rgb) = rgb.as_deref_mut() {
                // the colours on white; a pixel counts as coloured when its channels part by more than JPEG's noise
                let light = |v: u8, a: u8| (v as u32 + 255 - a as u32).min(255) as u8;
                for (c, px) in rgb[3 * from * w..3 * to * w].chunks_exact_mut(3).zip(self.rgba[4 * from * w..].chunks_exact(4)) {
                    let (r, g, b) = (light(px[0], px[3]), light(px[1], px[3]), light(px[2], px[3]));
                    if r.max(g).max(b) - r.min(g).min(b) > 24 {
                        coloured += 1;
                    }
                    c.copy_from_slice(&[r, g, b]);
                }
            }
        } else {
            out[from * w..to * w].fill(255);
        }
        if text {
            split.blit(out, w, from, to);
        }
        if self.opts.fixed {
            // white around the page (its background painted from its corner on would reach past it)
            let (x0, y0) = (fit.x as usize, fit.y as usize);
            let (x1, y1) = (((fit.x + fit.width).round() as usize).min(w), ((fit.y + fit.height).round() as usize).min(h as usize));
            for (y, row) in out.chunks_exact_mut(w).enumerate() {
                if y < y0 || y >= y1 {
                    row.fill(255);
                } else {
                    row[..x0].fill(255);
                    row[x1..].fill(255);
                }
            }
        }
        if let Some(b) = boxes {
            *b = split.boxes();
        }
        // colour enough: one pixel in a thousand (a page of greys has none)
        let colour = coloured * 1000 > w * h as usize;
        if let (Some(rgb), true) = (rgb, colour) {
            // what the grey page gained after the pictures (its text, white around a fixed page) put into the colours:
            // a pixel darkened by text keeps its hue, scaled by how much darker; outside the slice, white
            rgb[..3 * from * w].fill(255);
            rgb[3 * to * w..].fill(255);
            for (c, &g1) in rgb[3 * from * w..3 * to * w].chunks_exact_mut(3).zip(&out[from * w..to * w]) {
                let (r, g, b) = (c[0] as u32, c[1] as u32, c[2] as u32);
                let g0 = if r == g && g == b { g } else { (r * 299 + g * 587 + b * 114) / 1000 };
                let g1 = g1 as u32;
                if g1 == g0 {
                    continue;
                }
                if g1 == 255 || g0 == 0 {
                    c.fill(g1 as u8);
                } else {
                    for v in c.iter_mut() {
                        *v = (*v as u32 * g1 / g0).min(255) as u8;
                    }
                }
            }
        }
        colour
    }

    /// Where a document's page goes on the screen: a fixed-layout one scaled to fit whole and centred (its viewport
    /// times `scale`, from (x, y)); any other at its own size, from the top left.
    fn fit(&self, doc: usize) -> Fit {
        let (w, h) = (self.opts.width as f64, self.opts.height as f64);
        if !self.opts.fixed {
            return Fit { scale: 1.0, x: 0.0, y: 0.0, width: w, height: h };
        }
        let (vw, vh) = self.sizes[doc];
        let scale = (w / vw).min(h / vh);
        let (width, height) = (vw * scale, vh * scale);
        Fit { scale, x: ((w - width) / 2.0).floor(), y: ((h - height) / 2.0).floor(), width, height }
    }

    /// A box in a page's pixels (as worked out for an unscaled page from the top left), where `fit` puts it.
    fn place(&self, doc: usize, r: [i32; 4]) -> [i32; 4] {
        if !self.opts.fixed {
            return r;
        }
        let f = self.fit(doc);
        let at = |v: i32, o: f64, up: bool| {
            let p = o + v as f64 * f.scale;
            (if up { p.ceil() } else { p.floor() }) as i32
        };
        [at(r[0], f.x, false), at(r[1], f.y, false), at(r[2], f.x, true), at(r[3], f.y, true)]
    }

    /// Where the element with this id in spine document `doc` is: its page (None if not found) and its boxes on that
    /// page, one per line, in page pixels. Lays the document out if it is not. For a block element (a panel's button, a
    /// list's row) the box is its own: what a tap is tested against.
    pub fn find(&mut self, doc: usize, id: &str) -> Option<(usize, Vec<[i32; 4]>)> {
        self.find_boxes(doc, id, false)
    }

    /// As `find`, but a paragraph (or a div of paragraphs) gives the line boxes of its text, one a line, where `find` gives
    /// its one block box: what read-along marks, a bar under each box, so a narrated paragraph is marked in every line
    /// and not under the last only (IDPF's Moby-Dick narrates by paragraph). An inline element (a word, a sentence in a
    /// span) is the same as in `find`: one client rect a line. Only the narration asks for it: the panels find their
    /// buttons by `find`, and a button's text lines are not its box (found 2026-11-05: taps missed).
    pub fn find_lines(&mut self, doc: usize, id: &str) -> Option<(usize, Vec<[i32; 4]>)> {
        self.find_boxes(doc, id, true)
    }

    /// As `find_lines`, but every line of the element, on whichever page it is: (page, box in that page's pixels) each,
    /// in order. For a narrated paragraph or sentence that runs onto the next page, whose page read-along turns when the
    /// voice reaches its first line there (2026-11-08; until then the page turned with the next element only).
    pub fn find_lines_all(&mut self, doc: usize, id: &str) -> Option<Vec<(usize, [i32; 4])>> {
        let rects = self.element_rects(doc, id, true)?;
        let m = self.margin();
        let mut out = vec![];
        for &(x, ry, w, h) in &rects {
            if w <= 0.0 {
                continue;
            }
            let Some(page) = self.page_at(doc, ry + h / 2.0) else { continue };
            let y = ry - self.pages[page].top + m;
            out.push((page, self.place(doc, [x.floor() as i32, y.floor() as i32, (x + w).ceil() as i32, (y + h).ceil() as i32])));
        }
        Some(out)
    }

    /// The element's rects in its document's coordinates (x, y, width, height): with `lines`, a paragraph's line boxes
    /// (`find_lines`), else, or when it has none, its client rects. Lays the document out if it is not.
    fn element_rects(&mut self, doc: usize, id: &str, lines: bool) -> Option<Vec<(f64, f64, f64, f64)>> {
        if doc >= self.docs.len() {
            return None;
        }
        self.layout(doc);
        let d = self.docs[doc].as_mut()?.as_mut();
        d.set_viewport_scroll(blitz_dom::Point { x: 0.0, y: 0.0 });
        let node = d.get_element_by_id(id)?;
        let mut rects: Vec<(f64, f64, f64, f64)> = vec![];
        if lines {
            line_rects(d, node, &mut rects);
        }
        if rects.is_empty() {
            rects = d.node_client_rects(node).iter().map(|r| (r.x, r.y, r.width, r.height)).collect();
        }
        Some(rects)
    }

    fn find_boxes(&mut self, doc: usize, id: &str, lines: bool) -> Option<(usize, Vec<[i32; 4]>)> {
        let rects = self.element_rects(doc, id, lines)?;
        let first = rects.first()?;
        // the page its first line of text is on: a block's own box can span pages (Standard Ebooks' contents point at
        // a whole <section>), and its middle is pages in (2026-11-21: Holmes's part I opened several pages into it).
        // Without text (a picture), the middle of its first box.
        let anchor = self.docs[doc].as_ref().and_then(|d| {
            let d = d.as_ref();
            first_line(d, d.get_element_by_id(id)?)
        });
        let page = self.page_at(doc, anchor.unwrap_or(first.1 + first.3 / 2.0))?;
        let p = self.pages[page];
        let m = self.margin();
        let boxes = rects
            .iter()
            .filter(|r| self.page_at(doc, r.1 + r.3 / 2.0) == Some(page) && r.2 > 0.0)
            .map(|&(x, ry, w, h)| {
                let y = ry - p.top + m;
                self.place(doc, [x.floor() as i32, y.floor() as i32, (x + w).ceil() as i32, (y + h).ceil() as i32])
            })
            .collect();
        Some((page, boxes))
    }

    /// The words on page n, line by line, each in visual order: where each is in its document's text (which stays
    /// when the book is laid out again) and its box on the page, the height of its line. A word is the text between
    /// spaces within one run of glyphs (a word in two styles is two).
    pub fn words(&mut self, n: usize) -> Vec<Word> {
        let Some(&p) = self.pages.get(n) else { return vec![] };
        self.layout(p.doc);
        let m = self.margin();
        let mut out = vec![];
        let Some(d) = self.docs[p.doc].as_mut() else { return out };
        let d = d.as_mut();
        d.set_viewport_scroll(blitz_dom::Point { x: 0.0, y: 0.0 });
        inline_roots(d, &mut |block, node, tl| {
            let pos = node.absolute_position(0.0, 0.0);
            let l = node.final_layout();
            let (x0, y0) = ((pos.x + l.padding.left + l.border.left) as f64, (pos.y + l.padding.top + l.border.top + tl.block_offset) as f64);
            for line in tl.layout.lines() {
                let lm = line.metrics();
                let (top, bottom) = (y0 + lm.block_min_coord as f64, y0 + lm.block_max_coord as f64);
                if (top + bottom) / 2.0 < p.top || (top + bottom) / 2.0 >= p.bottom {
                    continue;
                }
                let (y, yb) = ((top - p.top + m).floor() as i32, (bottom - p.top + m).ceil() as i32);
                // a run cut into glyph runs by its styles (a span a word, in a narrated book) walked once, from where its
                // first part starts: each part's clusters are the whole run's
                let mut runs = vec![];
                for item in line.items() {
                    let parley::PositionedLayoutItem::GlyphRun(gr) = item else { continue };
                    if runs.contains(&gr.run().index()) {
                        continue;
                    }
                    runs.push(gr.run().index());
                    let mut x = x0 + gr.offset() as f64;
                    let mut word: Option<Word> = None;
                    for c in gr.run().visual_clusters() {
                        let adv = c.advance() as f64;
                        let r = c.text_range();
                        if c.is_space_or_nbsp() || c.is_hard_line_break() {
                            out.extend(word.take());
                        } else if !tl.text.get(r.clone()).is_some_and(|t| t.chars().all(is_isolate)) {
                            let r = doc_place(&tl.text, r.start)..doc_place(&tl.text, r.end);
                            let w = word.get_or_insert(Word { block: block as u32, start: r.start as u32, end: r.end as u32, rect: [x.floor() as i32, y, 0, yb] });
                            (w.start, w.end) = (w.start.min(r.start as u32), w.end.max(r.end as u32));
                            w.rect[2] = (x + adv).ceil() as i32;
                        }
                        x += adv;
                    }
                    out.extend(word);
                }
            }
        });
        for w in &mut out {
            w.rect = self.place(p.doc, w.rect);
        }
        out
    }

    /// What a tap on page n can do, in document order: each `<audio>` (its sound, its `src` or else its first
    /// `<source>`'s) and each `<a href>` (its target and `epub:type`), one `Hit` a box on this page (a link over two
    /// lines is two). An `<audio>` that shows its fallback content (a speaker picture, as Blitz draws no player) has
    /// that content's box (2026-12-09, lesson 1: the speaker's 1.6em picture). URLs as the book has them, relative to
    /// the page's document.
    pub fn hits(&mut self, n: usize) -> Vec<Hit> {
        let Some(&p) = self.pages.get(n) else { return vec![] };
        self.layout(p.doc);
        let m = self.margin();
        let mut found: Vec<(HitKind, String, String, Vec<(f64, f64, f64, f64)>)> = vec![];
        {
            let Some(d) = self.docs[p.doc].as_mut() else { return vec![] };
            let d = d.as_mut();
            d.set_viewport_scroll(blitz_dom::Point { x: 0.0, y: 0.0 });
            let d: &BaseDocument = d;
            let mut stack = vec![d.root_node().id];
            while let Some(id) = stack.pop() {
                let Some(node) = d.get_node(id) else { continue };
                stack.extend(node.children.iter().rev());
                let Some(e) = node.element_data() else { continue };
                let (kind, url, role) = match &*e.name.local {
                    "audio" => {
                        let src = e.attr(blitz_dom::LocalName::from("src")).map(str::to_string).or_else(|| {
                            node.children.iter().filter_map(|&c| d.get_node(c)?.element_data()).find_map(|s| {
                                (&*s.name.local == "source").then(|| s.attr(blitz_dom::LocalName::from("src")).map(str::to_string)).flatten()
                            })
                        });
                        let Some(src) = src else { continue };
                        (HitKind::Audio, src, String::new())
                    }
                    "a" => {
                        let Some(href) = e.attr(blitz_dom::LocalName::from("href")) else { continue };
                        // epub:type, however the parser kept its prefix
                        let role = e
                            .attrs()
                            .iter()
                            .find(|a| &*a.name.local == "epub:type" || (&*a.name.local == "type" && a.name.prefix.as_deref() == Some("epub")))
                            .map(|a| a.value.to_string())
                            .unwrap_or_default();
                        (HitKind::Link, href.to_string(), role)
                    }
                    _ => continue,
                };
                let rects = d.node_client_rects(id).iter().map(|r| (r.x, r.y, r.width, r.height)).collect();
                found.push((kind, url, role, rects));
            }
        }
        let mut out = vec![];
        for (kind, url, role, rects) in found {
            for (x, ry, w, h) in rects {
                if w <= 0.0 || h <= 0.0 || self.page_at(p.doc, ry + h / 2.0) != Some(n) {
                    continue;
                }
                let y = ry - p.top + m;
                let rect = self.place(p.doc, [x.floor() as i32, y.floor() as i32, (x + w).ceil() as i32, (y + h).ceil() as i32]);
                out.push(Hit { kind, url: url.clone(), role: role.clone(), rect });
            }
        }
        out
    }

    /// The text of spine document `doc` from (block, byte) `from` to `to`, as `words` gives them (blocks joined by a
    /// line break).
    pub fn text(&mut self, doc: usize, from: (u32, u32), to: (u32, u32)) -> String {
        if doc >= self.docs.len() {
            return String::new();
        }
        self.layout(doc);
        let mut out = String::new();
        let Some(d) = self.docs[doc].as_ref() else { return out };
        inline_roots(d.as_ref(), &mut |block, _, tl| {
            let b = block as u32;
            if b < from.0 || b > to.0 {
                return;
            }
            let s = if b == from.0 { parley_place(&tl.text, from.1 as usize) } else { 0 };
            let e = if b == to.0 { parley_place(&tl.text, to.1 as usize) } else { tl.text.len() };
            if let Some(t) = tl.text.get(s.min(e)..e.min(tl.text.len())) {
                if b > from.0 {
                    out.push('\n');
                }
                out.extend(t.chars().filter(|&c| !is_isolate(c)));
            }
        });
        out
    }

    /// The line spacing of spine document `doc` as laid out (with the book's own, or the one set): its most common
    /// height of a line of text, over the text size (0 if it has no text). Lays the document out if it is not.
    pub fn line_spacing(&mut self, doc: usize) -> f32 {
        if doc >= self.docs.len() {
            return 0.0;
        }
        self.layout(doc);
        let Some(d) = self.docs[doc].as_ref() else { return 0.0 };
        let mut counts = std::collections::HashMap::<i64, usize>::new();
        for b in blocks(d.as_ref()) {
            for l in b.lines.iter().filter(|l| l.text) {
                *counts.entry(((l.bottom - l.top) * 2.0).round() as i64).or_default() += 1; // to half a pixel
            }
        }
        counts.into_iter().max_by_key(|&(h, n)| (n, h)).map_or(0.0, |(h, _)| h as f32 / 2.0 / self.opts.font_size)
    }

    /// The top margin a page's boxes are worked out with: none on a fixed-layout page (`place` puts them).
    fn margin(&self) -> f64 {
        if self.opts.fixed { 0.0 } else { self.opts.margin as f64 }
    }

    fn page_at(&self, doc: usize, y: f64) -> Option<usize> {
        self.pages.iter().position(|p| p.doc == doc && y >= p.top && y < p.bottom)
    }
}

/// A fixed-layout document's size, from its `<meta name="viewport" content="width=W, height=H">` (EPUB 3's rule for
/// a pre-paginated XHTML page); None without one, or without a width and a height in pixels.
fn viewport(html: &str) -> Option<(u32, u32)> {
    let attr = |tag: &str, name: &str| -> Option<String> {
        let lower = tag.to_ascii_lowercase();
        let mut from = 0;
        while let Some(i) = lower[from..].find(name) {
            let at = from + i;
            from = at + name.len();
            if at > 0 && !lower.as_bytes()[at - 1].is_ascii_whitespace() {
                continue; // inside another attribute's name
            }
            let rest = lower[from..].trim_start().strip_prefix('=')?.trim_start();
            let q = rest.chars().next().filter(|c| *c == '"' || *c == '\'')?;
            let start = tag.len() - rest.len() + 1;
            return tag[start..].split(q).next().map(str::to_string);
        }
        None
    };
    let lower = html.to_ascii_lowercase();
    let mut from = 0;
    while let Some(i) = lower[from..].find("<meta") {
        let at = from + i;
        let end = at + lower[at..].find('>')?;
        let tag = &html[at..end];
        from = end;
        if attr(tag, "name").is_none_or(|n| !n.trim().eq_ignore_ascii_case("viewport")) {
            continue;
        }
        let content = attr(tag, "content")?;
        let (mut w, mut h) = (None, None);
        for part in content.split([',', ';']) {
            let Some((k, v)) = part.split_once('=') else { continue };
            let v = v.trim().trim_end_matches("px").parse::<f64>().ok().filter(|v| *v >= 1.0).map(|v| v.round() as u32);
            match k.trim().to_ascii_lowercase().as_str() {
                "width" => w = v,
                "height" => h = v,
                _ => {}
            }
        }
        return w.zip(h);
    }
    None
}

/// The fonts in a folder, each as its generic family by its file name ("Mono", "Serif" or "Sans" in it; others are
/// skipped), for `Book::new`; in the order of their names, so a generic family's first font is the same on every
/// system (a folder's own order is the file system's: the Kobo's lists by name, Docker's not). Two fonts are for one
/// script each, Hebrew (Frank Ruhl Libre) and the Arabic script's languages other than Farsi (Noto Naskh Arabic):
/// after the others in both serif and sans, first in a book in their script (`BookScript`).
pub fn fallback_fonts(dir: &str) -> Vec<(&'static str, Vec<u8>)> {
    let mut out = vec![];
    // a folder or a file that cannot be read is left out, not a panic at the reader's start (review R4)
    let Ok(dir) = std::fs::read_dir(dir) else { return out };
    let mut entries: Vec<_> = dir.flatten().collect();
    entries.sort_by_key(|e| e.file_name());
    for e in entries {
        let name = e.file_name().to_string_lossy().into_owned();
        let generic = if name.starts_with("Parastoo") {
            "serif+sans" // one family (no separate sans and serif designs): both generics, so it is one file, not two copies
        } else if name.starts_with("FrankRuhlLibre") {
            "hebrew"
        } else if name.starts_with("NotoNaskhArabic") {
            "arabic"
        } else if name.contains("Mono") {
            "monospace"
        } else if name.contains("Serif") {
            "serif"
        } else if name.contains("Sans") {
            "sans-serif"
        } else if name.starts_with("Vazirmatn") {
            "named" // the interface's font: found by its name (ui.css), in no generic family, so books never fall back to it
        } else {
            continue;
        };
        if let Ok(font) = std::fs::read(e.path()) {
            out.push((generic, font));
        }
    }
    out
}

/// A font context holding the given fallback fonts as the generic families (None: Blitz's own). A script's own font
/// ("hebrew", "arabic") comes after the others, or first in a book in that script, so that its words are in one font
/// (Parastoo has most of Urdu's letters but not all: after it, Noto Naskh would draw only the letters it lacks).
fn font_context(fonts: &[(&str, Vec<u8>)], script: BookScript) -> Option<parley::FontContext> {
    use parley::fontique::{Blob, GenericFamily as G};
    if fonts.is_empty() {
        return None;
    }
    let first = match script {
        BookScript::Hebrew => "hebrew",
        BookScript::Arabic => "arabic",
        BookScript::Other => "",
    };
    let rank = |generic: &str| match generic {
        g if g == first => 0,
        "hebrew" | "arabic" => 2,
        _ => 1,
    };
    let mut order: Vec<&(&str, Vec<u8>)> = fonts.iter().collect();
    order.sort_by_key(|(g, _)| rank(g)); // stable: the files' own order within each rank
    let mut ctx = parley::FontContext::default();
    let mut families: Vec<(G, parley::fontique::FamilyId)> = vec![];
    for (generic, data) in order {
        let gs: &[G] = match *generic {
            "serif" => &[G::Serif],
            "serif+sans" | "hebrew" | "arabic" => &[G::Serif, G::SansSerif, G::SystemUi, G::UiSansSerif],
            "sans-serif" => &[G::SansSerif, G::SystemUi, G::UiSansSerif],
            "monospace" => &[G::Monospace, G::UiMonospace],
            _ => &[],
        };
        for (id, _) in ctx.collection.register_fonts(Blob::new(Arc::new(data.clone())), None) {
            for &g in gs {
                if !families.contains(&(g, id)) {
                    families.push((g, id));
                }
            }
        }
    }
    for g in [G::Serif, G::SansSerif, G::SystemUi, G::UiSansSerif, G::Monospace, G::UiMonospace] {
        ctx.collection.set_generic_families(g, families.iter().filter(|(h, _)| *h == g).map(|(_, id)| *id));
    }
    Some(ctx)
}

/// The line boxes of a laid-out document, block by block, in document order.
/// A word on a page (`Book::words`): its document's inline block (counted in document order) and its bytes in that
/// block's text, and its box (left, top, right, bottom).
#[derive(Clone, Copy, Debug)]
pub struct Word {
    pub block: u32,
    pub start: u32,
    pub end: u32,
    pub rect: [i32; 4],
}

/// What a tap on a page can do (`Book::hits`).
#[derive(Clone, Copy, Debug, PartialEq, Eq)]
pub enum HitKind {
    /// an `<audio>`: `url` is its sound
    Audio,
    /// an `<a href>`: `url` is its target, `role` its `epub:type` (a note's link: "noteref")
    Link,
}

/// One box of something a tap on a page can do (`Book::hits`): its URL as the book has it, its box on the page.
#[derive(Clone, Debug)]
pub struct Hit {
    pub kind: HitKind,
    pub url: String,
    pub role: String,
    pub rect: [i32; 4],
}

/// The boxes under a node, in order: its layout children (which hold the anonymous blocks Blitz makes around a block
/// container's inline content, and a ::before or ::after that is a box: since Blitz's 2963b65, a paragraph with a block
/// ::before keeps its text in an anonymous block), or its children in the document when it has none.
fn boxes(node: &blitz_dom::Node) -> Vec<blitz_dom::NodeId> {
    match &*node.layout_children.borrow() {
        Some(c) => c.to_vec(),
        None => node.children.to_vec(),
    }
}

/// The lines of the text layouts at or under node `id` (its own, when it is an inline root, a paragraph; those of the
/// paragraphs in it, when it holds blocks), each as (x, y, width, height) in document pixels. Empty for an inline element
/// inside a paragraph (a span): it has no layout of its own.
fn line_rects(doc: &BaseDocument, id: blitz_dom::NodeId, out: &mut Vec<(f64, f64, f64, f64)>) {
    let Some(node) = doc.get_node(id) else { return };
    if node.flags.is_inline_root() {
        if let Some(tl) = node.element_data().and_then(|e| e.inline_layout_data.as_ref()) {
            let pos = node.absolute_position(0.0, 0.0);
            let l = node.final_layout();
            let x0 = (pos.x + l.padding.left + l.border.left) as f64;
            let y0 = (pos.y + l.padding.top + l.border.top + tl.block_offset) as f64;
            for line in tl.layout.lines() {
                let m = line.metrics();
                let (top, bottom) = (y0 + m.block_min_coord as f64, y0 + m.block_max_coord as f64);
                out.push((x0 + m.inline_min_coord as f64, top, (m.inline_max_coord - m.inline_min_coord) as f64, bottom - top));
            }
        }
        return;
    }
    for c in boxes(node) {
        line_rects(doc, c, out);
    }
}

/// The middle of the element's first line of text (its own, or its first descendant's that has one), in its document's
/// coordinates; None if it has none.
fn first_line(doc: &BaseDocument, id: blitz_dom::NodeId) -> Option<f64> {
    let node = doc.get_node(id)?;
    if node.flags.is_inline_root() {
        if let Some(tl) = node.element_data().and_then(|e| e.inline_layout_data.as_ref()) {
            let pos = node.absolute_position(0.0, 0.0);
            let l = node.final_layout();
            let y0 = (pos.y + l.padding.top + l.border.top + tl.block_offset) as f64;
            if let Some(line) = tl.layout.lines().next() {
                let m = line.metrics();
                return Some(y0 + (m.block_min_coord + m.block_max_coord) as f64 / 2.0);
            }
        }
        return None;
    }
    boxes(node).into_iter().find_map(|c| first_line(doc, c))
}

/// Calls f with each inline root that has a text layout, in document order, and its number in that order.
/// Unicode's isolate controls (LRI, RLI, FSI, PDI), which our Blitz patch puts around a span set apart by its `dir`
/// (`blitz-bidi-isolate.patch`) in the text it gives Parley: not the document's, so places in the text, the words'
/// and a highlight's, are counted without them and stay where they were before the patch.
fn is_isolate(c: char) -> bool {
    ('\u{2066}'..='\u{2069}').contains(&c)
}

/// A byte place in Parley's text as one in the document's text: the isolate controls before it taken away (3 bytes each).
fn doc_place(text: &str, i: usize) -> usize {
    i - text.get(..i).map_or(0, |t| t.chars().filter(|&c| is_isolate(c)).count() * 3)
}

/// A byte place in the document's text as one in Parley's: the first that is not an isolate control at or after it.
fn parley_place(text: &str, d: usize) -> usize {
    let mut doc = 0;
    for (i, c) in text.char_indices() {
        if is_isolate(c) {
            continue;
        }
        if doc >= d {
            return i;
        }
        doc += c.len_utf8();
    }
    text.len()
}

fn inline_roots(doc: &BaseDocument, f: &mut dyn FnMut(usize, &blitz_dom::Node, &blitz_dom::node::TextLayout)) {
    fn walk(doc: &BaseDocument, id: blitz_dom::NodeId, n: &mut usize, f: &mut dyn FnMut(usize, &blitz_dom::Node, &blitz_dom::node::TextLayout)) {
        let Some(node) = doc.get_node(id) else { return };
        if node.flags.is_inline_root() {
            if let Some(tl) = node.element_data().and_then(|e| e.inline_layout_data.as_ref()) {
                f(*n, node, tl);
                *n += 1;
                return;
            }
        }
        for c in boxes(node) {
            walk(doc, c, n, f);
        }
    }
    walk(doc, doc.root_node().id, &mut 0, f);
}

fn blocks(doc: &BaseDocument) -> Vec<Block> {
    let mut out = vec![];
    collect(doc, doc.root_node().id, &mut out);
    out
}

fn collect(doc: &BaseDocument, id: blitz_dom::NodeId, out: &mut Vec<Block>) {
    let Some(node) = doc.get_node(id) else { return };
    // a picture outside any line (an <img> straight in the body, an <svg>): a block of one line without text, its box
    if node.element_data().is_some_and(|e| matches!(&*e.name.local, "img" | "svg" | "video" | "canvas")) {
        let (pos, l) = (node.absolute_position(0.0, 0.0), node.final_layout());
        if l.size.height > 0.0 {
            let line = LineBox { top: pos.y as f64, bottom: (pos.y + l.size.height) as f64, text: false };
            out.push(Block { lines: vec![line], avoid_after: false, avoid_inside: false });
        }
        return;
    }
    if node.flags.is_inline_root() {
        if let Some(tl) = node.element_data().and_then(|e| e.inline_layout_data.as_ref()) {
            let pos = node.absolute_position(0.0, 0.0);
            let l = node.final_layout();
            let top = (pos.y + l.padding.top + l.border.top + tl.block_offset) as f64;
            let lines = tl
                .layout
                .lines()
                .map(|line| {
                    let m = line.metrics();
                    let text = line.items().any(|it| matches!(it, parley::PositionedLayoutItem::GlyphRun(_)));
                    LineBox { top: top + m.block_min_coord as f64, bottom: top + m.block_max_coord as f64, text }
                })
                .collect::<Vec<_>>();
            // a border drawn around its lines (lesson 1's answer choices), its padding inside it, goes with its first and
            // last line, so a page that starts or ends there shows it whole (2026-12-09: a choice's border was cut off at
            // a page's top or bottom); a box with no border (a paragraph; the html element, whose padding is the page's
            // margins) is as it was, its pages unchanged
            let mut lines = lines;
            if let (Some(first), true) = (lines.first_mut(), l.border.top > 0.0) {
                first.top = first.top.min(pos.y as f64);
            }
            if let (Some(last), true) = (lines.last_mut(), l.border.bottom > 0.0) {
                last.bottom = last.bottom.max((pos.y + l.size.height) as f64);
            }
            let heading = node
                .element_data()
                .map(|e| matches!(e.name.local.as_ref(), "h1" | "h2" | "h3" | "h4" | "h5" | "h6"))
                .unwrap_or(false);
            // a row of the reader's own lists (the library's, a catalogue's: data-shamsaink="row" on its heading):
            // never split, but not kept with the next row, which pushed the last row that fit onto the next page
            // (2026-11-22: a page of the library one row short). No book has it: their pages are unchanged.
            let row = node.element_data().and_then(|e| e.attr(blitz_dom::LocalName::from("data-shamsaink"))) == Some("row");
            if !lines.is_empty() {
                out.push(Block { lines, avoid_after: heading && !row, avoid_inside: heading });
            }
            return; // its inline content is in these lines
        }
    }
    // a border around blocks (lesson 1's "Try it", its rule above its paragraphs) goes with its first and last line, as
    // an inline root's below
    let start = out.len();
    for c in boxes(node) {
        collect(doc, c, out);
    }
    if out.len() > start && node.element_data().is_some() {
        let (pos, l) = (node.absolute_position(0.0, 0.0), node.final_layout());
        if l.border.top > 0.0 {
            let first = &mut out[start].lines[0];
            first.top = first.top.min(pos.y as f64);
        }
        if l.border.bottom > 0.0 {
            let last = out.last_mut().and_then(|b| b.lines.last_mut()).unwrap();
            last.bottom = last.bottom.max((pos.y + l.size.height) as f64);
        }
    }
}

/// Cuts one document's lines into pages, as experiment 03's Paginate does. `start` is where the document's content
/// begins (the first page keeps the first block's margin; later pages start at their first line).
fn paginate(blocks: &[Block], doc: usize, start: f64, o: &Options, pages: &mut Vec<Page>) {
    let h = (o.height - 2 * o.margin) as f64;
    const EPS: f64 = 0.01;
    let mut cur = Page { doc, top: start, bottom: start, lines: 0 };
    let mut placed = 0; // line boxes on the current page
    let new_page = |cur: &mut Page, placed: &mut usize, top: f64, pages: &mut Vec<Page>| {
        pages.push(*cur);
        *cur = Page { doc, top, bottom: top, lines: 0 };
        *placed = 0;
    };
    for (i, b) in blocks.iter().enumerate() {
        let n = b.lines.len();
        let fits = |from: usize, top: f64| b.lines[from..].iter().take_while(|l| l.bottom - top <= h + EPS).count();
        // keep a heading with the start of the next block
        if b.avoid_after && placed > 0 {
            if let Some(next) = blocks.get(i + 1) {
                let k = next.lines.len().min(o.orphans);
                if next.lines[k - 1].bottom - cur.top > h + EPS {
                    let top = b.lines[0].top;
                    new_page(&mut cur, &mut placed, top, pages);
                }
            }
        }
        let (orphans, widows) = (o.orphans as i64, o.widows as i64);
        let mut k = 0;
        while k < n {
            // signed, as in experiment 03: "rest - widows" below zero means "not here"
            let rest = (n - k) as i64;
            let mut room = fits(k, cur.top) as i64;
            if room >= rest {
                room = rest;
            } else if placed == 0 {
                // a page of its own is not enough: split anyway, keeping widows if possible
                if rest - room < widows && rest > widows {
                    room = rest - widows;
                }
            } else if b.avoid_inside && k == 0 {
                room = 0;
            } else {
                // widows give way to orphans (as in Chromium)
                if rest - room < widows && (k > 0 || rest - widows >= orphans) {
                    room = rest - widows;
                }
                if k == 0 && room < orphans {
                    room = 0;
                }
            }
            let mut room = room.max(0) as usize;
            if room == 0 {
                if placed == 0 {
                    room = 1;
                } else {
                    let top = b.lines[k].top;
                    new_page(&mut cur, &mut placed, top, pages);
                    continue;
                }
            }
            for l in &b.lines[k..k + room] {
                // blocks can overlap (Holmes's title page: a heading under its picture), so a page never ends higher
                cur.bottom = cur.bottom.max(l.bottom);
                if l.text {
                    cur.lines += 1;
                }
            }
            placed += room;
            k += room;
            if k < n {
                let top = b.lines[k].top;
                new_page(&mut cur, &mut placed, top, pages);
            }
        }
    }
    // a document with nothing to show (Haji Agha's navigation document) gets no page
    if placed > 0 {
        pages.push(cur);
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    struct Chapters;

    /// A chapter with a picture 4200 × 4000 (67 MB as RGBA: over DECODE_LIMIT) at 200 × 100 on the page.
    struct BigPicture;

    impl Source for BigPicture {
        fn read(&self, path: &str) -> Option<Vec<u8>> {
            use image::ImageEncoder;
            match path {
                "c.html" => Some(b"<html><head></head><body><p>Before.</p><img src='big.png' style='width: 200px; height: 100px'/><p>After.</p></body></html>".to_vec()),
                "big.png" => {
                    let mut out = vec![];
                    image::codecs::png::PngEncoder::new(&mut out).write_image(&vec![0u8; 4200 * 4000], 4200, 4000, image::ExtendedColorType::L8).unwrap();
                    Some(out)
                }
                _ => None,
            }
        }
    }

    /// A picture too large to decode is left blank, and its box on the page is given for the reader's note (P5).
    #[test]
    fn a_picture_too_large_is_reported_where_it_was() {
        let fonts = fallback_fonts(concat!(env!("CARGO_MANIFEST_DIR"), "/../reader/fonts"));
        let opts = Options { width: 400, height: 300, margin: 20, ..Options::default() };
        let mut book = Book::new(Arc::new(BigPicture), &["c.html".to_string()], opts, &fonts);
        book.layout(0);
        let mut out = vec![0u8; 400 * 300];
        book.draw(0, &mut out);
        let [l, t, r, b] = *book.too_large().first().expect("its box reported");
        assert_eq!((r - l, b - t), (200, 100), "its box: {:?}", book.too_large());
        assert!(out[(t as usize + 50) * 400 + l as usize + 100] == 255, "left blank");
    }

    /// A right-to-left paragraph with a left-to-right span that starts with a sign (*Buried Alive*'s about page).
    struct Isolated;

    const ISOLATED: &str = "متن کتاب <span dir=\"ltr\">© FarsiEPUB</span> است";

    impl Source for Isolated {
        fn read(&self, path: &str) -> Option<Vec<u8>> {
            (path == "c.html").then(|| format!("<html dir=\"rtl\"><head></head><body><p>{ISOLATED}</p></body></html>").into_bytes())
        }
    }

    /// A span set apart by its `dir` keeps its own direction, a sign at its start included: "© FarsiEPUB", the sign
    /// on the left (blitz-bidi-isolate.patch); its words' places are the document's, without the isolate controls.
    #[test]
    fn a_span_with_its_own_direction_is_isolated() {
        let fonts = fallback_fonts(concat!(env!("CARGO_MANIFEST_DIR"), "/../reader/fonts"));
        let fonts: Vec<(&str, Vec<u8>)> = fonts.into_iter().collect();
        let opts = Options { width: 600, height: 300, margin: 20, ..Options::default() };
        let mut book = Book::new(Arc::new(Isolated), &["c.html".to_string()], opts, &fonts);
        book.layout(0);
        let text = "متن کتاب © FarsiEPUB است";
        let words = book.words(0);
        let find = |w: &str| {
            let start = text.find(w).unwrap() as u32;
            *words.iter().find(|x| x.start == start).unwrap_or_else(|| panic!("no word at {w}'s place: {words:?}"))
        };
        let (sign, name) = (find("©"), find("FarsiEPUB"));
        assert_eq!(name.end - name.start, "FarsiEPUB".len() as u32, "its place counted without the isolate controls");
        assert!(sign.rect[2] <= name.rect[0], "© drawn after FarsiEPUB: {sign:?} {name:?}");
        assert_eq!(book.text(0, (sign.block, sign.start), (name.block, name.end)), "© FarsiEPUB");
        assert_eq!(book.text(0, (0, 0), (0, text.len() as u32)), text, "the isolate controls left out");
    }

    #[test]
    fn places_without_the_isolate_controls() {
        let t = "ab\u{2066}cd\u{2069}e";
        assert_eq!((doc_place(t, 2), doc_place(t, 5), doc_place(t, 7), doc_place(t, 10)), (2, 2, 4, 4));
        assert_eq!((parley_place(t, 2), parley_place(t, 4), parley_place(t, 5)), (5, 10, 11));
        assert_eq!(parley_place("abc", 1), 1);
    }

    impl Source for Chapters {
        fn read(&self, path: &str) -> Option<Vec<u8>> {
            let n = path.strip_prefix("c")?.strip_suffix(".html")?;
            Some(format!("<html><head><title>{n}</title></head><body><p>Chapter {n}, a line of text.</p></body></html>").into_bytes())
        }
    }

    /// One chapter's layout panicking skips that chapter: no pages, failed, never laid out again; the others are laid
    /// out and drawn, and the book's cache is still made (review R4).
    #[test]
    fn a_chapter_that_panics_is_skipped() {
        let spine: Vec<String> = (0..3).map(|i| format!("c{i}.html")).collect();
        let opts = Options { width: 400, height: 300, margin: 20, ..Options::default() };
        let fonts = fallback_fonts(concat!(env!("CARGO_MANIFEST_DIR"), "/../reader/fonts")); // the container has none
        let fonts: Vec<(&str, Vec<u8>)> = fonts.into_iter().collect();
        let mut book = Book::new(Arc::new(Chapters), &spine, opts, &fonts);
        book.panic_in = Some(1);
        book.layout_rest();
        assert!(book.failed(1) && !book.failed(0) && !book.failed(2));
        assert!(book.layout(1).is_empty(), "the failed chapter has pages");
        assert!(!book.layout(0).is_empty() && !book.layout(2).is_empty());
        assert!(book.pages.iter().all(|p| p.doc != 1));
        let mut out = vec![0u8; 400 * 300];
        let last = book.layout(2).start;
        book.draw(last, &mut out);
        assert!(out.iter().any(|&p| p < 128), "the chapter after it drawn");
        assert!(book.save().is_none(), "a cache kept: the next open would skip the chapter without a word");
    }
}
