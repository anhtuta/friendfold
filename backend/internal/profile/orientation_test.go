package profile

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strconv"
	"testing"
)

var corners = map[string]color.RGBA{
	"TL": {R: 220, A: 255},
	"TR": {G: 220, A: 255},
	"BL": {B: 220, A: 255},
	"BR": {R: 220, G: 220, A: 255},
}

// storedCorners lists, per EXIF orientation, which corner of the upright picture
// sits in the stored top-left, top-right, bottom-left and bottom-right. It is
// written from the EXIF definition ("row 0 is the visual right side", ...), not
// from the code under test.
var storedCorners = map[int][4]string{
	1: {"TL", "TR", "BL", "BR"},
	2: {"TR", "TL", "BR", "BL"},
	3: {"BR", "BL", "TR", "TL"},
	4: {"BL", "BR", "TL", "TR"},
	5: {"TL", "BL", "TR", "BR"},
	6: {"TR", "BR", "TL", "BL"},
	7: {"BR", "TR", "BL", "TL"},
	8: {"BL", "TL", "BR", "TR"},
}

func TestTranscodeAppliesOrientation(t *testing.T) {
	t.Parallel()
	for o, stored := range storedCorners {
		for _, maxLong := range []int{1024, 64} { // without and with resizing
			t.Run(strconv.Itoa(o)+"/max"+strconv.Itoa(maxLong), func(t *testing.T) {
				t.Parallel()
				w, h := 128, 64 // upright size; 5-8 are stored on their side
				if o >= 5 {
					w, h = h, w
				}
				var order binary.AppendByteOrder = binary.BigEndian
				if o%2 == 0 {
					order = binary.LittleEndian
				}
				raw := withAPP1(cornersJPEG(t, w, h, stored), exifPayload(order, uint16(o)))
				got, err := transcodeImage(raw, maxLong)
				if err != nil {
					t.Fatal(err)
				}
				wantW, wantH := 128, 64
				if maxLong == 64 {
					wantW, wantH = 64, 32
				}
				img := decodeJPEG(t, got.JPEG)
				if got.Width != wantW || got.Height != wantH || img.Bounds().Dx() != wantW || img.Bounds().Dy() != wantH {
					t.Fatalf("reported %dx%d, encoded %v, want %dx%d", got.Width, got.Height, img.Bounds(), wantW, wantH)
				}
				for name, p := range map[string]image.Point{
					"TL": {X: wantW / 4, Y: wantH / 4}, "TR": {X: wantW * 3 / 4, Y: wantH / 4},
					"BL": {X: wantW / 4, Y: wantH * 3 / 4}, "BR": {X: wantW * 3 / 4, Y: wantH * 3 / 4},
				} {
					assertColor(t, name, img.At(p.X, p.Y), corners[name])
				}
				if bytes.Contains(got.JPEG, []byte("Exif")) {
					t.Fatal("output still has EXIF")
				}
			})
		}
	}
}

func TestTranscodeFlattensTransparencyOntoWhite(t *testing.T) {
	t.Parallel()
	src := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 32; x++ { // the right half stays transparent
			src.Set(x, y, corners["TL"])
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	for _, maxLong := range []int{1024, 32} {
		got, err := transcodeImage(buf.Bytes(), maxLong)
		if err != nil {
			t.Fatal(err)
		}
		img := decodeJPEG(t, got.JPEG)
		assertColor(t, "opaque half", img.At(got.Width/4, got.Height/2), corners["TL"])
		assertColor(t, "transparent half", img.At(got.Width*3/4, got.Height/2), color.RGBA{R: 255, G: 255, B: 255, A: 255})
	}
}

func TestExifOrientationMalformed(t *testing.T) {
	t.Parallel()
	valid := exifPayload(binary.BigEndian, 6)
	patch := func(at int, b ...byte) []byte {
		out := append([]byte(nil), valid...)
		copy(out[at:], b)
		return out
	}
	tests := map[string][]byte{
		"not exif":              []byte("http://ns.adobe.com/xap/1.0/\x00<xmp/>"),
		"empty":                 {},
		"bad byte order":        patch(6, 'X', 'X'),
		"bad magic":             patch(8, 0, 0),
		"ifd offset past end":   patch(10, 0xff, 0xff, 0xff, 0xff),
		"entry count too large": patch(14, 0xff, 0xff),
		"wrong type":            patch(18, 0, 4),
		"value zero":            patch(24, 0, 0),
		"value nine":            patch(24, 0, 9),
	}
	for i := 0; i < len(valid)-6; i++ {
		tests["cut to "+strconv.Itoa(i)] = valid[:i]
	}
	plain := encodeJPEG(t, 16, 8)
	for name, payload := range tests {
		raw := withAPP1(plain, payload)
		if name == "entry count too large" {
			// The real entry is still readable, so it may be honoured; it must not panic.
			_ = exifOrientation(raw)
			continue
		}
		if got := exifOrientation(raw); got != 1 {
			t.Errorf("%s: orientation = %d, want 1", name, got)
		}
		if got, err := transcodeImage(raw, 1024); err != nil || got.Width != 16 || got.Height != 8 {
			t.Errorf("%s: %dx%d, err = %v", name, got.Width, got.Height, err)
		}
	}
}

func TestExifOrientationSkipsOtherSegments(t *testing.T) {
	t.Parallel()
	raw := withAPP1(encodeJPEG(t, 8, 8), exifPayload(binary.BigEndian, 6))
	raw = withAPP1(raw, []byte("http://ns.adobe.com/xap/1.0/\x00<xmp/>"))
	if got := exifOrientation(raw); got != 6 {
		t.Fatalf("orientation = %d, want 6", got)
	}
}

func FuzzExifOrientation(f *testing.F) {
	f.Add([]byte{0xff, 0xd8, 0xff, 0xe1, 0x00, 0x02})
	f.Add(withAPP1([]byte{0xff, 0xd8, 0xff, 0xd9}, exifPayload(binary.LittleEndian, 8)))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if o := exifOrientation(raw); o < 1 || o > 8 {
			t.Fatalf("orientation = %d", o)
		}
	})
}

// exifPayload is an APP1 body with one IFD0 entry: the orientation tag.
func exifPayload(order binary.AppendByteOrder, orientation uint16) []byte {
	out := []byte("Exif\x00\x00MM")
	if order.String() == binary.LittleEndian.String() {
		out = []byte("Exif\x00\x00II")
	}
	out = order.AppendUint16(out, 42)
	out = order.AppendUint32(out, 8) // IFD0 offset
	out = order.AppendUint16(out, 1) // entries
	out = order.AppendUint16(out, 0x0112)
	out = order.AppendUint16(out, 3) // SHORT
	out = order.AppendUint32(out, 1)
	out = order.AppendUint16(out, orientation)
	out = append(out, 0, 0)        // value padding
	return append(out, 0, 0, 0, 0) // no next IFD
}

func withAPP1(jpegRaw, payload []byte) []byte {
	out := []byte{0xff, 0xd8, 0xff, 0xe1}
	out = binary.BigEndian.AppendUint16(out, uint16(len(payload)+2))
	out = append(out, payload...)
	return append(out, jpegRaw[2:]...)
}

func cornersJPEG(t *testing.T, w, h int, stored [4]string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := 0
			if x >= w/2 {
				i++
			}
			if y >= h/2 {
				i += 2
			}
			img.SetRGBA(x, y, corners[stored[i]])
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func decodeJPEG(t *testing.T, raw []byte) image.Image {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func assertColor(t *testing.T, name string, got color.Color, want color.RGBA) {
	t.Helper()
	c := color.RGBAModel.Convert(got).(color.RGBA)
	diff := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	if diff(c.R, want.R) > 20 || diff(c.G, want.G) > 20 || diff(c.B, want.B) > 20 {
		t.Errorf("%s = %v, want about %v", name, c, want)
	}
}
