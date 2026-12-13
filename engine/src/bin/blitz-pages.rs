//! blitz-pages: lays out a whole unzipped EPUB with the Blitz engine and draws every page. Writes page-NNN.png,
//! timings.json, pages.json (each page's spine item and lines of text) and, with WORDS.json (from experiment 03's
//! spanwords), boxes.json: the same files as experiment 03's cmd/pages, for its tools/linecmp.
//!
//! FONTS_DIR, if given, holds fallback fonts for the generic families: files named *Serif*, *Sans*, *Mono* (and the
//! scripts' own, `fallback_fonts`); the OPF's first dc:language says which come first.
//!
//!     blitz-pages BOOK_DIR OUT_DIR [WORDS.json|-] [FONTS_DIR]

use blitz_engine::{Book, Dir, Options};
use std::sync::Arc;
use std::time::Instant;

mod common;
use common::spine_with_opf;

/// The spine's documents, and the book's language (its OPF's first dc:language, "" when none).
fn spine(dir: &std::path::Path) -> (Vec<String>, String) {
    let (files, opf) = spine_with_opf(|path| std::fs::read_to_string(dir.join(path)).unwrap());
    let lang = opf.find("<dc:language").and_then(|i| {
        let rest = &opf[i..];
        let start = rest.find('>')? + 1;
        Some(rest[start..start + rest[start..].find('<')?].trim().to_string())
    });
    (files, lang.unwrap_or_default())
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let (dir, out) = (std::path::PathBuf::from(&args[1]), &args[2]);
    std::fs::create_dir_all(out).unwrap();
    let t = Instant::now();
    let (files, lang) = spine(&dir);
    let opts = Options { script: blitz_engine::BookScript::from_lang(&lang), ..Options::default() };
    let fonts = args.get(4).map(|d| blitz_engine::fallback_fonts(d)).unwrap_or_default();
    let mut book = Book::open_with_fonts(Arc::new(Dir(dir.clone())), &files, opts, &fonts);
    let layout_ms = t.elapsed().as_secs_f64() * 1e3;

    let (w, h) = (opts.width as usize, opts.height as usize);
    let mut px = vec![0u8; w * h];
    let mut draws = vec![];
    for n in 0..book.pages.len() {
        let s = Instant::now();
        book.draw(n, &mut px);
        draws.push(s.elapsed().as_secs_f64() * 1e3);
        let f = std::fs::File::create(format!("{out}/page-{:03}.png", n + 1)).unwrap();
        let mut enc = png::Encoder::new(f, w as u32, h as u32);
        enc.set_color(png::ColorType::Grayscale);
        enc.write_header().unwrap().write_image_data(&px).unwrap();
    }
    let first = draws[0];
    draws.sort_by(|a, b| a.partial_cmp(b).unwrap());

    let pages: Vec<String> =
        book.pages.iter().map(|p| format!("{{\"spine\":{},\"lines\":{}}}", p.doc, p.lines)).collect();
    std::fs::write(format!("{out}/pages.json"), format!("[{}]", pages.join(","))).unwrap();

    if let Some(words) = args.get(3).filter(|w| *w != "-") {
        // [{"spine":N,"file":"...","id":"wNNNNN"}, ...]
        let raw = std::fs::read_to_string(words).unwrap();
        let mut boxes = vec![];
        for w in raw.split('{').skip(1) {
            let spine: usize = w[w.find("\"spine\":").unwrap() + 8..].split([',', '}']).next().unwrap().trim().parse().unwrap();
            let i = w.find("\"id\":\"").unwrap() + 6;
            let id = &w[i..i + w[i..].find('"').unwrap()];
            let (page, rects) = book.find(spine, id).map(|(p, r)| (p as i64, r)).unwrap_or((-1, vec![]));
            let rs: Vec<String> = rects
                .iter()
                .map(|r| format!("{{\"Min\":{{\"X\":{},\"Y\":{}}},\"Max\":{{\"X\":{},\"Y\":{}}}}}", r[0], r[1], r[2], r[3]))
                .collect();
            boxes.push(format!("{{\"spine\":{spine},\"id\":\"{id}\",\"page\":{page},\"rects\":[{}]}}", rs.join(",")));
        }
        std::fs::write(format!("{out}/boxes.json"), format!("[{}]", boxes.join(","))).unwrap();
    }
    let t = format!(
        "{{\n  \"engine\": \"blitz\",\n  \"layout_ms\": {layout_ms:.1},\n  \"pages\": {},\n  \"draw_first_ms\": {first:.2},\n  \"draw_page_median_ms\": {:.2},\n  \"rss_end_mb\": {:.1}\n}}",
        book.pages.len(),
        draws[draws.len() / 2],
        max_rss_mb()
    );
    std::fs::write(format!("{out}/timings.json"), &t).unwrap();
    println!("{t}");
}

/// Peak resident memory, from /proc (Linux).
fn max_rss_mb() -> f64 {
    let s = std::fs::read_to_string("/proc/self/status").unwrap_or_default();
    s.lines()
        .find(|l| l.starts_with("VmHWM:"))
        .and_then(|l| l.split_whitespace().nth(1)?.parse::<f64>().ok())
        .map(|kb| kb / 1024.0)
        .unwrap_or(0.0)
}
