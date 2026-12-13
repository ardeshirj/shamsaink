package library

import (
	"archive/zip"
	"bytes"
	"cmp"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif" // the pictures a cover may be (EPUB's core media types)
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/image/draw"
)

// A book's cover, made small (2026-11-23): its picture (Book.Cover, found by the scan) decoded once, at about a tile's
// size, kept as DIR/covers/HASH.rgb by the book's hash (a new edition has its own; identical copies share one), so the
// library reads a small file and never decodes a cover as it is shown (Holmes's 1400×2100 JPEG: 0.45 s to decode on the
// Kindle). Made in the background while the library is open (librarycovers.go); a missing one is made again.
// Kept in colour, as raw pixels (2026-11-24, experiment 19): a colour screen shows it in colour, a grey one its grey;
// read in 6–8 ms on the Kobo, quicker than the grey PNG it replaces (9 ms), for about 320 KB a book. A cover kept as a
// PNG before is made again. docs/DESIGN.md, "Covers".

// The most a cover picture may be, a book's or a catalogue's (2026-12-07, the maintainer: a cap on each picture): its
// file and its pixels, read before it is decoded. Decoding takes memory by the pixels, not the file: a 6000×9000 JPEG of
// a few MB would take over 200 MB, more than the Kindle has free. Measured then: the books on the Kobo, their largest
// picture 8 KB to 1.16 MB (median 360 KB); FarsiEPUB's covers 1600×2589 (4.1 MP, 90–130 KB), Wikisource's 500 px
// wide, up to 670 KB. A picture over either is not shown: its cover of words is.
const (
	MaxPictureBytes  = 2 << 20
	MaxPicturePixels = 12_000_000
)

// overCap tells whether a picture of w by h is over MaxPicturePixels, or has no size. Counted in 64 bits: the reader
// is a 32-bit program, where a JPEG's 50000 by 50000 overflowed int and passed the cap (review R1). Generic so the
// test can give it 32-bit sizes on a 64-bit computer, where int cannot overflow.
func overCap[T ~int | ~int32](w, h T) bool {
	return w <= 0 || h <= 0 || int64(w)*int64(h) > MaxPicturePixels
}

// ErrTooLarge is a picture over MaxPictureBytes or MaxPicturePixels.
var ErrTooLarge = errors.New("picture too large")

// DecodePicture decodes a cover picture from r, refusing one over MaxPictureBytes or MaxPicturePixels before it is
// decoded (ErrTooLarge).
func DecodePicture(r io.Reader) (image.Image, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxPictureBytes+1))
	if err != nil {
		return nil, err
	}
	if len(b) > MaxPictureBytes {
		return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, MaxPictureBytes)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if overCap(cfg.Width, cfg.Height) {
		return nil, fmt.Errorf("%w: %d×%d pixels", ErrTooLarge, cfg.Width, cfg.Height)
	}
	pic, _, err := image.Decode(bytes.NewReader(b))
	return pic, err
}

// CoverFile is where a book's small cover is kept.
func CoverFile(dir, hash string) string { return filepath.Join(dir, "covers", hash+".rgb") }

// oldCoverFile is where it was kept before 2026-11-24 (grey, a PNG): removed once the new one is made.
func oldCoverFile(dir, hash string) string { return filepath.Join(dir, "covers", hash+".png") }

// CoversMade are the hashes whose small cover is kept, read in one listing of DIR/covers.
func CoversMade(dir string) map[string]bool {
	made := map[string]bool{}
	es, _ := os.ReadDir(filepath.Join(dir, "covers"))
	for _, e := range es {
		if h, ok := strings.CutSuffix(e.Name(), ".rgb"); ok && !strings.HasPrefix(h, ".") {
			made[h] = true
		}
	}
	return made
}

// A Cover is a small cover as kept: W by H pixels, three bytes each (red, green, blue), row by row.
type Cover struct {
	W, H int
	RGB  []byte
}

// coverHead is the kept file's start: its width and height, four bytes each, little-endian; the pixels follow.
const coverHead = 8

// ReadCover reads a kept cover.
func ReadCover(file string) (Cover, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return Cover{}, err
	}
	if len(b) < coverHead {
		return Cover{}, fmt.Errorf("%s: too short", file)
	}
	c := Cover{W: int(binary.LittleEndian.Uint32(b)), H: int(binary.LittleEndian.Uint32(b[4:])), RGB: b[coverHead:]}
	if c.W <= 0 || c.H <= 0 || len(c.RGB) != c.W*c.H*3 {
		return Cover{}, fmt.Errorf("%s: %d by %d, %d bytes", file, c.W, c.H, len(c.RGB))
	}
	return c, nil
}

// Grey is the cover's grey: each pixel's light, green weighing most (as image/color's GrayModel, and the screen's).
func (c Cover) Grey() *image.Gray {
	g := image.NewGray(image.Rect(0, 0, c.W, c.H))
	for i := range g.Pix {
		p := c.RGB[i*3 : i*3+3]
		g.Pix[i] = uint8((19595*uint32(p[0]) + 38470*uint32(p[1]) + 7471*uint32(p[2]) + 1<<15) >> 16)
	}
	return g
}

// MakeCover makes book b's small cover from its picture: its shape kept, scaled to the least size that fills a w by h
// box (the tile cuts what is over), written whole (a hidden name, then renamed) so a half-made one is never read.
func MakeCover(dir string, b Book, w, h int) error {
	if b.Cover == "" {
		return fmt.Errorf("%s: no cover", b.Path)
	}
	pic, err := decodeCover(filepath.Join(dir, b.Path), b.Cover)
	if err != nil {
		return err
	}
	if err := writeCover(CoverFile(dir, b.Hash), shrink(pic, w, h)); err != nil {
		return err
	}
	os.Remove(oldCoverFile(dir, b.Hash))
	return nil
}

// decodeCover decodes the picture at cover (its path inside the EPUB) of the EPUB file.
func decodeCover(file, cover string) (image.Image, error) {
	z, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name == cover {
			rc, err := f.Open()
			if err != nil {
				return nil, err
			}
			pic, err := DecodePicture(rc) // capped: a picture too large is not decoded (its cover of words shown)
			rc.Close()
			if err != nil {
				return nil, fmt.Errorf("%s: %s: %w", filepath.Base(file), cover, err)
			}
			return pic, nil
		}
	}
	return nil, fmt.Errorf("%s: %s not in the EPUB", filepath.Base(file), cover)
}

// A catalogue's book's cover (2026-12-07): its picture as the feed links it (opds.Cover), downloaded while its page is
// shown (librarycatcovers.go), capped as a book's (DecodePicture), made small as a book's (shrink) and kept as
// DIR/cache/catalogue-covers/KEY.rgb by its address, the PictureCoversKept last used (about 320 KB each).

// PictureCoversKept is how many catalogue covers are kept: ten pages of twelve.
const PictureCoversKept = 120

// PictureCoverFile is where the cover picture at addr is kept.
func PictureCoverFile(dir, addr string) string {
	sum := sha256.Sum256([]byte(addr))
	return filepath.Join(dir, "cache", "catalogue-covers", hex.EncodeToString(sum[:12])+".rgb")
}

// PictureCoversMade are the catalogue covers kept, by file, read in one listing.
func PictureCoversMade(dir string) map[string]bool {
	made := map[string]bool{}
	d := filepath.Join(dir, "cache", "catalogue-covers")
	es, _ := os.ReadDir(d)
	for _, e := range es {
		if strings.HasSuffix(e.Name(), ".rgb") && !strings.HasPrefix(e.Name(), ".") {
			made[filepath.Join(d, e.Name())] = true
		}
	}
	return made
}

// UsePictureCover marks the cover at file as just used: the newest, so the oldest removed are those unused longest
// (prunePictureCovers goes by the time a file was last changed).
func UsePictureCover(file string) {
	now := time.Now()
	os.Chtimes(file, now, now)
}

// MakePictureCover makes a cover from the picture b (capped: DecodePicture) at the least size filling w by h, kept at
// file (PictureCoverFile); those unused longest beyond PictureCoversKept are removed (UsePictureCover).
func MakePictureCover(file string, b []byte, w, h int) error {
	pic, err := DecodePicture(bytes.NewReader(b))
	if err != nil {
		return err
	}
	if err := writeCover(file, shrink(pic, w, h)); err != nil {
		return err
	}
	prunePictureCovers(filepath.Dir(file), PictureCoversKept)
	return nil
}

// prunePictureCovers removes the oldest covers of folder d beyond keep.
func prunePictureCovers(d string, keep int) {
	es, _ := os.ReadDir(d)
	type kept struct {
		name string
		at   int64
	}
	var ks []kept
	for _, e := range es {
		if i, err := e.Info(); err == nil && strings.HasSuffix(e.Name(), ".rgb") && !strings.HasPrefix(e.Name(), ".") {
			ks = append(ks, kept{e.Name(), i.ModTime().UnixNano()})
		}
	}
	if len(ks) <= keep {
		return
	}
	slices.SortFunc(ks, func(a, b kept) int { return cmp.Compare(b.at, a.at) }) // the newest first
	for _, k := range ks[keep:] {
		os.Remove(filepath.Join(d, k.name))
	}
}

// writeCover keeps c at file, whole (a hidden name, then renamed), so a half-made one is never read.
func writeCover(file string, c Cover) error {
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(filepath.Dir(file), "."+filepath.Base(file))
	out := make([]byte, coverHead, coverHead+len(c.RGB))
	binary.LittleEndian.PutUint32(out, uint32(c.W))
	binary.LittleEndian.PutUint32(out[4:], uint32(c.H))
	if err := os.WriteFile(tmp, append(out, c.RGB...), 0o644); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, file)
}

// The sleep screen's cover (2026-12-02, Settings' Sleep screen on Cover; principles.yaml, "The cover sleeps whole"):
// the book's cover picture scaled once to fit the whole screen, kept as DIR/cache/sleep-HASH.rgb (Cover's file), made in
// the background when the book opens, so going to sleep only reads it (scaling a screen's picture at sleep took 2.6 s
// on the Kindle, 2026-11-06). One is kept, the last book opened's: the open book's, and in the library the last read.

// SleepCoverFile is where the sleep screen's cover of the book with hash is kept.
func SleepCoverFile(dir, hash string) string {
	return filepath.Join(dir, "cache", "sleep-"+hash+".rgb")
}

// MakeSleepCover makes the sleep screen's cover of the EPUB file (its hash) for a w by h screen, unless it is kept
// already: its cover picture (as the library finds it: epubMeta) whole, as large as fits; the other books' are removed.
// made is false when it was kept already. An error when the book has no cover picture or it does not load.
func MakeSleepCover(dir, file, hash string, w, h int) (made bool, err error) {
	out := SleepCoverFile(dir, hash)
	if c, err := ReadCover(out); err == nil && (c.W == w || c.H == h) && c.W <= w && c.H <= h {
		return false, nil
	}
	m, _ := epubMeta(file)
	if m.Cover == "" {
		return false, fmt.Errorf("%s: no cover picture", filepath.Base(file))
	}
	pic, err := decodeCover(file, m.Cover)
	if err != nil {
		return false, err
	}
	if err := writeCover(out, fit(pic, w, h)); err != nil {
		return false, err
	}
	old, _ := filepath.Glob(filepath.Join(dir, "cache", "sleep-*.rgb"))
	for _, f := range old {
		if f != out {
			os.Remove(f)
		}
	}
	return true, nil
}

// RGBA is the cover as a picture.
func (c Cover) RGBA() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, c.W, c.H))
	for i, j := 0, 0; i < len(c.RGB); i, j = i+3, j+4 {
		img.Pix[j], img.Pix[j+1], img.Pix[j+2], img.Pix[j+3] = c.RGB[i], c.RGB[i+1], c.RGB[i+2], 255
	}
	return img
}

// fit is pic, its shape kept, as large as fits in w by h: made smaller by shrink's means, or larger by a bilinear scale.
func fit(pic image.Image, w, h int) Cover {
	b := pic.Bounds()
	s := min(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	ow, oh := min(max(int(float64(b.Dx())*s+0.5), 1), w), min(max(int(float64(b.Dy())*s+0.5), 1), h)
	if s <= 1 {
		return resample(pic, ow, oh)
	}
	big := image.NewRGBA(image.Rect(0, 0, ow, oh))
	draw.ApproxBiLinear.Scale(big, big.Rect, pic, b, draw.Src, nil)
	out := Cover{W: ow, H: oh, RGB: make([]byte, ow*oh*3)}
	for i, j := 0, 0; j < len(big.Pix); i, j = i+3, j+4 {
		out.RGB[i], out.RGB[i+1], out.RGB[i+2] = big.Pix[j], big.Pix[j+1], big.Pix[j+2]
	}
	return out
}

// shrink is pic, its shape kept, at the least size filling w by h (never larger than it is), each pixel the mean of
// every other source pixel under it each way (enough for a picture this small, and four times quicker). A JPEG's
// colours are read from its planes straight; other pictures go through their colour model.
func shrink(pic image.Image, w, h int) Cover {
	b := pic.Bounds()
	s := max(float64(w)/float64(b.Dx()), float64(h)/float64(b.Dy()))
	s = min(s, 1)
	return resample(pic, max(int(float64(b.Dx())*s+0.5), 1), max(int(float64(b.Dy())*s+0.5), 1))
}

// resample is pic at ow by oh (no larger than it is), each pixel the mean of every other source pixel under it each way.
func resample(pic image.Image, ow, oh int) Cover {
	b := pic.Bounds()
	rgb := func(x, y int) (uint32, uint32, uint32) {
		r, g, b, _ := pic.At(x, y).RGBA()
		return r >> 8, g >> 8, b >> 8
	}
	switch p := pic.(type) {
	case *image.YCbCr:
		rgb = func(x, y int) (uint32, uint32, uint32) {
			c := p.COffset(x, y)
			r, g, b := color.YCbCrToRGB(p.Y[p.YOffset(x, y)], p.Cb[c], p.Cr[c])
			return uint32(r), uint32(g), uint32(b)
		}
	case *image.Gray:
		rgb = func(x, y int) (uint32, uint32, uint32) {
			g := uint32(p.Pix[p.PixOffset(x, y)])
			return g, g, g
		}
	}
	out := Cover{W: ow, H: oh, RGB: make([]byte, ow*oh*3)}
	for y := range oh {
		y0, y1 := b.Min.Y+y*b.Dy()/oh, b.Min.Y+max((y+1)*b.Dy()/oh, y*b.Dy()/oh+1)
		for x := range ow {
			x0, x1 := b.Min.X+x*b.Dx()/ow, b.Min.X+max((x+1)*b.Dx()/ow, x*b.Dx()/ow+1)
			var sr, sg, sb, n uint32
			for yy := y0; yy < y1; yy += 2 {
				for xx := x0; xx < x1; xx += 2 {
					r, g, b := rgb(xx, yy)
					sr, sg, sb, n = sr+r, sg+g, sb+b, n+1
				}
			}
			i := (y*ow + x) * 3
			out.RGB[i], out.RGB[i+1], out.RGB[i+2] = uint8(sr/n), uint8(sg/n), uint8(sb/n)
		}
	}
	return out
}
