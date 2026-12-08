package dict

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"shamsainkreader/update"
)

// Getting SoheilDict's dictionaries (2026-12-07; the Dictionaries screen, from Settings): its latest release's
// dictionaries.json read, a dictionary's zip downloaded, checked against the sha256 dictionaries.json gives, and unpacked
// into its own folder in dictionaries/ (where Load finds it), as an update is downloaded and checked (reader/update,
// whose HTTP client this uses). Nothing here turns Wi-Fi on: the caller asks first.

// ReleaseBase is where SoheilDict's latest release's files are: dictionaries.json and the zips it names. In dev mode,
// dev/dictionaries-url beside the reader can point elsewhere (a folder served from the Mac).
const ReleaseBase = "https://github.com/ardeshirj/soheildict/releases/latest/download/"

// Base is ReleaseBase, or in dev mode dev/dictionaries-url's first line when there is one.
func Base(dir string, devMode bool) string {
	if devMode {
		if b, err := os.ReadFile(filepath.Join(dir, "dev", "dictionaries-url")); err == nil {
			if u, _, _ := strings.Cut(strings.TrimSpace(string(b)), "\n"); strings.TrimSpace(u) != "" {
				return strings.TrimSuffix(strings.TrimSpace(u), "/") + "/"
			}
		}
	}
	return ReleaseBase
}

// Release is dictionaries.json: the release's version and its dictionaries.
type Release struct {
	Version      string  `json:"version"`
	Dictionaries []Offer `json:"dictionaries"`
}

// Offer is one dictionary of a release, as dictionaries.json gives it.
type Offer struct {
	Name    string `json:"name"`    // its folder and files: soheildict-en-en
	Title   string `json:"title"`   // SoheilDict English (Open English WordNet, Wikidata)
	Lang    string `json:"lang"`    // the words' language and the articles': en-en
	License string `json:"license"` // CC BY 4.0, and ...
	Credit  string `json:"credit"`
	Version string `json:"version"`
	File    string `json:"file"` // the zip, beside dictionaries.json
	Size    int64  `json:"size"`
	SHA256  string `json:"sha256"`
}

// Same says whether the dictionary explains words in their own language (en-en), the only ones looked up for now.
func (o Offer) Same() bool {
	from, to, _ := strings.Cut(o.Lang, "-")
	return from != "" && code(from) == code(to)
}

// Code is the language of the words it explains: the books it serves (en, fa).
func (o Offer) Code() string {
	from, _, _ := strings.Cut(o.Lang, "-")
	return code(from)
}

// Source is where its meanings come from: its title's part in brackets ("Open English WordNet, Wikidata").
func (o Offer) Source() string {
	if i, j := strings.Index(o.Title, "("), strings.LastIndex(o.Title, ")"); i >= 0 && j > i {
		return o.Title[i+1 : j]
	}
	return o.Title
}

// ShortLicense is its licence's name, without what is added after it ("CC BY 4.0").
func (o Offer) ShortLicense() string {
	l, _, _ := strings.Cut(o.License, ",")
	return strings.TrimSpace(l)
}

// What went wrong.
var (
	ErrUnreachable = errors.New("SoheilDict was not reached")
	ErrCut         = errors.New("the download stopped before its end")
	ErrUnverified  = errors.New("the download could not be verified")
	ErrCancelled   = errors.New("the download was cancelled")
)

// cacheName is the release's dictionaries.json as last read, kept in dictionaries/: the screen shown at once.
const cacheName = ".soheildict.json"

// Cached is the release last read into dir (dictionaries/), if any.
func Cached(dir string) (Release, bool) {
	var r Release
	b, err := os.ReadFile(filepath.Join(dir, cacheName))
	if err != nil || json.Unmarshal(b, &r) != nil || r.Version == "" {
		return r, false
	}
	return r, true
}

// Fetch reads dictionaries.json at base and keeps it in dir (dictionaries/) for Cached.
func Fetch(ctx context.Context, base, dir string) (Release, error) {
	var r Release
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	res, err := open(ctx, base+"dictionaries.json")
	if err != nil {
		return r, err
	}
	defer res.Body.Close()
	b, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return r, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Version == "" {
		return r, fmt.Errorf("%w: dictionaries.json: %v", ErrUnreachable, err)
	}
	if os.MkdirAll(dir, 0o755) == nil {
		os.WriteFile(filepath.Join(dir, cacheName), b, 0o644)
	}
	return r, nil
}

// open GETs url: its response, or ErrUnreachable.
func open(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	res, err := update.Client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ErrCancelled
		}
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, fmt.Errorf("%w: %s: %s", ErrUnreachable, url, res.Status)
	}
	return res, nil
}

// Here says whether o is in dir (dictionaries/): its folder with its .ifo.
func Here(dir string, o Offer) bool {
	_, err := os.Stat(filepath.Join(dir, o.Name, o.Name+".ifo"))
	return err == nil
}

// Remove deletes o's folder from dir (dictionaries/).
func Remove(dir string, o Offer) error {
	if o.Name == "" || strings.ContainsAny(o.Name, `/\`) || strings.HasPrefix(o.Name, ".") {
		return fmt.Errorf("dictionary %q: not a folder's name", o.Name)
	}
	return os.RemoveAll(filepath.Join(dir, o.Name))
}

// Get downloads o's zip from base into dir (dictionaries/), checks its size and sha256 against dictionaries.json's,
// and unpacks it into its folder there, in place of the one there was. progress (may be nil) is called as it comes,
// with the bytes so far and the whole. On any failure nothing in dir has changed.
func Get(ctx context.Context, base, dir string, o Offer, progress func(done, total int64)) error {
	if o.Name == "" || o.File == "" || o.Size <= 0 || len(o.SHA256) != 64 || strings.ContainsAny(o.Name+o.File, `/\`) {
		return fmt.Errorf("%w: dictionaries.json gives no file, size or sha256 for %q", ErrUnverified, o.Name)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	res, err := open(ctx, base+o.File)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	zipPath := filepath.Join(dir, "."+o.Name+".zip.part")
	f, err := os.Create(zipPath)
	if err != nil {
		return err
	}
	defer os.Remove(zipPath)
	defer f.Close()
	h := sha256.New()
	w := io.MultiWriter(f, h)
	var done int64
	buf := make([]byte, 64<<10)
	body := io.LimitReader(res.Body, o.Size+1) // one byte more than announced is enough to refuse it
	for {
		n, rerr := body.Read(buf)
		if n > 0 {
			if _, err := w.Write(buf[:n]); err != nil {
				return err // the storage full: not the network's
			}
			done += int64(n)
			if progress != nil {
				progress(min(done, o.Size), o.Size)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			if ctx.Err() != nil {
				return ErrCancelled
			}
			return fmt.Errorf("%w: %v after %d of %d bytes", ErrCut, rerr, done, o.Size)
		}
	}
	switch {
	case done < o.Size:
		return fmt.Errorf("%w: %d of %d bytes", ErrCut, done, o.Size)
	case done > o.Size:
		return fmt.Errorf("%w: larger than the %d bytes announced", ErrUnverified, o.Size)
	case !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), o.SHA256):
		return fmt.Errorf("%w: its sha256 is not dictionaries.json's", ErrUnverified)
	}
	if err := f.Close(); err != nil {
		return err
	}
	return unpack(zipPath, dir, o.Name)
}

// unpack puts the zip's folder name/ into dir: unzipped beside it first, then moved in place of the one there was.
// Only files under name/ are taken, none outside it.
func unpack(zipPath, dir, name string) error {
	z, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnverified, err)
	}
	defer z.Close()
	tmp := filepath.Join(dir, "."+name+".part")
	os.RemoveAll(tmp)
	defer os.RemoveAll(tmp)
	got := false
	for _, zf := range z.File {
		rel, ok := strings.CutPrefix(zf.Name, name+"/")
		if !ok || rel == "" || zf.FileInfo().IsDir() {
			continue
		}
		if rel != filepath.Base(rel) || strings.HasPrefix(rel, ".") { // its files only, no folders, nothing hidden
			continue
		}
		if err := extract(zf, filepath.Join(tmp, rel)); err != nil {
			return err
		}
		got = got || rel == name+".ifo"
	}
	if !got {
		return fmt.Errorf("%w: no %s.ifo in the zip", ErrUnverified, name)
	}
	final := filepath.Join(dir, name)
	old := filepath.Join(dir, "."+name+".old")
	os.RemoveAll(old)
	if _, err := os.Stat(final); err == nil {
		if err := os.Rename(final, old); err != nil {
			return err
		}
	}
	if err := os.Rename(tmp, final); err != nil {
		os.Rename(old, final)
		return err
	}
	os.RemoveAll(old)
	return nil
}

// extract writes one file of the zip to path.
func extract(zf *zip.File, path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	r, err := zf.Open()
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnverified, err)
	}
	defer r.Close()
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if _, err := io.Copy(f, r); err != nil {
		f.Close()
		return fmt.Errorf("%w: %v", ErrUnverified, err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Langs are the languages a word can be looked up in now: of the dictionaries here explaining words in their own
// language (forLang's), each once, in file order (Settings' row).
func (s *Shelf) Langs() []string {
	var out []string
	for _, e := range s.dicts {
		if e.from == e.to && !slices.Contains(out, e.from) {
			out = append(out, e.from)
		}
	}
	return out
}
