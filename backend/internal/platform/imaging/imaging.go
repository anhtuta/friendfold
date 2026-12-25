// Package imaging checks uploaded images and re-encodes them as JPEG: the
// one place that decodes untrusted image bytes. Re-encoding drops EXIF
// (including GPS), applies the EXIF orientation, and flattens transparency
// onto white.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register the PNG decoder
	"net/http"

	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register the WebP decoder
)

const (
	// MaxEdge and MaxPixels bound what is decoded at all. A 40-megapixel,
	// 16-bit image needs about 320 MB once decoded.
	MaxEdge   = 8192
	MaxPixels = 40_000_000
	quality   = 85
)

// ErrInvalidImage means the bytes are not an allowed, decodable image within
// the size limits. The message is safe to show.
var ErrInvalidImage = errors.New("imaging: invalid image")

// Output is one encoded JPEG.
type Output struct {
	JPEG   []byte
	Width  int
	Height int
}

// Transcode decodes raw once (JPEG, PNG, or WebP only) and returns one JPEG
// per maxLong, in the same order, each no longer than maxLong on its long
// edge. Images are never enlarged. Width and height are those of the upright
// image.
func Transcode(raw []byte, maxLongs ...int) ([]Output, error) {
	if len(maxLongs) == 0 {
		return nil, errors.New("imaging: no output size")
	}
	if len(raw) < 12 {
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}
	sniff := raw
	if len(sniff) > 512 {
		sniff = sniff[:512]
	}
	switch http.DetectContentType(sniff) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}

	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}
	if cfg.Width > MaxEdge || cfg.Height > MaxEdge {
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxPixels {
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}

	src, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("%w", ErrInvalidImage)
	}
	orientation := exifOrientation(raw)
	opaque := isOpaque(src)
	outs := make([]Output, 0, len(maxLongs))
	for _, maxLong := range maxLongs {
		nw, nh := fitLongEdge(cfg.Width, cfg.Height, maxLong)
		out := image.Image(src)
		if nw != cfg.Width || nh != cfg.Height || orientation != orientationNormal || !opaque {
			// JPEG has no transparency, so draw onto white. Turn the image only
			// once it is small, to keep memory down.
			dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
			draw.Draw(dst, dst.Bounds(), image.White, image.Point{}, draw.Src)
			draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
			upright := orient(dst, orientation)
			nw, nh = upright.Bounds().Dx(), upright.Bounds().Dy()
			out = upright
		}
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: quality}); err != nil {
			return nil, fmt.Errorf("imaging jpeg encode: %w", err)
		}
		outs = append(outs, Output{JPEG: buf.Bytes(), Width: nw, Height: nh})
	}
	return outs, nil
}

func isOpaque(img image.Image) bool {
	o, ok := img.(interface{ Opaque() bool })
	return ok && o.Opaque()
}

func fitLongEdge(w, h, maxLong int) (int, int) {
	if w <= 0 || h <= 0 || maxLong <= 0 {
		return w, h
	}
	long := w
	if h > long {
		long = h
	}
	if long <= maxLong {
		return w, h
	}
	nw := w * maxLong / long
	nh := h * maxLong / long
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	return nw, nh
}
