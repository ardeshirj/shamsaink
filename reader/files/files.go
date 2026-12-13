package files

import (
	"io"
	"os"
	"path/filepath"
)

// Write writes data to path whole or not at all: to path+".new", synced, then renamed over path, so a write cut
// off (a sleep, a flat battery) leaves the old file, not a broken one. The folder is made if needed.
func Write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".new"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp, path)
	}
	if err != nil {
		os.Remove(tmp)
	}
	return err
}

// Copy copies body to w (a download into its part file) 64 KB at a time, calling progress (may be nil) with the bytes so
// far after each write, until body ends: the bytes copied, and what stopped it before its end: werr, writing (the
// storage: full, failing), else rerr, reading (the network). The updater's, the dictionaries' and the catalogues'
// downloads, each with its own checks and errors around it (review R19, 2026-12-12).
func Copy(body io.Reader, w io.Writer, progress func(done int64)) (done int64, rerr, werr error) {
	buf := make([]byte, 64<<10)
	for {
		n, err := body.Read(buf)
		if n > 0 {
			if _, werr := w.Write(buf[:n]); werr != nil {
				return done, nil, werr
			}
			done += int64(n)
			if progress != nil {
				progress(done)
			}
		}
		if err == io.EOF {
			return done, nil, nil
		}
		if err != nil {
			return done, err, nil
		}
	}
}
