//! A book's cache file, as crengine keeps one (experiment 08, step 4): the pages of every document and the glyph masks
//! drawn so far, so that a book opened again lays out only the document being shown and draws without making masks.
//! Little-endian, with the format's version, the page settings and the spine at the top: a cache made with other
//! settings or another spine is not used. Which book a cache file belongs to (its file, size, date) is the reader's
//! to check.

/// Changes whenever the layout or the format does, so that older caches are not used.
pub(crate) const VERSION: u32 = 6; // 2: the line spacing among the page settings; 3: the book's script (its fonts); 4: fixed layout and softened pictures; 5: a border at a page's edge drawn whole, footnotes hidden; 6: a book's direction from its language
pub(crate) const MAGIC: &[u8; 4] = b"INDM";

pub(crate) struct W(pub Vec<u8>);

impl W {
    pub fn u8(&mut self, v: u8) {
        self.0.push(v);
    }
    pub fn u16(&mut self, v: u16) {
        self.0.extend(v.to_le_bytes());
    }
    pub fn u32(&mut self, v: u32) {
        self.0.extend(v.to_le_bytes());
    }
    pub fn i32(&mut self, v: i32) {
        self.0.extend(v.to_le_bytes());
    }
    pub fn u64(&mut self, v: u64) {
        self.0.extend(v.to_le_bytes());
    }
    pub fn f64(&mut self, v: f64) {
        self.u64(v.to_bits());
    }
    pub fn bytes(&mut self, v: &[u8]) {
        self.u32(v.len() as u32);
        self.0.extend(v);
    }
}

pub(crate) struct R<'a>(pub &'a [u8]);

impl<'a> R<'a> {
    pub fn take(&mut self, n: usize) -> Option<&'a [u8]> {
        let (a, b) = (self.0.get(..n)?, &self.0[n..]);
        self.0 = b;
        Some(a)
    }
    pub fn u8(&mut self) -> Option<u8> {
        Some(self.take(1)?[0])
    }
    pub fn u16(&mut self) -> Option<u16> {
        Some(u16::from_le_bytes(self.take(2)?.try_into().ok()?))
    }
    pub fn u32(&mut self) -> Option<u32> {
        Some(u32::from_le_bytes(self.take(4)?.try_into().ok()?))
    }
    pub fn i32(&mut self) -> Option<i32> {
        Some(i32::from_le_bytes(self.take(4)?.try_into().ok()?))
    }
    pub fn u64(&mut self) -> Option<u64> {
        Some(u64::from_le_bytes(self.take(8)?.try_into().ok()?))
    }
    pub fn f64(&mut self) -> Option<f64> {
        Some(f64::from_bits(self.u64()?))
    }
    pub fn bytes(&mut self) -> Option<&'a [u8]> {
        let n = self.u32()? as usize;
        self.take(n)
    }
}

/// The pages of a cache file, or None when they are not what `save` writes (review R3, 2026-12-12): each page's
/// document in the spine (`docs` of them), in the spine's order (pages are found by `partition_point`), its top and
/// bottom finite numbers with the bottom not above the top (a page is drawn from its top's row to its bottom's: the
/// other way round, the slice of the page's rows panicked).
pub(crate) fn pages(r: &mut R, docs: usize) -> Option<Vec<crate::Page>> {
    let n = r.u32()?;
    let page = |r: &mut R| Some(crate::Page { doc: r.u32()? as usize, top: r.f64()?, bottom: r.f64()?, lines: r.u32()? as usize });
    let pages: Vec<crate::Page> = (0..n).map(|_| page(r)).collect::<Option<_>>()?;
    let sound = pages.iter().all(|p| p.doc < docs && p.top.is_finite() && p.bottom.is_finite() && p.top <= p.bottom)
        && pages.windows(2).all(|w| w[0].doc <= w[1].doc);
    sound.then_some(pages)
}

#[cfg(test)]
mod tests {
    use super::*;

    fn page(w: &mut W, doc: u32, top: f64, bottom: f64) {
        w.u32(doc);
        w.f64(top);
        w.f64(bottom);
        w.u32(10);
    }

    #[test]
    fn pages_as_saved_are_read_back() {
        let mut w = W(vec![]);
        w.u32(2);
        page(&mut w, 0, 0.0, 1500.0);
        page(&mut w, 1, 0.0, 800.0);
        let got = pages(&mut R(&w.0), 2).expect("read");
        assert_eq!(got.len(), 2);
        assert_eq!((got[1].doc, got[1].bottom), (1, 800.0));
        // every truncation is refused, none panics
        for n in 0..w.0.len() {
            assert!(pages(&mut R(&w.0[..n]), 2).is_none(), "cut at {n}");
        }
    }

    #[test]
    fn damaged_pages_are_refused() {
        let one = |doc: u32, top: f64, bottom: f64, docs: usize| {
            let mut w = W(vec![]);
            w.u32(1);
            page(&mut w, doc, top, bottom);
            pages(&mut R(&w.0), docs)
        };
        assert!(one(0, 0.0, 10.0, 1).is_some());
        assert!(one(1, 0.0, 10.0, 1).is_none(), "a document past the spine");
        assert!(one(0, 10.0, 0.0, 1).is_none(), "its bottom above its top");
        assert!(one(0, f64::NAN, 10.0, 1).is_none(), "not a number");
        assert!(one(0, 0.0, f64::INFINITY, 1).is_none(), "infinite");
        let mut w = W(vec![]);
        w.u32(2);
        page(&mut w, 1, 0.0, 10.0);
        page(&mut w, 0, 0.0, 10.0);
        assert!(pages(&mut R(&w.0), 2).is_none(), "out of the spine's order");
        // a count far past what the file holds: refused at its end, nothing allocated for the count
        let mut w = W(vec![]);
        w.u32(u32::MAX);
        assert!(pages(&mut R(&w.0), 2).is_none());
    }
}
