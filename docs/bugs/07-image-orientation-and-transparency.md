# BUG-07: Uploaded photos can appear sideways or with a black background

**Status:** Open  
**Severity:** Medium  
**Module:** profile  
**Reproduced:** No (found by code review)

## Problem

- Many phone photos are stored sideways with a rotation tag. After upload they appear rotated.
- Transparent PNG and WebP images get a black background.

Posts (feature 05) will reuse this code, so it should be fixed before then.

## Cause

`transcodeImage` in [`profile/image.go`](../../backend/internal/profile/image.go) decodes and re-encodes to JPEG. Re-encoding removes EXIF data, which is intended (F-03-12), but the rotation is never applied first. JPEG has no transparency, and the image is not placed on a background colour before encoding.

## How to reproduce

Not confirmed yet. Upload a JPEG with EXIF orientation 6, and a PNG with a transparent background.

## Proposed fix

- Read the EXIF orientation from JPEG input and apply all 8 values. Orientations 5–8 swap width and height, and the stored dimensions must match.
- Resize before rotating, to use less memory.
- Draw the image onto a solid background before encoding.
- Treat missing or malformed EXIF as "no rotation".

## Decision

**Status:** Decided  
**Chosen:** our own small EXIF orientation parser, and a white background.

Two small choices:

| Question | Chosen | Alternative |
| --- | --- | --- |
| How to read the orientation tag | A small parser of our own. The profiles plan allows only the standard library and `golang.org/x/image`. | Add an EXIF library: less code to own, but a new dependency that handles untrusted files. |
| Background for transparent images | White, which suits most logos and works on any page colour. | The dark theme surface colour: blends in today, but is fixed into the file if the theme changes. |

## Acceptance criteria

- [ ] All 8 orientations come out upright, with correct stored width and height.
- [ ] Transparent images get the chosen background, whether or not they are resized.
- [ ] Malformed EXIF does not fail the upload or crash the API.
- [ ] The output still contains no EXIF or GPS data.
