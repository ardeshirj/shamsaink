//! What the blitz-* tools share (review R26, 2026-12-12): the spine read from an EPUB's OPF, a grey page as a PNG,
//! timings, memory, and the boxes a marked word refreshes. Each tool takes it with `mod common;` and uses what it needs.
#![allow(dead_code)] // each tool uses only some of it

use blitz_engine::Source;
use std::time::Instant;

/// The spine's documents (paths from the EPUB's root), from the OPF the container names, and the OPF's text; `text`
/// reads a file of the EPUB by its path.
pub fn spine_with_opf(text: impl Fn(&str) -> String) -> (Vec<String>, String) {
    let attr = |tag: &str, name: &str| -> Option<String> {
        let i = tag.find(&format!("{name}=\""))? + name.len() + 2;
        Some(tag[i..i + tag[i..].find('"')?].to_string())
    };
    let container = text("META-INF/container.xml");
    let opf_path = attr(&container[container.find("<rootfile").unwrap()..], "full-path").unwrap();
    let opf = text(&opf_path);
    let base = opf_path.rsplit_once('/').map(|(b, _)| format!("{b}/")).unwrap_or_default();
    let mut hrefs = std::collections::HashMap::new();
    for item in opf.split("<item ").skip(1) {
        let tag = &item[..item.find('>').unwrap()];
        if let (Some(id), Some(href)) = (attr(tag, "id"), attr(tag, "href")) {
            hrefs.insert(id, href);
        }
    }
    let files = opf
        .split("<itemref ")
        .skip(1)
        .filter_map(|r| attr(&r[..r.find('>').unwrap()], "idref"))
        .filter_map(|id| hrefs.get(&id).map(|h| format!("{base}{h}")))
        .collect();
    (files, opf)
}

/// The spine of an EPUB unpacked in dir.
pub fn spine_in_dir(dir: &std::path::Path) -> Vec<String> {
    spine_with_opf(|path| std::fs::read_to_string(dir.join(path)).unwrap()).0
}

/// The spine of an EPUB read through the engine's Source (a folder or a zip).
pub fn spine(src: &dyn Source) -> Vec<String> {
    spine_with_opf(|path| String::from_utf8(src.read(path).unwrap_or_else(|| panic!("no {path}"))).unwrap()).0
}

/// A grey page (one byte a pixel, w×h) written as a PNG.
pub fn png(path: &str, w: usize, h: usize, px: &[u8]) {
    let mut enc = png::Encoder::new(std::fs::File::create(path).unwrap(), w as u32, h as u32);
    enc.set_color(png::ColorType::Grayscale);
    enc.write_header().unwrap().write_image_data(px).unwrap();
}

/// Milliseconds since t.
pub fn ms(t: Instant) -> f64 {
    t.elapsed().as_secs_f64() * 1e3
}

/// Resident memory now, from /proc (Linux).
pub fn rss_mb() -> f64 {
    let s = std::fs::read_to_string("/proc/self/status").unwrap_or_default();
    s.lines()
        .find(|l| l.starts_with("VmRSS:"))
        .and_then(|l| l.split_whitespace().nth(1)?.parse::<f64>().ok())
        .map(|kb| kb / 1024.0)
        .unwrap_or(0.0)
}

/// A rectangle around all these boxes, a few pixels wider, within the page: [left, top, right, bottom].
pub fn around(boxes: &[[i32; 4]], w: usize, h: usize) -> [usize; 4] {
    let pad = 4;
    let l = boxes.iter().map(|b| b[0]).min().unwrap() - pad;
    let t = boxes.iter().map(|b| b[1]).min().unwrap() - pad;
    let r = boxes.iter().map(|b| b[2]).max().unwrap() + pad;
    let b = boxes.iter().map(|b| b[3]).max().unwrap() + pad;
    [l.max(0) as usize, t.max(0) as usize, (r.max(0) as usize).min(w), (b.max(0) as usize).min(h)]
}

/// The rectangle holding both.
pub fn union(a: [usize; 4], b: [usize; 4]) -> [usize; 4] {
    [a[0].min(b[0]), a[1].min(b[1]), a[2].max(b[2]), a[3].max(b[3])]
}

/// The bar under a word's box: [left, top, right, bottom], just under the lowest ink of the box's line (the deepest
/// descender across the page's width, so every bar on a line is level; a box is the line's whole height).
pub fn bar(page: &[u8], w: usize, b: [i32; 4]) -> [i32; 4] {
    let (gap, thick) = (3, 4);
    let h = page.len() / w;
    let (t, bt) = (b[1].max(0) as usize, (b[3].max(0) as usize).min(h));
    let ink = (t..bt).rev().find(|&y| page[y * w..(y + 1) * w].iter().any(|&p| p < 128)).unwrap_or(bt) as i32;
    [b[0], ink + 1 + gap, b[2], ink + 1 + gap + thick]
}
