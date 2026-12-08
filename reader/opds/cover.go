package opds

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/readium/go-toolkit/pkg/manifest"
)

// Cover is the address of a book's cover picture as its entry links it, "" when none: its thumbnail first (OPDS 1.2,
// "a reduced-size version"), then its image; a picture's type or none (FarsiEPUB's are PNG, Wikisource's JPEG). A plain
// Atom feed's media:thumbnail (Media RSS: Standard Ebooks' free feed, 350 by 525) is read as a thumbnail, after the
// entry's own links.
func Cover(m *manifest.Manifest) string {
	for _, rel := range []string{RelThumbnail, RelImage} {
		for _, l := range m.Links {
			if slices.Contains(l.Rels, rel) && (l.MediaType == nil || strings.HasPrefix(l.MediaType.String(), "image/")) {
				return l.Href.String()
			}
		}
	}
	return ""
}

// ErrPictureTooLarge is a cover picture over the most GetPicture takes.
var ErrPictureTooLarge = errors.New("the picture is too large")

// GetPicture reads the picture at addr with client, refusing one over max bytes (its length said, or as it comes),
// within 30 s.
func GetPicture(ctx context.Context, client *http.Client, addr string, max int64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", addr, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	req.Header.Set("Accept", "image/*")
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnreachable, err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("%w: %s: %s", ErrUnreachable, addr, res.Status)
	}
	if res.ContentLength > max {
		return nil, fmt.Errorf("%w: %d bytes", ErrPictureTooLarge, res.ContentLength)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, max+1))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrUnreachable, addr, err)
	}
	if int64(len(b)) > max {
		return nil, fmt.Errorf("%w: over %d bytes", ErrPictureTooLarge, max)
	}
	return b, nil
}
