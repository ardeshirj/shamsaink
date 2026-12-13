//! Pictures decoded when drawn, at the size drawn (experiment 08), as crengine does. Blitz (with
//! `blitz-lazy-images.patch`) reads only a picture's size from its header for layout and keeps the file as it is; the
//! first page that draws it decodes it here, scaled to the pixels it covers, and keeps that for later pages, up to
//! `LIMIT` bytes. A 3625×5250 scan drawn 936 px wide is 5 MB instead of 76.

use peniko::kurbo::Affine;
use peniko::{Blob, ImageAlphaType, ImageData, ImageFormat};
use std::collections::{HashMap, VecDeque};
use std::sync::Arc;

/// The decoded pictures kept, in bytes.
const LIMIT: usize = 24 << 20;

/// The most one picture may take decoded, before it is made small: a picture over it is left blank, as one that cannot
/// be decoded (review R2, 2026-12-12). A book's pictures were decoded whatever their header said: a PNG saying 20000 by
/// 20000 asked for 1.6 GB, a 65535-pixel-square JPEG at 1/8 for 200 MB, against about 186 MB free on the Kindle, and a
/// failed allocation ends the reader at every open of the page. 64 MB keeps a baseline JPEG scan of any size (decoded
/// scaled down), a progressive JPEG up to about 10 megapixels (its coefficients at full size: jpeg_bytes), and a PNG
/// or GIF page up to about 16 megapixels at 8 bits (4 bytes a pixel; a 16-bit one up to about 5.6: other).
const DECODE_LIMIT: usize = 64 << 20;

#[derive(Default)]
pub struct Cache {
    // by the file's blob, the size decoded at and the blur's sigma (its bits); Err: why it was not decoded
    decoded: HashMap<(u64, u32, u32, u32), Result<ImageData, Refused>>,
    order: VecDeque<(u64, u32, u32, u32)>,
    bytes: usize,
    soften: f32,
    /// a picture drawn larger than it is enlarged bicubic, not bilinear (a fixed-layout book's: experiment 22)
    pub bicubic: bool,
}

/// Whether an image's data is the file as it is (Blitz's own decoded pictures are RGBA, 4 bytes a pixel).
pub fn is_file(image: &ImageData) -> bool {
    image.data.len() != 4 * image.width as usize * image.height as usize
}

/// Why a picture is not drawn.
#[derive(Clone, Copy, Debug, PartialEq)]
pub enum Refused {
    /// decoding it would take more than DECODE_LIMIT: the reader draws a note in its place (review R2, P5)
    TooLarge,
    /// it could not be decoded (not a picture, damaged, a format not read): left blank
    Broken,
}

impl Cache {
    /// A cache whose pictures are blurred once scaled, by a Gaussian of sigma `soften` pixels (0: not; `Options::soften`).
    pub fn new(soften: f32) -> Cache {
        Cache { soften, ..Default::default() }
    }

    /// The file `image` decoded at the size it is drawn under `transform` (the brush's to the page's pixels), never
    /// larger than it is, and the transform that puts it where the whole picture was; why not, if it is not decoded.
    pub fn get(&mut self, image: &ImageData, transform: Affine) -> Result<(ImageData, Affine), Refused> {
        let [a, b, c, d, _, _] = transform.as_coeffs();
        let (w, h) = (image.width, image.height);
        if w == 0 || h == 0 {
            return Err(Refused::Broken); // a header saying no size (clamp(1, 0) below would panic)
        }
        let size = |n: u32, s: f64| ((n as f64 * s).ceil() as u32).clamp(1, n);
        let (tw, th) = (size(w, a.hypot(b)), size(h, c.hypot(d)));
        // the softening is meant on the screen: a picture drawn larger than it is (decoded at its own size) is
        // blurred that much less before it is enlarged
        let sigma = self.soften / a.hypot(b).max(c.hypot(d)).max(1.0) as f32;
        let key = (image.data.id(), tw, th, sigma.to_bits());
        if !self.decoded.contains_key(&key) {
            let pic = decode(image.data.data(), tw, th, sigma);
            self.add(key, pic);
        }
        let pic = self.decoded[&key].clone()?;
        Ok((pic, Affine::scale_non_uniform(w as f64 / tw as f64, h as f64 / th as f64)))
    }

    /// Pixels already decoded (an SVG's `<image>`, decoded by usvg at its own size), blurred as `get` blurs a file's
    /// (the sigma meant on the screen, under `transform`), kept as they are kept; None when pictures are not softened.
    pub fn soften(&mut self, image: &ImageData, transform: Affine) -> Option<ImageData> {
        if self.soften <= 0.0 || image.format != ImageFormat::Rgba8 {
            return None;
        }
        let [a, b, c, d, _, _] = transform.as_coeffs();
        let sigma = self.soften / a.hypot(b).max(c.hypot(d)) as f32;
        if !(sigma > 0.0 && sigma.is_finite()) {
            return None;
        }
        let key = (image.data.id(), image.width, image.height, sigma.to_bits());
        if !self.decoded.contains_key(&key) {
            let mut px = image.data.data().to_vec();
            blur_picture(&mut px, image.width as usize, image.height as usize, sigma);
            let pic = ImageData { data: Blob::new(Arc::new(px)), ..image.clone() };
            self.add(key, Ok(pic));
        }
        self.decoded[&key].clone().ok()
    }

    fn add(&mut self, key: (u64, u32, u32, u32), pic: Result<ImageData, Refused>) {
        self.bytes += pic.as_ref().map_or(0, |p| p.data.len());
        self.decoded.insert(key, pic);
        self.order.push_back(key);
        // the oldest let go, keeping the one just added
        while self.bytes > LIMIT && self.order.len() > 1 {
            let old = self.order.pop_front().unwrap();
            if let Some(Ok(p)) = self.decoded.remove(&old) {
                self.bytes -= p.data.len();
            }
        }
    }
}

/// Whether a picture under `transform` (its pixels to the page's) is drawn larger than it is.
pub fn enlarged(transform: Affine) -> bool {
    let [a, b, c, d, _, _] = transform.as_coeffs();
    a.hypot(b) > 1.01 || c.hypot(d) > 1.01
}

/// Decodes a picture at width × height: a JPEG already scaled down while decoded (1/2, 1/4 or 1/8: the smallest at
/// least nine tenths of the size, as the time goes with the decoded size), anything else at full size, then each pixel
/// the average of those it covers (or, up to a tenth larger, the nearest).
fn decode(file: &[u8], width: u32, height: u32, soften: f32) -> Result<ImageData, Refused> {
    let (w, h, channels, px) = match jpeg(file, width, height) {
        Jpeg::Decoded(p) => p,
        Jpeg::TooLarge => return Err(Refused::TooLarge), // nor tried by the image crate, which would decode it at full size
        Jpeg::Other => other(file)?,
    };
    let mut px = shrink(&px, w, h, channels, width, height);
    if soften > 0.0 {
        blur_picture(&mut px, width as usize, height as usize, soften);
    }
    Ok(ImageData {
        data: Blob::new(Arc::new(px)),
        format: ImageFormat::Rgba8,
        alpha_type: ImageAlphaType::Alpha,
        width,
        height,
    })
}

/// RGBA pixels blurred by a Gaussian of `sigma` pixels: a grey, opaque picture (a manga's page) in one channel, a
/// quarter of the work.
fn blur_picture(px: &mut [u8], w: usize, h: usize, sigma: f32) {
    if px.chunks_exact(4).all(|p| p[0] == p[1] && p[1] == p[2] && p[3] == 255) {
        let mut grey: Vec<u8> = px.chunks_exact(4).map(|p| p[0]).collect();
        blur(&mut grey, w, h, 1, sigma);
        for (p, g) in px.chunks_exact_mut(4).zip(grey) {
            p[..3].fill(g);
        }
    } else {
        blur(px, w, h, 4, sigma);
    }
}

/// Any picture but a JPEG jpeg() decodes, by the image crate at full size: its size and colours read from its header
/// first, refused when decoding it would take more than DECODE_LIMIT. That is its pixels as decoded (a 16-bit PNG's
/// 8 bytes a pixel) and, unless they are 8-bit RGB or RGBA already, their RGB or RGBA copy; and never more than 4
/// bytes a pixel counted (review R2's first rule, kept).
fn other(file: &[u8]) -> Result<(u32, u32, usize, Vec<u8>), Refused> {
    use image::ImageDecoder;
    fn broken<E>(_: E) -> Refused {
        Refused::Broken
    }
    let d = image::ImageReader::new(std::io::Cursor::new(file)).with_guessed_format().map_err(broken)?.into_decoder().map_err(broken)?;
    let (w, h) = d.dimensions();
    let pixels = w as u64 * h as u64;
    let color = d.color_type();
    let copy = match color {
        image::ColorType::Rgb8 | image::ColorType::Rgba8 => 0, // into_rgb8 and into_rgba8 keep its own buffer
        _ => pixels * if color.has_alpha() { 4 } else { 3 },
    };
    if pixels * 4 > DECODE_LIMIT as u64 || d.total_bytes().saturating_add(copy) > DECODE_LIMIT as u64 {
        return Err(Refused::TooLarge);
    }
    let img = image::DynamicImage::from_decoder(d).map_err(broken)?;
    let (w, h) = (img.width(), img.height());
    Ok(if img.color().has_alpha() { (w, h, 4, img.into_rgba8().into_raw()) } else { (w, h, 3, img.into_rgb8().into_raw()) })
}

/// What jpeg() made of a file.
enum Jpeg {
    /// Decoded, scaled down: width, height, channels (1 or 3), pixels.
    Decoded((u32, u32, usize, Vec<u8>)),
    /// Its header says decoding it would take more than DECODE_LIMIT: not decoded at all.
    TooLarge,
    /// Not a JPEG, one in colours left to the image crate (16-bit grey, CMYK), or one it could not decode.
    Other,
}

fn jpeg(file: &[u8], width: u32, height: u32) -> Jpeg {
    if !file.starts_with(&[0xFF, 0xD8]) {
        return Jpeg::Other;
    }
    let mut d = jpeg_decoder::Decoder::new(file);
    let near = |n: u32| (n * 9).div_ceil(10).min(u16::MAX as u32) as u16;
    // its header first: info() gives the full size only until scale() (then the scaled one)
    let (Ok(()), Some(info)) = (d.read_info(), d.info()) else { return Jpeg::Other };
    let Ok((w, h)) = d.scale(near(width), near(height)) else { return Jpeg::Other };
    if jpeg_bytes(&info, w, h) > DECODE_LIMIT as u64 {
        return Jpeg::TooLarge;
    }
    let channels = match info.pixel_format {
        jpeg_decoder::PixelFormat::L8 => 1,
        jpeg_decoder::PixelFormat::RGB24 => 3,
        _ => return Jpeg::Other, // 16-bit grey, CMYK: left to the image crate
    };
    match d.decode() {
        Ok(px) => Jpeg::Decoded((w as u32, h as u32, channels, px)),
        Err(_) => Jpeg::Other,
    }
}

/// The bytes jpeg-decoder takes for a JPEG decoded at w × h (scaled down): its pixels at that size, 3 bytes each at
/// most; and for a progressive JPEG its coefficients first, at full size whatever the scale, 2 bytes a sample for
/// every 8 × 8 block of every component (decoder.rs, at the first scan). Each component counted at full size and the
/// picture rounded up to 16 pixels, as no sampling is smaller: 6 bytes a pixel for colour, a 4:2:0 file's 3 over
/// counted (review of R2, P1).
///
/// A lossless JPEG (SOF3) is decoded at full size whatever the scale, into 16-bit planes and a 16-bit output before its
/// 8-bit pixels (lossless.rs): 5 bytes a sample at full size (the review of R2's second look, 2026-12-12).
fn jpeg_bytes(info: &jpeg_decoder::ImageInfo, w: u16, h: u16) -> u64 {
    use jpeg_decoder::CodingProcess::*;
    let scaled = w as u64 * h as u64 * 3;
    let components = match info.pixel_format {
        jpeg_decoder::PixelFormat::L8 | jpeg_decoder::PixelFormat::L16 => 1,
        jpeg_decoder::PixelFormat::RGB24 => 3,
        jpeg_decoder::PixelFormat::CMYK32 => 4,
    };
    let up = |n: u16| (n as u64).div_ceil(16) * 16;
    match info.coding_process {
        DctSequential => scaled,
        DctProgressive => scaled + up(info.width) * up(info.height) * components * 2,
        Lossless => info.width as u64 * info.height as u64 * components * 5,
    }
}

/// RGBA at width × height (no more than a little larger than the source) from 1, 3 or 4 channels: each pixel the average of the source
/// pixels it covers, colours weighted by their opacity (a transparent pixel's colour counts for nothing), one row of
/// sums at a time.
fn shrink(px: &[u8], w: u32, h: u32, channels: usize, width: u32, height: u32) -> Vec<u8> {
    let (w, h, tw, th) = (w as usize, h as usize, width as usize, height as usize);
    let span = |i: usize, from: usize, to: usize| (i * from / to, ((i + 1) * from / to).max(i * from / to + 1));
    let cols: Vec<(usize, usize)> = (0..tw).map(|x| span(x, w, tw)).collect();
    let mut out = Vec::with_capacity(tw * th * 4);
    let mut sums = vec![0u64; tw * 4];
    for ty in 0..th {
        let (y0, y1) = span(ty, h, th);
        sums.fill(0);
        for y in y0..y1 {
            let row = &px[y * w * channels..(y + 1) * w * channels];
            for (tx, &(x0, x1)) in cols.iter().enumerate() {
                let s = &mut sums[4 * tx..4 * tx + 4];
                for p in row[x0 * channels..x1 * channels].chunks_exact(channels) {
                    let (r, g, b, a) = match channels {
                        1 => (p[0], p[0], p[0], 255),
                        3 => (p[0], p[1], p[2], 255),
                        _ => (p[0], p[1], p[2], p[3]),
                    };
                    let a64 = a as u64;
                    s[0] += r as u64 * a64;
                    s[1] += g as u64 * a64;
                    s[2] += b as u64 * a64;
                    s[3] += a64;
                }
            }
        }
        for (tx, &(x0, x1)) in cols.iter().enumerate() {
            let (n, s) = (((x1 - x0) * (y1 - y0)) as u64, &sums[4 * tx..4 * tx + 4]);
            let a = s[3];
            if a == 0 {
                out.extend([0, 0, 0, 0]);
            } else {
                out.extend(s[..3].iter().map(|&v| ((v + a / 2) / a) as u8));
                out.push(((a + n / 2) / n) as u8);
            }
        }
    }
    out
}

/// Blurs pixels of `n` channels (width × height) in place by a Gaussian of sigma `sigma` pixels (to 2.5 sigma: past it
/// a weight is under a thousandth), along the rows then down the columns, its weights in 65536ths, the edges repeated.
/// The columns a whole row at a time, so memory is read in order.
fn blur(px: &mut [u8], width: usize, height: usize, n: usize, sigma: f32) {
    let r = (sigma * 2.5).ceil() as usize;
    let raw: Vec<f32> = (0..=2 * r).map(|i| (-(((i as f32) - r as f32).powi(2)) / (2.0 * sigma * sigma)).exp()).collect();
    let sum: f32 = raw.iter().sum();
    let k: Vec<u32> = raw.iter().map(|w| (w / sum * 65536.0).round() as u32).collect();
    let row = width * n;
    let mut tmp = vec![0u8; px.len()];
    // along each row: the row copied with its edge pixels repeated r times on each side, so the sums need no bounds
    let mut line = vec![0u8; (width + 2 * r) * n];
    for (src, dst) in px.chunks_exact(row).zip(tmp.chunks_exact_mut(row)) {
        line[..r * n].iter_mut().enumerate().for_each(|(i, v)| *v = src[i % n]);
        line[r * n..r * n + row].copy_from_slice(src);
        line[r * n + row..].iter_mut().enumerate().for_each(|(i, v)| *v = src[row - n + i % n]);
        for (x, d) in dst.iter_mut().enumerate() {
            let mut acc = 32768u32;
            for (j, &w) in k.iter().enumerate() {
                acc += line[x + j * n] as u32 * w;
            }
            *d = (acc >> 16).min(255) as u8;
        }
    }
    // down the columns: each row the weighted sum of the rows around it
    let mut acc = vec![0u32; row];
    for y in 0..height {
        acc.fill(32768);
        for (j, &w) in k.iter().enumerate() {
            let from = (y + j).saturating_sub(r).min(height - 1) * row;
            for (a, &v) in acc.iter_mut().zip(&tmp[from..from + row]) {
                *a += v as u32 * w;
            }
        }
        for (d, a) in px[y * row..(y + 1) * row].iter_mut().zip(&acc) {
            *d = (a >> 16).min(255) as u8;
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use image::ImageEncoder;

    fn png(w: u32, h: u32) -> Vec<u8> {
        let mut out = vec![];
        let px = vec![0u8; (w * h) as usize];
        image::codecs::png::PngEncoder::new(&mut out).write_image(&px, w, h, image::ExtendedColorType::L8).unwrap();
        out
    }

    fn png16(w: u32, h: u32) -> Vec<u8> {
        let mut out = vec![];
        let px = vec![0u8; (w * h * 8) as usize];
        image::codecs::png::PngEncoder::new(&mut out).write_image(&px, w, h, image::ExtendedColorType::Rgba16).unwrap();
        out
    }

    /// A small colour JPEG whose header (SOF0) is made to say w by h: no file that size need be made.
    fn jpeg_saying(w: u16, h: u16) -> Vec<u8> {
        let mut out = vec![];
        image::codecs::jpeg::JpegEncoder::new(&mut out).write_image(&[0u8; 192], 8, 8, image::ExtendedColorType::Rgb8).unwrap();
        let sof = out.windows(2).position(|m| m == [0xFF, 0xC0]).unwrap();
        out[sof + 5..sof + 7].copy_from_slice(&h.to_be_bytes());
        out[sof + 7..sof + 9].copy_from_slice(&w.to_be_bytes());
        out
    }

    /// The same, its header saying progressive (SOF2): only its header is read before it is refused.
    fn progressive_saying(w: u16, h: u16) -> Vec<u8> {
        coded_as(jpeg_saying(w, h), 0xC2)
    }

    /// A small grey JPEG whose header (SOF0) is made to say w by h.
    fn grey_saying(w: u16, h: u16) -> Vec<u8> {
        let mut out = vec![];
        image::codecs::jpeg::JpegEncoder::new(&mut out).write_image(&[0u8; 64], 8, 8, image::ExtendedColorType::L8).unwrap();
        let sof = out.windows(2).position(|m| m == [0xFF, 0xC0]).unwrap();
        out[sof + 5..sof + 7].copy_from_slice(&h.to_be_bytes());
        out[sof + 7..sof + 9].copy_from_slice(&w.to_be_bytes());
        out
    }

    /// A JPEG's frame marker made to say another coding (SOF2 progressive, SOF3 lossless).
    fn coded_as(mut jpeg: Vec<u8>, sof: u8) -> Vec<u8> {
        let at = jpeg.windows(2).position(|m| m == [0xFF, 0xC0]).unwrap();
        jpeg[at + 1] = sof;
        jpeg
    }

    #[test]
    fn a_picture_within_the_limit_is_decoded() {
        let p = decode(&png(64, 48), 32, 24, 0.0).expect("decoded");
        assert_eq!((p.width, p.height), (32, 24));
        // a JPEG, by jpeg-decoder
        let mut j = vec![];
        image::codecs::jpeg::JpegEncoder::new(&mut j).write_image(&[90u8; 64 * 48 * 3], 64, 48, image::ExtendedColorType::Rgb8).unwrap();
        assert!(matches!(jpeg(&j, 32, 24), Jpeg::Decoded((64, 48, 3, _)) | Jpeg::Decoded((32, 24, 3, _))));
        assert_eq!(decode(&j, 32, 24, 0.0).ok().map(|p| (p.width, p.height)), Some((32, 24)));
    }

    #[test]
    fn a_picture_over_the_limit_is_not_decoded() {
        // 4200 × 4000 grey: 16.8 MB as it is, 67 MB as RGBA (review R2)
        assert!(matches!(decode(&png(4200, 4000), 420, 400, 0.0), Err(Refused::TooLarge)));
        // 60000 × 60000 by its header: 7500 × 7500 × 3 bytes even at 1/8, then 14 GB for the image crate
        let big = jpeg_saying(60000, 60000);
        assert!(matches!(jpeg(&big, 1000, 1000), Jpeg::TooLarge));
        assert!(matches!(decode(&big, 1000, 1000, 0.0), Err(Refused::TooLarge)));
    }

    #[test]
    fn a_progressive_jpeg_is_counted_at_full_size() {
        // 8000 × 8000 at 1/8 is 3 MB of pixels; its coefficients, at full size, take 384 MB (review of R2, P1)
        assert!(matches!(jpeg(&progressive_saying(8000, 8000), 1000, 1000), Jpeg::TooLarge));
        assert!(matches!(decode(&progressive_saying(8000, 8000), 1000, 1000, 0.0), Err(Refused::TooLarge)));
        // the same size baseline is decoded a row of blocks at a time: not refused for its size
        assert!(!matches!(jpeg(&jpeg_saying(8000, 8000), 1000, 1000), Jpeg::TooLarge));
        // a progressive one within the limit: 3000 × 3000 is 54 MB of coefficients and 27 MB of pixels at full size
        assert!(matches!(jpeg(&progressive_saying(2000, 2000), 1000, 1000), Jpeg::Decoded(_) | Jpeg::Other));
        assert!(matches!(jpeg(&progressive_saying(3000, 3000), 3000, 3000), Jpeg::TooLarge));
    }

    #[test]
    fn a_lossless_jpeg_is_counted_at_full_size() {
        // grey (a lossless frame takes quantization table 0 only, as a grey JPEG's one component): 4000 × 4000 at 1/8
        // is 0.75 MB of pixels as a baseline JPEG, 80 MB as a lossless one, all at full size
        let lossless = coded_as(grey_saying(4000, 4000), 0xC3);
        assert!(matches!(jpeg(&lossless, 500, 500), Jpeg::TooLarge));
        assert!(matches!(decode(&lossless, 500, 500, 0.0), Err(Refused::TooLarge)));
        assert!(!matches!(jpeg(&grey_saying(4000, 4000), 500, 500), Jpeg::TooLarge));
        // a small one is not refused for its size
        assert!(!matches!(jpeg(&coded_as(grey_saying(64, 64), 0xC3), 64, 64), Jpeg::TooLarge));
    }

    #[test]
    fn a_16_bit_png_is_counted_as_decoded() {
        // 2400 × 2400 RGBA, 16 bits: 46 MB decoded and 23 MB as 8-bit RGBA, over the limit; as 4 bytes a pixel it
        // would have passed (review of R2, P4)
        assert!(matches!(decode(&png16(2400, 2400), 240, 240, 0.0), Err(Refused::TooLarge)));
        let p = decode(&png16(64, 48), 32, 24, 0.0).expect("a small one decoded");
        assert_eq!((p.width, p.height), (32, 24));
    }

    #[test]
    fn a_header_saying_no_size_is_left_blank() {
        let image = ImageData {
            data: Blob::new(Arc::new(png(4, 4))),
            format: ImageFormat::Rgba8,
            alpha_type: ImageAlphaType::Alpha,
            width: 0,
            height: 4,
        };
        assert!(matches!(Cache::new(0.0).get(&image, Affine::IDENTITY), Err(Refused::Broken)));
    }
}
