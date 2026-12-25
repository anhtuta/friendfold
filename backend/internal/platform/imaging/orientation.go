package imaging

import (
	"bytes"
	"encoding/binary"
	"image"
)

const (
	orientationNormal = 1
	orientationTag    = 0x0112
	tiffShort         = 3
	tiffEntryLen      = 12
)

// exifOrientation returns the EXIF orientation (1-8) of a JPEG. The bytes are
// untrusted: anything missing, malformed or not a JPEG is orientationNormal.
func exifOrientation(raw []byte) int {
	if len(raw) < 2 || raw[0] != 0xff || raw[1] != 0xd8 {
		return orientationNormal
	}
	for rest := raw[2:]; len(rest) >= 4 && rest[0] == 0xff; {
		marker := rest[1]
		if marker == 0xff { // fill byte before a marker
			rest = rest[1:]
			continue
		}
		if marker == 0xda || marker == 0xd9 { // start of scan, end of image
			break
		}
		size := int(binary.BigEndian.Uint16(rest[2:])) // includes its own 2 bytes
		if size < 2 || 2+size > len(rest) {
			break
		}
		if tiff, ok := bytes.CutPrefix(rest[4:2+size], []byte("Exif\x00\x00")); ok && marker == 0xe1 {
			return tiffOrientation(tiff)
		}
		rest = rest[2+size:]
	}
	return orientationNormal
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return orientationNormal
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return orientationNormal
	}
	if order.Uint16(tiff[2:]) != 42 {
		return orientationNormal
	}
	offset := int64(order.Uint32(tiff[4:]))
	if offset+2 > int64(len(tiff)) {
		return orientationNormal
	}
	ifd := tiff[offset:]
	count := int(order.Uint16(ifd))
	for entry := ifd[2:]; count > 0 && len(entry) >= tiffEntryLen; count-- {
		if order.Uint16(entry) == orientationTag {
			value := int(order.Uint16(entry[8:]))
			if order.Uint16(entry[2:]) != tiffShort || value < 1 || value > 8 {
				return orientationNormal
			}
			return value
		}
		entry = entry[tiffEntryLen:]
	}
	return orientationNormal
}

// orient returns src turned upright. Orientations 5-8 swap width and height.
func orient(src *image.RGBA, orientation int) *image.RGBA {
	if orientation <= orientationNormal || orientation > 8 {
		return src
	}
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := w, h
	if orientation >= 5 {
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		for x := 0; x < dw; x++ {
			var sx, sy int
			switch orientation {
			case 2: // mirrored
				sx, sy = w-1-x, y
			case 3: // upside down
				sx, sy = w-1-x, h-1-y
			case 4: // upside down, mirrored
				sx, sy = x, h-1-y
			case 5: // on its side, mirrored
				sx, sy = y, x
			case 6: // needs a clockwise quarter turn
				sx, sy = y, h-1-x
			case 7: // on its other side, mirrored
				sx, sy = w-1-y, h-1-x
			case 8: // needs an anticlockwise quarter turn
				sx, sy = w-1-y, x
			}
			dst.SetRGBA(x, y, src.RGBAAt(sx, sy))
		}
	}
	return dst
}
