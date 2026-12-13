//! Glyphs drawn straight into the grey page from a cache of masks, as crengine and the Go engine do, instead of
//! vello_cpu turning every glyph into an outline and strips on every page (experiment 07). `Split` is the scene Blitz's
//! painter draws into: plain glyph runs (a solid colour, no skew, not huge) become placed masks; everything else is
//! recorded for vello_cpu, which then runs only on pages that have something else on them. Pictures still in their
//! files are decoded on the way, at the size drawn (`pictures`).

use anyrender::{
    AntiAliasing, BoxShadowKind, Filter, Glyph, ImageRenderer as _, MaskMode, NonUniformRoundedRect, NormalizedCoord, Paint,
    PaintRef, PaintScene, recording::Scene,
};
use anyrender_vello_cpu::VelloCpuImageRenderer;
use peniko::kurbo::{Affine, Shape, Stroke, Vec2};
use peniko::{BlendMode, Color, Fill, FontData, ImageBrush, ImageQuality, StyleRef};
use std::cell::RefCell;
use std::collections::HashMap;
use std::sync::Arc;

/// Horizontal positions a glyph is drawn at within a pixel (as vello_cpu's own atlas): 4 masks per glyph at most.
const SUBPIXEL: f32 = 4.0;
/// Larger text is left to vello_cpu.
const MAX_SIZE: f32 = 128.0;

#[derive(Clone, PartialEq, Eq, Hash)]
struct Key {
    font: u64,
    index: u32,
    glyph: u32,
    size: u32,
    hint: bool,
    coords: Vec<NormalizedCoord>,
    embolden: (u64, u64),
    subpixel: u8,
}

/// A glyph's coverage, its top-left corner relative to the glyph's origin on whole pixels.
struct Mask {
    left: i32,
    top: i32,
    width: usize,
    height: usize,
    alpha: Vec<u8>,
}

/// The masks drawn so far (None: the glyph has no ink, a space).
#[derive(Default)]
pub struct Cache {
    masks: HashMap<Key, Option<Arc<Mask>>>,
    // a font file's key by its blob: every document loads the book's fonts again, as new blobs (experiment 08)
    fonts: HashMap<u64, u64>,
    /// masks drawn so far, and the time it took (ms; with "parallel", the time on the clock)
    pub made: usize,
    pub made_ms: f64,
}

/// A glyph a page needs that has no mask yet: made once the page is painted, with the others (experiment 08).
struct Pending {
    key: Key,
    font: FontData,
    size: f32,
    coords: Vec<NormalizedCoord>,
    embolden: Vec2,
}

thread_local! {
    // a renderer for each mask size, on each thread that makes masks
    static RENDERERS: RefCell<HashMap<u16, (VelloCpuImageRenderer, Vec<u8>)>> = RefCell::new(HashMap::new());
}

impl Cache {
    /// The masks drawn so far: glyph id, quarter-pixel position, width, height, coverage.
    pub fn masks(&self) -> Vec<(u32, u8, usize, usize, &[u8])> {
        self.masks
            .iter()
            .filter_map(|(k, m)| m.as_ref().map(|m| (k.glyph, k.subpixel, m.width, m.height, m.alpha.as_slice())))
            .collect()
    }

    /// Every mask drawn so far, for the book's cache file.
    pub(crate) fn save(&self, w: &mut crate::saved::W) {
        w.u32(self.masks.len() as u32);
        for (k, m) in &self.masks {
            w.u64(k.font);
            w.u32(k.index);
            w.u32(k.glyph);
            w.u32(k.size);
            w.u8(k.hint as u8);
            w.u16(k.coords.len() as u16);
            k.coords.iter().for_each(|&c| w.u16(c as u16));
            w.u64(k.embolden.0);
            w.u64(k.embolden.1);
            w.u8(k.subpixel);
            match m {
                Some(m) => {
                    w.u8(1);
                    w.i32(m.left);
                    w.i32(m.top);
                    w.u32(m.width as u32);
                    w.u32(m.height as u32);
                    w.0.extend(&m.alpha);
                }
                None => w.u8(0),
            }
        }
    }

    /// The masks of a cache file, added to those drawn so far (None: the file is damaged).
    pub(crate) fn load(&mut self, r: &mut crate::saved::R) -> Option<()> {
        let n = r.u32()?;
        // room made for no more masks than the file can hold (41 bytes the least each): a damaged count, up to 4
        // billion, asked for more memory than there is and ended the reader (review R3)
        self.masks.reserve((n as usize).min(r.0.len() / 41));
        for _ in 0..n {
            let (font, index, glyph, size, hint) = (r.u64()?, r.u32()?, r.u32()?, r.u32()?, r.u8()? != 0);
            let coords = (0..r.u16()?).map(|_| r.u16().map(|c| c as i16)).collect::<Option<_>>()?;
            let (embolden, subpixel) = ((r.u64()?, r.u64()?), r.u8()?);
            let m = match r.u8()? {
                1 => {
                    let (left, top, width, height) = (r.i32()?, r.i32()?, r.u32()? as usize, r.u32()? as usize);
                    // checked: on the devices (32 bits) a damaged width times height wrapped round to a small number,
                    // and the mask was later read past its end
                    let alpha = r.take(width.checked_mul(height)?)?.to_vec();
                    Some(Arc::new(Mask { left, top, width, height, alpha }))
                }
                _ => None,
            };
            self.masks.insert(Key { font, index, glyph, size, hint, coords, embolden, subpixel }, m);
        }
        Some(())
    }

    /// A key for a font file that is the same in every document: its length and its first and last 16 KB, hashed once
    /// per blob.
    fn font_key(&mut self, font: &FontData) -> u64 {
        *self.fonts.entry(font.data.id()).or_insert_with(|| {
            use std::hash::{Hash, Hasher};
            let d = font.data.data();
            let mut h = std::collections::hash_map::DefaultHasher::new();
            d.len().hash(&mut h);
            d[..d.len().min(16384)].hash(&mut h);
            d[d.len().saturating_sub(16384)..].hash(&mut h);
            h.finish()
        })
    }
}

/// The glyph drawn alone, black, by vello_cpu (the same code that drew it in the page before), on a square of three
/// times the text size with the origin a quarter in and five eighths down, and cut to its ink.
fn make(p: &Pending) -> Option<Arc<Mask>> {
    let s = (((3.0 * p.size).ceil() as u16).div_ceil(32) * 32).max(64);
    let (ox, oy) = (s as i32 / 4, s as i32 * 5 / 8);
    RENDERERS.with_borrow_mut(|renderers| {
        let (r, buf) = renderers.entry(s).or_insert_with(|| (VelloCpuImageRenderer::new(s as u32, s as u32), vec![]));
        r.reset();
        let glyph = Glyph { id: p.key.glyph, x: ox as f32 + p.key.subpixel as f32 / SUBPIXEL, y: oy as f32 };
        r.render_to_vec(
            |scene| {
                scene.draw_glyphs(&p.font, p.size, p.key.hint, &p.coords, p.embolden, Fill::NonZero, Color::BLACK, 1.0, Affine::IDENTITY, None, std::iter::once(glyph), AntiAliasing::Enabled);
            },
            buf,
        );
        // the ink's bounds, in one pass row by row
        let s = s as usize;
        let (mut x0, mut x1, mut y0, mut y1) = (s, 0, s, 0);
        for (y, row) in buf.chunks_exact(4 * s).enumerate() {
            let mut inked = row.chunks_exact(4).enumerate().filter(|(_, p)| p[3] != 0).map(|(x, _)| x);
            if let Some(first) = inked.next() {
                let last = inked.last().unwrap_or(first);
                (x0, x1, y0, y1) = (x0.min(first), x1.max(last), y0.min(y), y);
            }
        }
        (y0 < s).then(|| {
            let (width, height) = (x1 - x0 + 1, y1 - y0 + 1);
            let mut alpha = Vec::with_capacity(width * height);
            for y in y0..=y1 {
                alpha.extend((x0..=x1).map(|x| buf[4 * (y * s + x) + 3]));
            }
            Arc::new(Mask { left: x0 as i32 - ox, top: y0 as i32 - oy, width, height, alpha })
        })
    })
}

/// A mask placed on the page: its glyph's origin on whole pixels, and the grey and opacity it is drawn in. Err: the
/// mask is still to be made, `pending[i]`.
struct Placed {
    mask: Result<Arc<Mask>, usize>,
    x: i32,
    y: i32,
    grey: u32,
    alpha: u32,
}

/// The scene Blitz's painter draws a page into.
pub struct Split<'c> {
    cache: &'c mut Cache,
    pictures: &'c mut crate::pictures::Cache,
    /// all text to vello_cpu too, as before the glyph layer
    pub text_to_rest: bool,
    pub rest: Scene,
    /// whether `rest` draws anything (layers alone do not)
    pub rest_draws: bool,
    /// where a picture too large to decode would have been drawn, on the page: left, top, right, bottom (review P5)
    pub too_large: Vec<[i32; 4]>,
    placed: Vec<Placed>,
    pending: Vec<Pending>,
    waiting: HashMap<Key, usize>,
}

impl<'c> Split<'c> {
    pub fn new(cache: &'c mut Cache, pictures: &'c mut crate::pictures::Cache) -> Self {
        Split { cache, pictures, text_to_rest: false, rest: Scene::new(), rest_draws: false, too_large: vec![], placed: vec![], pending: vec![], waiting: HashMap::new() }
    }

    /// Makes the masks the page still needs, all together: on every core with the feature "parallel". After painting,
    /// before `blit` and `boxes`.
    pub fn finish(&mut self) {
        if self.pending.is_empty() {
            return;
        }
        let t = std::time::Instant::now();
        let pending = std::mem::take(&mut self.pending);
        #[cfg(feature = "parallel")]
        let made: Vec<_> = {
            use rayon::prelude::*;
            pending.par_iter().map(make).collect()
        };
        #[cfg(not(feature = "parallel"))]
        let made: Vec<_> = pending.iter().map(make).collect();
        self.placed.retain_mut(|p| match p.mask {
            Err(i) => made[i].clone().map(|m| p.mask = Ok(m)).is_some(),
            Ok(_) => true,
        });
        self.cache.made += made.len();
        for (p, m) in pending.into_iter().zip(made) {
            self.cache.masks.insert(p.key, m);
        }
        self.waiting.clear();
        self.cache.made_ms += t.elapsed().as_secs_f64() * 1e3;
    }

    /// Each placed glyph's ink box on the page: x0, y0, x1, y1.
    pub fn boxes(&self) -> Vec<[i32; 4]> {
        self.placed
            .iter()
            .filter_map(|p| {
                let m = p.mask.as_ref().ok()?;
                let (x, y) = (p.x + m.left, p.y + m.top);
                Some([x, y, x + m.width as i32, y + m.height as i32])
            })
            .collect()
    }

    /// Draws the placed glyphs over `out` (8-bit grey, `width` wide), rows [from, to) only.
    pub fn blit(&self, out: &mut [u8], width: usize, from: usize, to: usize) {
        debug_assert!(self.pending.is_empty(), "finish first");
        for p in &self.placed {
            let Ok(m) = &p.mask else { continue };
            let (x0, y0) = (p.x + m.left, p.y + m.top);
            for my in 0..m.height {
                let y = y0 + my as i32;
                if y < from as i32 || y >= to as i32 {
                    continue;
                }
                let row = &mut out[y as usize * width..(y as usize + 1) * width];
                let src = &m.alpha[my * m.width..(my + 1) * m.width];
                for (mx, &a) in src.iter().enumerate() {
                    let x = x0 + mx as i32;
                    if a == 0 || x < 0 || x >= width as i32 {
                        continue;
                    }
                    let a = a as u32 * p.alpha / 255;
                    let o = &mut row[x as usize];
                    *o = ((*o as u32 * (255 - a) + p.grey * a + 127) / 255) as u8;
                }
            }
        }
    }
}

impl anyrender::RenderContext for Split<'_> {}

impl PaintScene for Split<'_> {
    fn reset(&mut self) {
        self.rest.reset();
        self.rest_draws = false;
        self.placed.clear();
        self.pending.clear();
        self.waiting.clear();
    }

    fn push_layer(
        &mut self,
        fill: Fill,
        blend: impl Into<BlendMode>,
        alpha: f32,
        transform: Affine,
        clip: &impl Shape,
        filter: Option<Arc<Filter>>,
        backdrop_filter: Option<Arc<Filter>>,
    ) {
        self.rest.push_layer(fill, blend, alpha, transform, clip, filter, backdrop_filter);
    }

    fn push_clip_layer(&mut self, fill: Fill, transform: Affine, clip: &impl Shape) {
        self.rest.push_clip_layer(fill, transform, clip);
    }

    fn push_mask_layer(&mut self, fill: Fill, mode: MaskMode, transform: Affine, clip: &impl Shape) {
        self.rest.push_mask_layer(fill, mode, transform, clip);
    }

    fn pop_layer(&mut self) {
        self.rest.pop_layer();
    }

    fn stroke<'a>(&mut self, style: &Stroke, transform: Affine, brush: impl Into<PaintRef<'a>>, brush_transform: Option<Affine>, shape: &impl Shape, aa: AntiAliasing) {
        self.rest_draws = true;
        self.rest.stroke(style, transform, brush, brush_transform, shape, aa);
    }

    fn fill<'a>(&mut self, style: Fill, transform: Affine, brush: impl Into<PaintRef<'a>>, brush_transform: Option<Affine>, shape: &impl Shape, aa: AntiAliasing) {
        let brush = brush.into();
        // Blitz fills the root's background even when it has none, in transparent: nothing to draw
        if let Paint::Solid(c) = brush
            && c.components[3] == 0.0
        {
            return;
        }
        self.rest_draws = true;
        if let Paint::Image(img) = brush {
            let to_brush = brush_transform.unwrap_or(Affine::IDENTITY);
            // a file (an <img>, a CSS background) decoded here at the size drawn; pixels already decoded (an SVG's
            // <image>, by usvg) softened here when the book's pictures are
            let (pic, scale) = if crate::pictures::is_file(img.image) {
                match self.pictures.get(img.image, transform * to_brush) {
                    Ok(p) => p,
                    Err(why) => {
                        if why == crate::pictures::Refused::TooLarge {
                            let r = transform.transform_rect_bbox(shape.bounding_box());
                            self.too_large.push([r.x0.floor() as i32, r.y0.floor() as i32, r.x1.ceil() as i32, r.y1.ceil() as i32]);
                        }
                        return;
                    }
                }
            } else if let Some(pic) = self.pictures.soften(img.image, transform * to_brush) {
                (pic, Affine::IDENTITY)
            } else {
                (img.image.clone(), Affine::IDENTITY)
            };
            let mut sampler = img.sampler;
            // in a fixed-layout book a picture drawn larger than it is (a 600 px manga page on a 1264 px screen) is
            // enlarged bicubic, not bilinear: its lines and lettering crisper (experiment 22, chosen by eye); CSS's
            // crisp-edges and pixelated (Low) kept
            if self.pictures.bicubic
                && sampler.quality == ImageQuality::Medium
                && crate::pictures::enlarged(transform * to_brush * scale)
            {
                sampler.quality = ImageQuality::High;
            }
            let brush = ImageBrush { image: &pic, sampler };
            self.rest.fill(style, transform, Paint::Image(brush), Some(to_brush * scale), shape, aa);
            return;
        }
        self.rest.fill(style, transform, brush, brush_transform, shape, aa);
    }

    fn draw_glyphs<'a, 's: 'a>(
        &'s mut self,
        font: &'a FontData,
        font_size: f32,
        hint: bool,
        normalized_coords: &'a [NormalizedCoord],
        embolden: Vec2,
        style: impl Into<StyleRef<'a>>,
        brush: impl Into<PaintRef<'a>>,
        brush_alpha: f32,
        transform: Affine,
        glyph_transform: Option<Affine>,
        glyphs: impl Iterator<Item = Glyph> + Clone,
        aa: AntiAliasing,
    ) {
        let (style, brush) = (style.into(), brush.into());
        let [a, b, c, d, tx, ty] = transform.as_coeffs();
        let plain = matches!(style, StyleRef::Fill(_))
            && glyph_transform.is_none_or(|g| g == Affine::IDENTITY)
            && (a, b, c, d) == (1.0, 0.0, 0.0, 1.0)
            && font_size <= MAX_SIZE
            && aa == AntiAliasing::Enabled
            && !self.text_to_rest;
        let colour = match brush {
            Paint::Solid(colour) if plain => colour,
            _ => {
                self.rest_draws = true;
                let (s, f): (StyleRef<'a>, _) = (style, brush);
                return self.rest.draw_glyphs(font, font_size, hint, normalized_coords, embolden, s, f, brush_alpha, transform, glyph_transform, glyphs, aa);
            }
        };
        let rgba = colour.to_rgba8();
        let grey = if rgba.r == rgba.g && rgba.g == rgba.b {
            rgba.r as u32
        } else {
            (rgba.r as u32 * 299 + rgba.g as u32 * 587 + rgba.b as u32 * 114) / 1000
        };
        let alpha = (rgba.a as f32 * brush_alpha.clamp(0.0, 1.0)).round() as u32;
        let mut key = Key {
            font: self.cache.font_key(font),
            index: font.index,
            glyph: 0,
            size: font_size.to_bits(),
            hint,
            coords: normalized_coords.to_vec(),
            embolden: (embolden.x.to_bits(), embolden.y.to_bits()),
            subpixel: 0,
        };
        for g in glyphs {
            let (x, y) = (g.x as f64 + tx, g.y as f64 + ty);
            // the nearest quarter pixel across, the nearest pixel down
            let q = (x * SUBPIXEL as f64).round() as i64;
            let (ix, sub) = (q.div_euclid(SUBPIXEL as i64) as i32, q.rem_euclid(SUBPIXEL as i64) as u8);
            key.glyph = g.id;
            key.subpixel = sub;
            let mask = match self.cache.masks.get(&key) {
                Some(Some(m)) => Ok(m.clone()),
                Some(None) => continue, // no ink
                None => Err(*self.waiting.entry(key.clone()).or_insert_with(|| {
                    let coords = normalized_coords.to_vec();
                    self.pending.push(Pending { key: key.clone(), font: font.clone(), size: font_size, coords, embolden });
                    self.pending.len() - 1
                })),
            };
            self.placed.push(Placed { mask, x: ix, y: y.round() as i32, grey, alpha });
        }
    }

    fn draw_box_shadow(
        &mut self,
        transform: Affine,
        box_shape: &NonUniformRoundedRect,
        offset: Vec2,
        spread: f64,
        std_dev: f64,
        color: Color,
        kind: BoxShadowKind,
    ) {
        self.rest_draws = true;
        self.rest.draw_box_shadow(transform, box_shape, offset, spread, std_dev, color, kind);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::saved::{R, W};

    /// One mask's entry as `save` writes it, its size w by h, with `alpha` bytes after it.
    fn entry(w: &mut W, width: u32, height: u32, alpha: usize) {
        w.u64(1);
        w.u32(2);
        w.u32(3);
        w.u32(4);
        w.u8(0);
        w.u16(0); // no coords
        w.u64(0);
        w.u64(0);
        w.u8(0);
        w.u8(1);
        w.i32(0);
        w.i32(0);
        w.u32(width);
        w.u32(height);
        w.0.extend(std::iter::repeat_n(7u8, alpha));
    }

    #[test]
    fn masks_as_saved_are_read_back() {
        let mut w = W(vec![]);
        w.u32(1);
        entry(&mut w, 3, 2, 6);
        let mut c = Cache::default();
        assert!(c.load(&mut R(&w.0)).is_some());
        assert_eq!(c.masks.len(), 1);
        for n in 0..w.0.len() {
            assert!(Cache::default().load(&mut R(&w.0[..n])).is_none(), "cut at {n}");
        }
    }

    #[test]
    fn damaged_masks_are_refused() {
        // a count of 4 billion masks in a file holding one: refused at the file's end, no room made for the count
        let mut w = W(vec![]);
        w.u32(u32::MAX);
        entry(&mut w, 3, 2, 6);
        assert!(Cache::default().load(&mut R(&w.0)).is_none());
        // a size whose bytes the file has not (and, on 32 bits, whose product wraps round)
        let mut w = W(vec![]);
        w.u32(1);
        entry(&mut w, 0x1_0000, 0x1_0000, 6);
        assert!(Cache::default().load(&mut R(&w.0)).is_none());
    }
}
