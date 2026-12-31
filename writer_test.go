package nativewebp

import (
    //------------------------------
    //general
    //------------------------------
    "encoding/binary"
    "bytes"
    "reflect"
    //------------------------------
    //imaging
    //------------------------------
    "image"
    "image/color"
    //------------------------------
    //testing
    //------------------------------
    "testing"
)

func generateTestImageNRGBA(width int, height int, brightness float64, hasAlpha bool) image.Image {
    dest := image.NewNRGBA(image.Rect(0, 0, width, height))
    for y := 0; y < height; y++ {
        for x := 0; x < width; x++ {
            n := uint8(float64(x ^ y) * brightness)
            var c color.Color

            a := uint8(255)
            if hasAlpha {
                a = n
            }
            if y < height / 2 {
                if x < width / 2 {
                    c = color.RGBA{n, 0, 0, a}
                } else {
                    c = color.RGBA{0, n, 0, a}
                }
            } else {
                if x < width / 2 {
                    c = color.RGBA{0, 0, n, a}
                } else {
                    c = color.RGBA{n, n, 0, a}
                }
            }
            dest.Set(x, y, c)
        }
    }
    return dest
}

func TestEncodeErrors(t *testing.T) {
    for id, tt := range []struct {
        img         image.Image
        expectedMsg string
    }{
        {
            nil,
            "image is nil",
        },
        {
            image.NewNRGBA(image.Rectangle{}),
            "invalid image size",
        },
        {
            image.NewNRGBA(image.Rect(0, 0, 1 << 14 + 1, 1 << 14 + 1)),
            "invalid image size",
        },
    }{
        b := &bytes.Buffer{}

        err := Encode(b, tt.img, nil)
        if err == nil {
            t.Errorf("test %v: expected error %v got nil", id, tt.expectedMsg)
            continue
        }

        if err != nil && err.Error() != tt.expectedMsg {
            t.Errorf("test %v: expected error %v got %v", id, tt.expectedMsg, err)
            continue
        }
    }
}

func TestEncode(t *testing.T) {
    for id, tt := range []struct {
        img                 image.Image
        UseExtendedFormat   bool
        level               CompressionLevel
        expectedBytes       []byte
    }{
        {
            generateTestImageNRGBA(8, 8, 64, true),
            false,
            BestSpeed,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x6c, 0x00, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x4c,
                0x60, 0x00, 0x00, 0x00, 0x2f, 0x07, 0xc0, 0x01,
                0x10, 0x4d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x62,
                0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97, 0xce, 0xab,
                0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9, 0xfe, 0xe2,
                0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8, 0xa3, 0xcc,
                0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe, 0x5a, 0x04,
                0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11, 0x04, 0x9b,
                0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c, 0x52, 0x66,
                0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0, 0x5c, 0x50,
                0x49, 0xa9, 0xda, 0x57, 0x60, 0x16, 0x67, 0xe7,
                0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e, 0xbe, 0x2b,
                0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39, 0x3a, 0xb6,
                0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {   // DefaultCompression (produces identical bytes to BestSpeed for this image)
            generateTestImageNRGBA(8, 8, 64, true),
            false,
            DefaultCompression,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x6c, 0x00, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x4c,
                0x60, 0x00, 0x00, 0x00, 0x2f, 0x07, 0xc0, 0x01,
                0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x62,
                0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97, 0xce, 0xab,
                0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9, 0xfe, 0xe2,
                0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8, 0xa3, 0xcc,
                0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe, 0x5a, 0x04,
                0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11, 0x04, 0x9b,
                0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c, 0x52, 0x66,
                0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0, 0x5c, 0x50,
                0x49, 0xa9, 0xda, 0x57, 0x60, 0x16, 0x67, 0xe7,
                0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e, 0xbe, 0x2b,
                0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39, 0x3a, 0xb6,
                0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {
            generateTestImageNRGBA(8, 8, 64, true),
            true,
            BestSpeed,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x7e, 0x00, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x58,
                0x0a, 0x00, 0x00, 0x00, 0x10, 0x00, 0x00, 0x00,
                0x07, 0x00, 0x00, 0x07, 0x00, 0x00, 0x56, 0x50,
                0x38, 0x4c, 0x60, 0x00, 0x00, 0x00, 0x2f, 0x07,
                0xc0, 0x01, 0x10, 0x4d, 0x94, 0x20, 0xa2, 0xff,
                0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97,
                0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9,
                0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8,
                0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe,
                0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11,
                0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c,
                0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0,
                0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57, 0x60, 0x16,
                0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e,
                0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39,
                0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {   // BestCompression
            generateTestImageNRGBA(8, 8, 64, true),
            false,
            BestCompression,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x6c, 0x00, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x4c,
                0x60, 0x00, 0x00, 0x00, 0x2f, 0x07, 0xc0, 0x01,
                0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x62,
                0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97, 0xce, 0xab,
                0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9, 0xfe, 0xe2,
                0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8, 0xa3, 0xcc,
                0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe, 0x5a, 0x04,
                0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11, 0x04, 0x9b,
                0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c, 0x52, 0x66,
                0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0, 0x5c, 0x50,
                0x49, 0xa9, 0xda, 0x57, 0x60, 0x16, 0x67, 0xe7,
                0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e, 0xbe, 0x2b,
                0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39, 0x3a, 0xb6,
                0xa3, 0x1f, 0x27, 0x00,
            },
        },
    }{
        b := &bytes.Buffer{}
        Encode(b, tt.img, &Options{UseExtendedFormat: tt.UseExtendedFormat, CompressionLevel: tt.level})

        result := b.Bytes()

        if !bytes.Equal(result, tt.expectedBytes) {
            t.Errorf("test %v: BitStream mismatch. Got %s, expected %s", id, result, tt.expectedBytes)
        }
    }
}

func TestEncodeLargePlainArea(t *testing.T) {
    // noise at the top and a plain white area below, so the white area gets a group with a single symbol.
    img := image.NewNRGBA(image.Rect(0, 0, 512, 512))
    rnd := uint32(1)
    for i := range img.Pix {
        rnd = rnd * 1664525 + 1013904223
        img.Pix[i] = uint8(rnd >> 24)
        if i >= len(img.Pix) / 4 {
            img.Pix[i] = 255
        }
    }

    for _, level := range []CompressionLevel{BestSpeed, DefaultCompression, BestCompression} {
        buf := &bytes.Buffer{}
        err := Encode(buf, img, &Options{CompressionLevel: level})
        if err != nil {
            t.Fatalf("level %v: unexpected error %v", level, err)
        }

        decoded, err := Decode(buf)
        if err != nil {
            t.Fatalf("level %v: unexpected decode error %v", level, err)
        }

        for i := 0; i < 512 * 512; i++ {
            got := color.NRGBAModel.Convert(decoded.At(i % 512, i / 512))
            expected := img.NRGBAAt(i % 512, i / 512)
            if got != expected {
                t.Fatalf("level %v: pixel %v expected %v got %v", level, i, expected, got)
            }
        }
    }
}

func TestEncodeAllErrors(t *testing.T) {
    frame := generateTestImageNRGBA(0, 0, 64, true)

    for id, tt := range []struct {
        ani             *Animation
        expectedMsg     string
    }{
        {
            &Animation {
                Images: []image.Image{},
            },
            "must provide at least one image",
        },
        {
            &Animation {
                Images: []image.Image{
                    frame,
                },
            },
            "mismatched image and durations lengths",
        },
        {
            &Animation {
                Images: []image.Image{
                    frame,
                },
                Durations: []uint {
                    100,
                },
            },
            "mismatched image and disposals lengths",
        },
    }{
        b := &bytes.Buffer{}

        err := EncodeAll(b, tt.ani, nil)
        if err == nil {
            t.Errorf("test %v: expected error %v got nil", id, tt.expectedMsg)
            continue
        }

        if err != nil && err.Error() != tt.expectedMsg {
            t.Errorf("test %v: expected error %v got %v", id, tt.expectedMsg, err)
            continue
        }
    }
}

func TestEncodeAll(t *testing.T) {
    frame1 := generateTestImageNRGBA(4, 4, 64, true)
    frame2 := generateTestImageNRGBA(8, 8, 64, true)

    for id, tt := range []struct {
        ani                 *Animation
        level               CompressionLevel
        expectedBytes       []byte
    }{
        {
            &Animation {
                Images: []image.Image{
                    frame1,
                },
                Durations: []uint {
                    100,
                },
                Disposals: []uint {
                    1,
                },
            },
            BestSpeed,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x86, 0x00, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x58,
                0x0a, 0x00, 0x00, 0x00, 0x12, 0x00, 0x00, 0x00,
                0x03, 0x00, 0x00, 0x03, 0x00, 0x00, 0x41, 0x4e,
                0x49, 0x4d, 0x06, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x41, 0x4e, 0x4d, 0x46,
                0x5a, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x03, 0x00, 0x00, 0x03, 0x00, 0x00,
                0x64, 0x00, 0x00, 0x01, 0x56, 0x50, 0x38, 0x4c,
                0x42, 0x00, 0x00, 0x00, 0x2f, 0x03, 0xc0, 0x00,
                0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x32,
                0x08, 0xc8, 0xc9, 0xf9, 0x4b, 0x4f, 0xe3, 0xfd,
                0xfd, 0xfd, 0x59, 0xf3, 0x47, 0xc9, 0xdf, 0xdf,
                0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0x1f, 0x5c,
                0x20, 0x40, 0xe0, 0xff, 0x19, 0x41, 0xb0, 0xc9,
                0x9e, 0xbf, 0x73, 0x02, 0xd9, 0x64, 0x99, 0x1d,
                0x2d, 0xf4, 0x80, 0xcc, 0x0a, 0xf8, 0x56, 0xc7,
                0xe3, 0xcf, 0xbe, 0xc6, 0x0e, 0x00,
            },
        },
        {
            &Animation {
                Images: []image.Image{
                    frame1,
                    frame2,
                },
                Durations: []uint {
                    200,
                    100,
                },
                Disposals: []uint {
                    0,
                    1,
                },
            },
            BestSpeed,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x06, 0x01, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x58,
                0x0a, 0x00, 0x00, 0x00, 0x12, 0x00, 0x00, 0x00,
                0x07, 0x00, 0x00, 0x07, 0x00, 0x00, 0x41, 0x4e,
                0x49, 0x4d, 0x06, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x41, 0x4e, 0x4d, 0x46,
                0x5a, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x03, 0x00, 0x00, 0x03, 0x00, 0x00,
                0xc8, 0x00, 0x00, 0x00, 0x56, 0x50, 0x38, 0x4c,
                0x42, 0x00, 0x00, 0x00, 0x2f, 0x03, 0xc0, 0x00,
                0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x32,
                0x08, 0xc8, 0xc9, 0xf9, 0x4b, 0x4f, 0xe3, 0xfd,
                0xfd, 0xfd, 0x59, 0xf3, 0x47, 0xc9, 0xdf, 0xdf,
                0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0x1f, 0x5c,
                0x20, 0x40, 0xe0, 0xff, 0x19, 0x41, 0xb0, 0xc9,
                0x9e, 0xbf, 0x73, 0x02, 0xd9, 0x64, 0x99, 0x1d,
                0x2d, 0xf4, 0x80, 0xcc, 0x0a, 0xf8, 0x56, 0xc7,
                0xe3, 0xcf, 0xbe, 0xc6, 0x0e, 0x00, 0x41, 0x4e,
                0x4d, 0x46, 0x78, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x07, 0x00, 0x00, 0x07,
                0x00, 0x00, 0x64, 0x00, 0x00, 0x01, 0x56, 0x50,
                0x38, 0x4c, 0x60, 0x00, 0x00, 0x00, 0x2f, 0x07,
                0xc0, 0x01, 0x10, 0x4d, 0x94, 0x20, 0xa2, 0xff,
                0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97,
                0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9,
                0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8,
                0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe,
                0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11,
                0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c,
                0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0,
                0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57, 0x60, 0x16,
                0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e,
                0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39,
                0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {   // DefaultCompression with two frames (produces identical bytes to BestSpeed for these images)
            &Animation {
                Images: []image.Image{
                    frame1,
                    frame2,
                },
                Durations: []uint {
                    200,
                    100,
                },
                Disposals: []uint {
                    0,
                    1,
                },
            },
            DefaultCompression,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x06, 0x01, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x58,
                0x0a, 0x00, 0x00, 0x00, 0x12, 0x00, 0x00, 0x00,
                0x07, 0x00, 0x00, 0x07, 0x00, 0x00, 0x41, 0x4e,
                0x49, 0x4d, 0x06, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x41, 0x4e, 0x4d, 0x46,
                0x5a, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x03, 0x00, 0x00, 0x03, 0x00, 0x00,
                0xc8, 0x00, 0x00, 0x00, 0x56, 0x50, 0x38, 0x4c,
                0x42, 0x00, 0x00, 0x00, 0x2f, 0x03, 0xc0, 0x00,
                0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x32,
                0x08, 0xc8, 0xc9, 0xf9, 0x4b, 0x4f, 0xe3, 0xfd,
                0xfd, 0xfd, 0x59, 0xf3, 0x47, 0xc9, 0xdf, 0xdf,
                0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0x1f, 0x5c,
                0x20, 0x40, 0xe0, 0xff, 0x19, 0x41, 0xb0, 0xc9,
                0x9e, 0xbf, 0x73, 0x02, 0xd9, 0x64, 0x99, 0x1d,
                0x2d, 0xf4, 0x80, 0xcc, 0x0a, 0xf8, 0x56, 0xc7,
                0xe3, 0xcf, 0xbe, 0xc6, 0x0e, 0x00, 0x41, 0x4e,
                0x4d, 0x46, 0x78, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x07, 0x00, 0x00, 0x07,
                0x00, 0x00, 0x64, 0x00, 0x00, 0x01, 0x56, 0x50,
                0x38, 0x4c, 0x60, 0x00, 0x00, 0x00, 0x2f, 0x07,
                0xc0, 0x01, 0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff,
                0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97,
                0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9,
                0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8,
                0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe,
                0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11,
                0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c,
                0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0,
                0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57, 0x60, 0x16,
                0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e,
                0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39,
                0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {   // BestCompression with two frames
            &Animation {
                Images: []image.Image{
                    frame1,
                    frame2,
                },
                Durations: []uint {
                    100,
                    200,
                },
                Disposals: []uint {
                    1,
                    0,
                },
            },
            BestCompression,
            []byte {
                0x52, 0x49, 0x46, 0x46, 0x06, 0x01, 0x00, 0x00,
                0x57, 0x45, 0x42, 0x50, 0x56, 0x50, 0x38, 0x58,
                0x0a, 0x00, 0x00, 0x00, 0x12, 0x00, 0x00, 0x00,
                0x07, 0x00, 0x00, 0x07, 0x00, 0x00, 0x41, 0x4e,
                0x49, 0x4d, 0x06, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x41, 0x4e, 0x4d, 0x46,
                0x5a, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x03, 0x00, 0x00, 0x03, 0x00, 0x00,
                0x64, 0x00, 0x00, 0x01, 0x56, 0x50, 0x38, 0x4c,
                0x42, 0x00, 0x00, 0x00, 0x2f, 0x03, 0xc0, 0x00,
                0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff, 0xe1, 0x32,
                0x08, 0xc8, 0xc9, 0xf9, 0x4b, 0x4f, 0xe3, 0xfd,
                0xfd, 0xfd, 0x59, 0xf3, 0x47, 0xc9, 0xdf, 0xdf,
                0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0xdf, 0x1f, 0x5c,
                0x20, 0x40, 0xe0, 0xff, 0x19, 0x41, 0xb0, 0xc9,
                0x9e, 0xbf, 0x73, 0x02, 0xd9, 0x64, 0x99, 0x1d,
                0x2d, 0xf4, 0x80, 0xcc, 0x0a, 0xf8, 0x56, 0xc7,
                0xe3, 0xcf, 0xbe, 0xc6, 0x0e, 0x00, 0x41, 0x4e,
                0x4d, 0x46, 0x78, 0x00, 0x00, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x07, 0x00, 0x00, 0x07,
                0x00, 0x00, 0xc8, 0x00, 0x00, 0x00, 0x56, 0x50,
                0x38, 0x4c, 0x60, 0x00, 0x00, 0x00, 0x2f, 0x07,
                0xc0, 0x01, 0x10, 0x0d, 0x94, 0x20, 0xa2, 0xff,
                0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98, 0xf3, 0x97,
                0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f, 0x3a, 0xf9,
                0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f, 0xb6, 0xf8,
                0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf, 0x77, 0xfe,
                0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe, 0xce, 0x11,
                0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47, 0x10, 0x6c,
                0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09, 0x10, 0xe0,
                0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57, 0x60, 0x16,
                0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83, 0x9f, 0x8e,
                0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7, 0x8c, 0x39,
                0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
    }{
        b := &bytes.Buffer{}
        EncodeAll(b, tt.ani, &Options{CompressionLevel: tt.level})

        result := b.Bytes()

        if !bytes.Equal(result, tt.expectedBytes) {
            t.Errorf("test %v: BitStream mismatch. Got %s, expected %s", id, result, tt.expectedBytes)
        }
    }
}

func TestWriteChunkVP8X(t *testing.T) {
    for id, tt := range []struct {
        bounds       image.Rectangle
        flagAlpha    bool
        flagAni      bool
        expectedBits []byte
    }{
        {
            bounds:   image.Rect(0, 0, 16, 16),
            flagAlpha: false,
            flagAni:   false,
            expectedBits: []byte{
                'V', 'P', '8', 'X',
                0x0a, 0x00, 0x00, 0x00,     // Chunk size (10)
                0x00,                       // Flags
                0x00, 0x00, 0x00,           // Reserved
                0x0f, 0x00, 0x00,           // Width - 1 = 15
                0x0f, 0x00, 0x00,           // Height - 1 = 15
            },
        },
        {
            bounds:   image.Rect(0, 0, 32, 32),
            flagAlpha: true,
            flagAni:   false,
            expectedBits: []byte{
                'V', 'P', '8', 'X',
                0x0a, 0x00, 0x00, 0x00,
                0x10,                       // Flags (alpha bit set)
                0x00, 0x00, 0x00,
                0x1f, 0x00, 0x00,
                0x1f, 0x00, 0x00,
            },
        },
        {
            bounds:   image.Rect(0, 0, 64, 128),
            flagAlpha: false,
            flagAni:   true,
            expectedBits: []byte{
                'V', 'P', '8', 'X',
                0x0a, 0x00, 0x00, 0x00,
                0x02,                       // Flags (animation bit set)
                0x00, 0x00, 0x00,
                0x3f, 0x00, 0x00,           // Width - 1 = 63
                0x7f, 0x00, 0x00,           // Height - 1 = 127
            },
        },
        {
            bounds:   image.Rect(0, 0, 256, 256),
            flagAlpha: true,
            flagAni:   true,
            expectedBits: []byte{
                'V', 'P', '8', 'X',
                0x0a, 0x00, 0x00, 0x00,
                0x12,                       // Flags (alpha + animation bits set)
                0x00, 0x00, 0x00,
                0xff, 0x00, 0x00,           // Width - 1 = 255
                0xff, 0x00, 0x00,           // Height - 1 = 255
            },
        },
    }{
        buffer := &bytes.Buffer{}
        writeChunkVP8X(buffer, tt.bounds, tt.flagAlpha, tt.flagAni)

        if !bytes.Equal(buffer.Bytes(), tt.expectedBits) {
            t.Errorf("test %d: buffer mismatch expected: %v got: %v\n", id, tt.expectedBits, buffer.Bytes())
            continue
        }
    }
}

func TestWriteFramesErrors(t *testing.T) {
    frame := generateTestImageNRGBA(0, 0, 64, true)

    for id, tt := range []struct {
        ani             *Animation
        method          int
        expectedMsg     string
    }{
        {
            &Animation {
                Images: []image.Image{},
            },
            4,
            "must provide at least one image",
        },
        {
            &Animation {
                Images: []image.Image{
                    frame,
                },
            },
            4,
            "mismatched image and durations lengths",
        },
        {
            &Animation {
                Images: []image.Image{
                    frame,
                },
                Durations: []uint {
                    100,
                },
            },
            4,
            "mismatched image and disposals lengths",
        },
        {
            // Note: although this test is grouped with writeFrames error tests,
            // it specifically targets an error inside writeBitStream, which is called by writeFrames
            &Animation {
                Images: []image.Image{
                    frame,
                },
                Durations: []uint {
                    100,
                },
                Disposals: []uint {
                    1,
                },
            },
            4,
            "invalid image size",
        },
    }{
        _, _, err := writeFrames(tt.ani, tt.method)
        if err == nil {
            t.Errorf("test %v: expected error %v got nil", id, tt.expectedMsg)
            continue
        }

        if err != nil && err.Error() != tt.expectedMsg {
            t.Errorf("test %v: expected error %v got %v", id, tt.expectedMsg, err)
            continue
        }
    }
}


func TestWriteFrames(t *testing.T) {
    frame1 := generateTestImageNRGBA(12, 12, 64, false)
    frame2 := generateTestImageNRGBA(16, 16, 64, true)

    for id, tt := range []struct {
        ani             *Animation
        method          int
        expectedAlpha   bool
        expectedBits    []byte
    }{
        {
            ani: &Animation {
                Images: []image.Image{
                    frame1,
                },
                Durations: []uint {
                    100,
                },
                Disposals: []uint {
                    1,
                },
            },
            method: 4,
            expectedAlpha: false,
            expectedBits: []byte {
                0x41, 0x4e, 0x4d, 0x46, 0xb8, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0b, 0x00,
                0x00, 0x0b, 0x00, 0x00, 0x64, 0x00, 0x00, 0x01,
                0x56, 0x50, 0x38, 0x4c, 0xa0, 0x00, 0x00, 0x00,
                0x2f, 0x0b, 0xc0, 0x02, 0x00, 0x0d, 0x88, 0x09,
                0x8b, 0xc3, 0xf4, 0xaf, 0x1f, 0xd1, 0xff, 0x58,
                0x08, 0x97, 0x63, 0x80, 0x76, 0x04, 0xe7, 0xa3,
                0x0d, 0x5a, 0xd0, 0x16, 0x6e, 0x5b, 0x86, 0xe7,
                0x0f, 0x18, 0x7f, 0x7f, 0x93, 0xa5, 0xaf, 0xbf,
                0x59, 0x2d, 0xeb, 0xcf, 0xb4, 0xfe, 0xfe, 0xb0,
                0xa5, 0x2e, 0x42, 0xe8, 0x7b, 0xc9, 0x7d, 0xa8,
                0x73, 0xf9, 0xf4, 0x08, 0x01, 0xc1, 0xc9, 0x21,
                0x84, 0xf4, 0x08, 0xa1, 0x84, 0x30, 0xa4, 0x21,
                0x3c, 0x52, 0x08, 0x04, 0xc1, 0x26, 0x43, 0x0b,
                0xed, 0x68, 0xa1, 0x85, 0xd0, 0xb0, 0x08, 0x16,
                0x9c, 0x22, 0x14, 0xb6, 0x1d, 0x69, 0xf5, 0x7b,
                0xef, 0x6d, 0x2d, 0x5d, 0xfa, 0x34, 0x38, 0x0c,
                0x62, 0xe2, 0x6f, 0x3d, 0xef, 0x8b, 0xa6, 0x8a,
                0x5a, 0xb9, 0x2f, 0x1d, 0xaf, 0x66, 0x39, 0x14,
                0x76, 0xd3, 0x74, 0xa8, 0x28, 0xca, 0x34, 0xcd,
                0x8f, 0xa2, 0x50, 0x53, 0x8f, 0x32, 0x4d, 0x1f,
                0xa2, 0xf5, 0x9f, 0xaf, 0x0c, 0x89, 0x64, 0xc1,
                0x30, 0xdc, 0x24, 0x64, 0x30, 0x0c, 0x73, 0x27,
                0x99, 0x1c, 0x3c, 0xe5, 0xd4, 0x03, 0xe7, 0x0d,
            },
        },
        {
            ani: &Animation {
                Images: []image.Image{
                    frame1,
                    frame2,
                },
                Durations: []uint {
                    100,
                    20,
                },
                Disposals: []uint {
                    0,
                    0,
                },
            },
            method: 4,
            expectedAlpha: true,
            expectedBits: []byte {
                0x41, 0x4e, 0x4d, 0x46, 0xb8, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0b, 0x00,
                0x00, 0x0b, 0x00, 0x00, 0x64, 0x00, 0x00, 0x00,
                0x56, 0x50, 0x38, 0x4c, 0xa0, 0x00, 0x00, 0x00,
                0x2f, 0x0b, 0xc0, 0x02, 0x00, 0x0d, 0x88, 0x09,
                0x8b, 0xc3, 0xf4, 0xaf, 0x1f, 0xd1, 0xff, 0x58,
                0x08, 0x97, 0x63, 0x80, 0x76, 0x04, 0xe7, 0xa3,
                0x0d, 0x5a, 0xd0, 0x16, 0x6e, 0x5b, 0x86, 0xe7,
                0x0f, 0x18, 0x7f, 0x7f, 0x93, 0xa5, 0xaf, 0xbf,
                0x59, 0x2d, 0xeb, 0xcf, 0xb4, 0xfe, 0xfe, 0xb0,
                0xa5, 0x2e, 0x42, 0xe8, 0x7b, 0xc9, 0x7d, 0xa8,
                0x73, 0xf9, 0xf4, 0x08, 0x01, 0xc1, 0xc9, 0x21,
                0x84, 0xf4, 0x08, 0xa1, 0x84, 0x30, 0xa4, 0x21,
                0x3c, 0x52, 0x08, 0x04, 0xc1, 0x26, 0x43, 0x0b,
                0xed, 0x68, 0xa1, 0x85, 0xd0, 0xb0, 0x08, 0x16,
                0x9c, 0x22, 0x14, 0xb6, 0x1d, 0x69, 0xf5, 0x7b,
                0xef, 0x6d, 0x2d, 0x5d, 0xfa, 0x34, 0x38, 0x0c,
                0x62, 0xe2, 0x6f, 0x3d, 0xef, 0x8b, 0xa6, 0x8a,
                0x5a, 0xb9, 0x2f, 0x1d, 0xaf, 0x66, 0x39, 0x14,
                0x76, 0xd3, 0x74, 0xa8, 0x28, 0xca, 0x34, 0xcd,
                0x8f, 0xa2, 0x50, 0x53, 0x8f, 0x32, 0x4d, 0x1f,
                0xa2, 0xf5, 0x9f, 0xaf, 0x0c, 0x89, 0x64, 0xc1,
                0x30, 0xdc, 0x24, 0x64, 0x30, 0x0c, 0x73, 0x27,
                0x99, 0x1c, 0x3c, 0xe5, 0xd4, 0x03, 0xe7, 0x0d,
                0x41, 0x4e, 0x4d, 0x46, 0xa0, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0f, 0x00,
                0x00, 0x0f, 0x00, 0x00, 0x14, 0x00, 0x00, 0x00,
                0x56, 0x50, 0x38, 0x4c, 0x88, 0x00, 0x00, 0x00,
                0x2f, 0x0f, 0xc0, 0x03, 0x10, 0x0d, 0x00, 0x05,
                0x72, 0xf2, 0xd7, 0x4e, 0x21, 0xa2, 0xff, 0xa9,
                0x2e, 0xc6, 0x10, 0xe5, 0x8a, 0x79, 0xf5, 0x87,
                0xce, 0xa5, 0x3b, 0x99, 0x69, 0x05, 0xe2, 0x8f,
                0x52, 0x7f, 0x7f, 0xaf, 0xdc, 0xd6, 0x1f, 0xe5,
                0xfb, 0xfb, 0x4f, 0xd1, 0xea, 0x8f, 0x12, 0x7f,
                0x7f, 0xaf, 0xfa, 0xfb, 0x23, 0x7d, 0x7f, 0x2d,
                0x82, 0x60, 0x93, 0x3d, 0x7f, 0xe7, 0x08, 0x82,
                0x4d, 0xf6, 0xfc, 0x9d, 0x23, 0x08, 0x36, 0x29,
                0xb3, 0xa1, 0x1d, 0x9d, 0x68, 0x83, 0xa4, 0x10,
                0x08, 0x32, 0xdf, 0x80, 0x73, 0x80, 0x89, 0x65,
                0xef, 0x28, 0xf6, 0xf1, 0x7b, 0xed, 0x55, 0xd0,
                0x89, 0xb1, 0x92, 0x80, 0xcf, 0x4b, 0x5f, 0xac,
                0x49, 0xc0, 0x29, 0xb6, 0x54, 0x94, 0x37, 0x68,
                0x7a, 0xf4, 0x75, 0xf5, 0xdf, 0xc5, 0xc5, 0x6d,
                0x6a, 0x9e, 0xc1, 0x49, 0x25, 0xac, 0x54, 0x87,
                0x2d, 0xd5, 0x0a, 0x24, 0xfd, 0x7d, 0xbd, 0x06,
            },
        },
        {   // method=0 (BestSpeed)
            ani: &Animation {
                Images: []image.Image{
                    frame1,
                },
                Durations: []uint {
                    100,
                },
                Disposals: []uint {
                    1,
                },
            },
            method: 0,
            expectedAlpha: false,
            expectedBits: []byte {
                0x41, 0x4e, 0x4d, 0x46, 0x94, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0b, 0x00,
                0x00, 0x0b, 0x00, 0x00, 0x64, 0x00, 0x00, 0x01,
                0x56, 0x50, 0x38, 0x4c, 0x7c, 0x00, 0x00, 0x00,
                0x2f, 0x0b, 0xc0, 0x02, 0x00, 0x8d, 0x94, 0x20,
                0xa2, 0xff, 0xe1, 0x72, 0x0c, 0xd0, 0x6e, 0x20,
                0x7d, 0xb4, 0xa2, 0x05, 0xad, 0x70, 0xd9, 0x32,
                0x3c, 0x7f, 0xc0, 0xf8, 0xfb, 0xfb, 0xfb, 0xfb,
                0xdb, 0xac, 0x3f, 0xd3, 0xf8, 0xfb, 0xc3, 0x0e,
                0x7d, 0xe8, 0xe7, 0xd2, 0x7b, 0xa8, 0x73, 0x09,
                0x3d, 0x41, 0xb0, 0xc9, 0xd0, 0x42, 0x0b, 0xed,
                0x68, 0x04, 0xc1, 0x26, 0x47, 0x0b, 0x6d, 0x68,
                0xa1, 0x05, 0xd9, 0xb4, 0x09, 0x68, 0x86, 0x9e,
                0x22, 0x69, 0xcd, 0xcc, 0xd8, 0xac, 0x5e, 0x55,
                0x35, 0xe8, 0x71, 0xd9, 0x86, 0x1d, 0xc9, 0x5c,
                0xb7, 0x24, 0x49, 0xcf, 0xf2, 0x23, 0xc6, 0x11,
                0x9f, 0x15, 0x75, 0xb4, 0xe9, 0xfe, 0x58, 0xee,
                0xc7, 0x2b, 0x43, 0x10, 0x2c, 0xd1, 0x34, 0x4f,
                0x10, 0x84, 0xa9, 0x69, 0xda, 0xb3, 0x75, 0xc4,
                0xfd, 0x07, 0x9f, 0x01,
            },
        },
        {   // method=6 (BestCompression)
            ani: &Animation {
                Images: []image.Image{
                    frame1,
                },
                Durations: []uint {
                    100,
                },
                Disposals: []uint {
                    1,
                },
            },
            method: 6,
            expectedAlpha: false,
            expectedBits: []byte {
                0x41, 0x4e, 0x4d, 0x46, 0xb8, 0x00, 0x00, 0x00,
                0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x0b, 0x00,
                0x00, 0x0b, 0x00, 0x00, 0x64, 0x00, 0x00, 0x01,
                0x56, 0x50, 0x38, 0x4c, 0xa0, 0x00, 0x00, 0x00,
                0x2f, 0x0b, 0xc0, 0x02, 0x00, 0x0d, 0x88, 0x09,
                0x8b, 0xc3, 0xf4, 0xaf, 0x1f, 0xd1, 0xff, 0x58,
                0x08, 0x97, 0x63, 0x80, 0x76, 0x04, 0xe7, 0xa3,
                0x0d, 0x5a, 0xd0, 0x16, 0x6e, 0x5b, 0x86, 0xe7,
                0x0f, 0x18, 0x7f, 0x7f, 0x93, 0xa5, 0xaf, 0xbf,
                0x59, 0x2d, 0xeb, 0xcf, 0xb4, 0xfe, 0xfe, 0xb0,
                0xa5, 0x2e, 0x42, 0xe8, 0x7b, 0xc9, 0x7d, 0xa8,
                0x73, 0xf9, 0xf4, 0x08, 0x01, 0xc1, 0xc9, 0x21,
                0x84, 0xf4, 0x08, 0xa1, 0x84, 0x30, 0xa4, 0x21,
                0x3c, 0x52, 0x08, 0x04, 0xc1, 0x26, 0x43, 0x0b,
                0xed, 0x68, 0xa1, 0x85, 0xd0, 0xb0, 0x08, 0x16,
                0x9c, 0x22, 0x14, 0xb6, 0x1d, 0x69, 0xf5, 0x7b,
                0xef, 0x6d, 0x2d, 0x5d, 0xfa, 0x34, 0x38, 0x0c,
                0x62, 0xe2, 0x6f, 0x3d, 0xef, 0x8b, 0xa6, 0x8a,
                0x5a, 0xb9, 0x2f, 0x1d, 0xaf, 0x66, 0x39, 0x14,
                0x76, 0xd3, 0x74, 0xa8, 0x28, 0xca, 0x34, 0xcd,
                0x8f, 0xa2, 0x50, 0x53, 0x8f, 0x32, 0x4d, 0x1f,
                0xa2, 0xf5, 0x9f, 0xaf, 0x0c, 0x89, 0x64, 0xc1,
                0x30, 0xdc, 0x24, 0x64, 0x30, 0x0c, 0x73, 0x27,
                0x99, 0x1c, 0x3c, 0xe5, 0xd4, 0x03, 0xe7, 0x0d,
            },
        },
    }{

        buffer, alpha, err := writeFrames(tt.ani, tt.method)
        if err != nil {
            t.Errorf("test %v: unexpected error %v", id, err)
            continue
        }

        if alpha != tt.expectedAlpha {
            t.Errorf("test %v: expected alpha as %v got %v", id, tt.expectedAlpha, alpha)
            continue
        }
        
        if !bytes.Equal(buffer.Bytes(), tt.expectedBits) {
            t.Errorf("test %d: buffer mismatch expected: %v got: %v\n", id, tt.expectedBits, buffer.Bytes())
            continue
        }
    }
}

func TestWriteBitStreamHeader(t *testing.T) {
    for id, tt := range []struct {
        bounds       image.Rectangle
        hasAlpha     bool
        expectedBits []byte
    }{
        // Test case with no alpha channel
        {
            bounds:   image.Rect(0, 0, 16, 16),
            hasAlpha: false,
            expectedBits: []byte{
                0x2f,       // Header prefix
                0x0f, 0xc0, // Width - 1 (14 bits: 15) + first 6 bits of Height - 1
                0x03, 0x00, // Remaining bits of Height - 1 (14 bits: 15) + no alpha + padding
            },
        },
        // Test case with alpha channel
        {
            bounds:   image.Rect(0, 0, 32, 32),
            hasAlpha: true,
            expectedBits: []byte{
                0x2f,       // Header prefix
                0x1f, 0xc0, // Width - 1 (14 bits: 31) + first 6 bits of Height - 1
                0x07, 0x10, // Remaining bits of Height - 1 (14 bits: 31) + alpha + padding
            },
        },
        // Larger rectangle with no alpha
        {
            bounds:   image.Rect(0, 0, 128, 64),
            hasAlpha: false,
            expectedBits: []byte{
                0x2f,       // Header prefix
                0x7f, 0xc0, // Width - 1 (14 bits: 127) + first 6 bits of Height - 1
                0x0f, 0x00, // Remaining bits of Height - 1 (14 bits: 63) + no alpha + padding
            },
        },
    }{
        buffer := &bytes.Buffer{}
        writer := &bitWriter{
            Buffer:        buffer,
            BitBuffer:     0,
            BitBufferSize: 0,
        }

        writeBitStreamHeader(writer, tt.bounds, tt.hasAlpha)

        if !bytes.Equal(buffer.Bytes(), tt.expectedBits) {
            t.Errorf("test %d: buffer mismatch expected: %v got: %v\n", id, tt.expectedBits, buffer.Bytes())
            continue
        }
    }
}

func TestWritBitStreamErrors(t *testing.T) {
    for id, tt := range []struct {
        img         image.Image
        method      int
        expectedMsg string
    }{
        {
            nil,
            4,
            "image is nil",
        },
        {
            image.NewNRGBA(image.Rectangle{}),
            4,
            "invalid image size",
        },
        {
            image.NewNRGBA(image.Rect(0, 0, 1 << 14 + 1, 1 << 14 + 1)),
            4,
            "invalid image size",
        },
    }{
        _, _, err := writeBitStream(tt.img, tt.method)
        if err == nil {
            t.Errorf("test %v: expected error %v got nil", id, tt.expectedMsg)
            continue
        }

        if err != nil && err.Error() != tt.expectedMsg {
            t.Errorf("test %v: expected error %v got %v", id, tt.expectedMsg, err)
            continue
        }
    }
}

func TestWriteBitStream(t *testing.T) {
    for id, tt := range []struct {
        img                 image.Image
        method              int
        expectedAlpha       bool
        expectedBytes       []byte
    }{
        {
            generateTestImageNRGBA(8, 8, 64, true),
            4,
            true,
            []byte {
                0x2f, 0x07, 0xc0, 0x01, 0x10, 0x0d, 0x94, 0x20,
                0xa2, 0xff, 0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98,
                0xf3, 0x97, 0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f,
                0x3a, 0xf9, 0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f,
                0xb6, 0xf8, 0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf,
                0x77, 0xfe, 0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe,
                0xce, 0x11, 0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47,
                0x10, 0x6c, 0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09,
                0x10, 0xe0, 0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57,
                0x60, 0x16, 0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83,
                0x9f, 0x8e, 0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7,
                0x8c, 0x39, 0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {
            generateTestImageNRGBA(8, 8, 64, false),
            4,
            false,
            []byte {
                0x2f, 0x07, 0xc0, 0x01, 0x00, 0x0d, 0x08, 0x48,
                0x92, 0x20, 0xff, 0xef, 0x8f, 0xe8, 0x7f, 0x34,
                0x2e, 0xb6, 0x00, 0xe4, 0x08, 0x5a, 0xb4, 0xa0,
                0x05, 0xed, 0x31, 0xc7, 0x1f, 0x30, 0xfe, 0xfe,
                0xfe, 0xfe, 0xfe, 0xfe, 0x9a, 0xe7, 0xef, 0xef,
                0x8f, 0x9a, 0xe6, 0xd5, 0xaf, 0xb9, 0x3e, 0xd4,
                0x69, 0x96, 0x9e, 0x20, 0xd8, 0x64, 0x68, 0x47,
                0x0b, 0x2d, 0x34, 0x82, 0x60, 0x93, 0xa1, 0x85,
                0x76, 0xb4, 0xd0, 0x22, 0x84, 0x62, 0x3b, 0xfe,
                0x19, 0xa3, 0xd3, 0x90, 0x8b, 0x2c, 0xff, 0xb8,
                0xe9, 0xe8, 0x7e, 0x86, 0xc6, 0x56, 0xd3, 0xd2,
                0x4f, 0xbe, 0x77, 0x65, 0x48, 0x04, 0xa4, 0x38,
                0x45, 0x25, 0xcb, 0x1e, 0x8a, 0x0f, 0x16, 0x00,
            },
        },
        {   // method=0 (BestSpeed)
            generateTestImageNRGBA(8, 8, 64, true),
            0,
            true,
            []byte {
                0x2f, 0x07, 0xc0, 0x01, 0x10, 0x4d, 0x94, 0x20,
                0xa2, 0xff, 0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98,
                0xf3, 0x97, 0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f,
                0x3a, 0xf9, 0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f,
                0xb6, 0xf8, 0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf,
                0x77, 0xfe, 0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe,
                0xce, 0x11, 0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47,
                0x10, 0x6c, 0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09,
                0x10, 0xe0, 0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57,
                0x60, 0x16, 0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83,
                0x9f, 0x8e, 0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7,
                0x8c, 0x39, 0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
        {   // method=6 (BestCompression)
            generateTestImageNRGBA(8, 8, 64, true),
            6,
            true,
            []byte {
                0x2f, 0x07, 0xc0, 0x01, 0x10, 0x0d, 0x94, 0x20,
                0xa2, 0xff, 0xe1, 0x62, 0x0c, 0xc0, 0x61, 0x98,
                0xf3, 0x97, 0xce, 0xab, 0x0e, 0xe7, 0xef, 0x8f,
                0x3a, 0xf9, 0xfe, 0xe2, 0x8f, 0x32, 0x7f, 0x7f,
                0xb6, 0xf8, 0xa3, 0xcc, 0xdf, 0xdf, 0xdf, 0xdf,
                0x77, 0xfe, 0x5a, 0x04, 0xc1, 0x26, 0x7b, 0xfe,
                0xce, 0x11, 0x04, 0x9b, 0xec, 0xf9, 0x3b, 0x47,
                0x10, 0x6c, 0x52, 0x66, 0x47, 0x1b, 0xfa, 0x09,
                0x10, 0xe0, 0x5c, 0x50, 0x49, 0xa9, 0xda, 0x57,
                0x60, 0x16, 0x67, 0xe7, 0xb2, 0x36, 0xd7, 0x83,
                0x9f, 0x8e, 0xbe, 0x2b, 0x87, 0xdb, 0x87, 0xe7,
                0x8c, 0x39, 0x3a, 0xb6, 0xa3, 0x1f, 0x27, 0x00,
            },
        },
    }{
        b, alpha, err := writeBitStream(tt.img, tt.method)
        if err != nil {
            t.Errorf("test %v: unexpected error %v", id, err)
            continue
        }

        if alpha != tt.expectedAlpha {
            t.Errorf("test %v: expected alpha as %v got %v", id, tt.expectedAlpha, alpha)
            continue 
        }

        result := b.Bytes()

        if !bytes.Equal(result, tt.expectedBytes) {
            t.Errorf("test %v: BitStream mismatch. Got %s, expected %s", id, result, tt.expectedBytes)
            continue
        }
    }
}

func TestWriteBitStreamDataErrors(t *testing.T) {
    imgpal := image.NewNRGBA(image.Rect(0, 0, 257, 1))
    for i := 0; i < 257; i++ {
        imgpal.Set(i, 0, color.NRGBA{
            R: uint8(i % 16 * 16),
            G: uint8((i / 16) % 16 * 16),
            B: uint8((i / 256) % 16 * 16),
            A: 255,
        })
    }

    for id, tt := range []struct {
        img         image.Image
        transforms  [4]bool
        method      int
        expectedMsg string
    }{
        {
            image.NewRGBA(image.Rectangle{}),
            [4]bool{ false, false, false, false, },
            4,
            "unsupported image format",
        },
        {
            imgpal,
            [4]bool{ false, false, false, true, },
            4,
            "palette exceeds 256 colors",
        },
    }{
        b := &bytes.Buffer{}
        s := &bitWriter{Buffer: b}

        err := writeBitStreamData(s, tt.img, 0, 0, 0, tt.transforms)
        if err == nil {
            t.Errorf("test %v: expected error %v got nil", id, tt.expectedMsg)
            continue
        }

        if err != nil && err.Error() != tt.expectedMsg {
            t.Errorf("test %v: expected error %v got %v", id, tt.expectedMsg, err)
            continue
        }
    }
}

func TestWriteBitStreamData(t *testing.T) {
    img := generateTestImageNRGBA(8, 8, 64, true)

    for id, tt := range []struct {
        transforms      [4]bool
        colorBits       int
        histoBits       int
        transBits       int
        expectedBytes   []byte
    }{
        { 
            [4]bool{
                false,  //transformPredict
                false,  //transformColor
                true,   //transformSubGreen
                false,  //transformColorIndexing
            },
            0,
            0,
            0,
            []byte{
                0xc5, 0xfc, 0x0b, 0x08, 0x8a, 0xfc, 0x1f, 0x4d,
                0x40, 0x50, 0xe4, 0xff, 0x68, 0x02, 0x01, 0x42,
                0x9a, 0x34, 0x69, 0xd2, 0x02, 0x98, 0x96, 0x0d,
                0x96, 0xab, 0xb5, 0x09, 0x6c, 0x6b, 0x09, 0xd6,
                0x2b, 0xcb, 0x06, 0xe6, 0x6a, 0x0d, 0x96, 0xb6,
                0x65, 0x82, 0xf5, 0x6a, 0x09, 0x00, 0xcb, 0xf1,
                0xa0, 0xac, 0x6a, 0x16, 0xf0, 0x5c, 0x09, 0xea,
                0x8a, 0xe3, 0x01, 0x5b, 0xd5, 0xa0, 0xe4, 0x39,
                0x16, 0xd4, 0x55, 0x09,
            },
        },
        {
            [4]bool{
                false,  //transformPredict
                false,  //transformColor
                true,   //transformSubGreen
                false,  //transformColorIndexing
            },
            8,
            0,
            0,
            []byte{
                0x15, 0x21, 0x6a, 0x68, 0x25, 0xbf, 0x7f, 0x69,
                0x6a, 0xbc, 0x08, 0x46, 0xf3, 0xe2, 0xa8, 0x42,
                0x11, 0x46, 0x15, 0x63, 0x70, 0x61, 0x56, 0xf1,
                0x28, 0x20, 0x28, 0xf2, 0x7f, 0x34, 0x01, 0x41,
                0xa1, 0xff, 0xa3, 0x09, 0x04, 0x08, 0x69, 0xd2,
                0xa4, 0x49, 0x0b, 0x09, 0x9d, 0xba, 0x74, 0x63,
                0xd1, 0x92, 0xe5, 0xc3, 0x64, 0xf0, 0x6f, 0x0e,
                0xe7, 0x7e, 0x62, 0xf2, 0xf0, 0x6f, 0x80, 0xac,
                0x9c, 0x3c, 0x86, 0x46, 0xc6, 0xce, 0xab, 0x66,
                0xaf, 0x7a, 0xf8, 0xda, 0xf4, 0x2b, 0x67, 0xaf,
            },
        },
        {
            [4]bool{
                false,  //transformPredict
                true,   //transformColor
                false,  //transformSubGreen
                false,  //transformColorIndexing
            },
            0,
            0,
            4,
            []byte{
                0x98, 0xff, 0xf9, 0x9f, 0x7f, 0x81, 0x00, 0x21,
                0x4d, 0x9a, 0x34, 0x69, 0x01, 0xa4, 0xd2, 0x20,
                0xa6, 0x2c, 0x81, 0x56, 0x11, 0xe4, 0xa4, 0x34,
                0x90, 0x29, 0x83, 0xa8, 0x95, 0x04, 0x39, 0x45,
                0x00, 0x28, 0xe3, 0x60, 0xae, 0x4d, 0x01, 0x67,
                0x13, 0xec, 0xc5, 0x38, 0xa0, 0x6b, 0x83, 0xc9,
                0x19, 0x05, 0x7b, 0x4d,
            },
        },
        {
            [4]bool{
                false,  //transformPredict
                true,   //transformColor
                false,  //transformSubGreen
                false,  //transformColorIndexing
            },
            8,
            0,
            4,
            []byte{
                0x22, 0xd4, 0x10, 0xb6, 0xe6, 0xf7, 0x97, 0x4e,
                0xe3, 0x7b, 0x9b, 0xcf, 0x24, 0x46, 0xd0, 0x45,
                0xd6, 0xe5, 0x31, 0x89, 0x08, 0xba, 0x79, 0x8c,
                0x60, 0xfe, 0xe7, 0x5f, 0x20, 0x40, 0x48, 0x93,
                0x26, 0x4d, 0x5a, 0x08, 0x94, 0x2a, 0x35, 0x86,
                0x46, 0xc6, 0xce, 0xe4, 0x65, 0xff, 0x1c, 0xfc,
                0x6f, 0xee, 0xa4, 0xb3, 0xff, 0x05, 0xa9, 0x4c,
                0x8e, 0xa5, 0x95, 0x75, 0xf0, 0xaa, 0x39, 0xab,
                0x1e, 0xb1, 0x0e, 0xfd, 0x2a, 0x38, 0xab,
            },
        },
        {
            [4]bool{
                true,   //transformPredict
                false,  //transformColor
                false,  //transformSubGreen
                false,  //transformColorIndexing
            },
            0,
            0,
            4,
            []byte{
                0x91, 0x12, 0x44, 0xf4, 0x3f, 0x20, 0x16, 0x4c,
                0xe6, 0x2f, 0xdd, 0x95, 0x83, 0x80, 0xa0, 0xc8,
                0xff, 0xd1, 0x04, 0x04, 0x45, 0xfe, 0x8f, 0x46,
                0x10, 0x6c, 0xb2, 0xcc, 0x42, 0x3b, 0xfa, 0x09,
                0x10, 0x30, 0x3b, 0x8e, 0xcb, 0xe3, 0x38, 0x6e,
                0x07, 0x04, 0x25, 0x40, 0x80, 0x23, 0x40, 0x05,
                0x02, 0x84, 0x0f, 0xb9, 0x4e, 0xd3, 0x81, 0x65,
                0x2c, 0x3e, 0x20, 0xe8, 0x5a, 0x77, 0xd6, 0x5d,
                0x80,
            },
        },
        {
            [4]bool{
                true,   //transformPredict
                false,  //transformColor
                false,  //transformSubGreen
                false,  //transformColorIndexing
            },
            8,
            0,
            4,
            []byte{
                0x91, 0x12, 0x44, 0xf4, 0x3f, 0x44, 0x8c, 0x01,
                0x38, 0x0c, 0x73, 0xfe, 0xd2, 0x79, 0xd5, 0xe1,
                0x64, 0xc6, 0xd1, 0x48, 0xcc, 0x27, 0x12, 0x63,
                0x9c, 0x86, 0x80, 0xa0, 0xd0, 0xff, 0xd1, 0x04,
                0x04, 0x45, 0xfe, 0x8f, 0x46, 0x10, 0x6c, 0x52,
                0x66, 0x47, 0x1b, 0xfa, 0x09, 0x10, 0xc8, 0x59,
                0xa4, 0x42, 0x49, 0xed, 0x2b, 0x61, 0xe0, 0xec,
                0x5c, 0xd8, 0x5c, 0x0f, 0x7e, 0x0c, 0xef, 0xca,
                0xb0, 0x7d, 0x74, 0xce, 0x9c, 0xa3, 0x73, 0x3b,
                0xfa, 0x71,
            },
        },
        {
            [4]bool{
                true,   //transformPredict
                false,  //transformColor
                true,   //transformSubGreen
                false,  //transformColorIndexing
            },
            0,
            0,
            4,
            []byte{
                0x8d, 0x94, 0x20, 0xa2, 0xff, 0x01, 0xb1, 0x60,
                0x32, 0x7f, 0xe9, 0xae, 0x1c, 0x08, 0x82, 0x4d,
                0xf6, 0xfc, 0x9d, 0x23, 0x08, 0x36, 0x59, 0xf9,
                0x3b, 0x9f, 0x20, 0xd8, 0x64, 0x99, 0x85, 0x76,
                0xf4, 0x13, 0x20, 0x60, 0xee, 0x38, 0x2e, 0xaf,
                0x1d, 0xc7, 0xdd, 0x01, 0x41, 0x5b, 0x80, 0x00,
                0x47, 0x80, 0xda, 0x20, 0x40, 0xf8, 0x90, 0xab,
                0x14, 0x15, 0xb8, 0x1c, 0x17, 0x1d, 0x10, 0xe4,
                0xad, 0x73, 0xeb, 0x3c, 0x40,
            },
        },
        {
            [4]bool{
                true,   //transformPredict
                false,  //transformColor
                true,   //transformSubGreen
                false,  //transformColorIndexing
            },
            8,
            0,
            4,
            []byte{
                0x8d, 0x94, 0x20, 0xa2, 0xff, 0x21, 0x62, 0x0c,
                0xc0, 0x61, 0x98, 0xf3, 0x97, 0xce, 0xab, 0x0e,
                0x47, 0x34, 0x85, 0x46, 0x62, 0x3e, 0x91, 0x18,
                0xe3, 0x34, 0x08, 0x82, 0x4d, 0xf6, 0xfc, 0x9d,
                0x23, 0x08, 0x36, 0xd9, 0xf3, 0x77, 0x8e, 0x20,
                0xd8, 0xa4, 0xcc, 0x8e, 0x36, 0xf4, 0x13, 0x20,
                0xc0, 0xb9, 0xa0, 0x92, 0x52, 0xb5, 0xaf, 0xc0,
                0x2c, 0xce, 0xce, 0x65, 0x6d, 0xae, 0x07, 0x3f,
                0x1d, 0x7d, 0x57, 0x0e, 0xb7, 0x0f, 0xcf, 0x19,
                0x73, 0x74, 0x6c, 0x47, 0x3f,
            },
        },
        {   // paletted image
            [4]bool{
                false,   //transformPredict
                false,  //transformColor
                false,   //transformSubGreen
                true,   //transformColorIndexing
            },
            4,
            0,
            0,
            []byte{
                0x67, 0x20, 0x10, 0x48, 0xda, 0x1f, 0x7a, 0x0d,
                0x01, 0x41, 0x91, 0xff, 0xa3, 0x09, 0x08, 0x8a,
                0xfc, 0x1f, 0x4d, 0x20, 0x90, 0x8c, 0x16, 0xda,
                0xe8, 0x81, 0x0c, 0xc0, 0x19, 0x20, 0x0f, 0xf0,
                0x0d, 0x20, 0x41, 0x93, 0x00, 0x4c, 0x10, 0x84,
                0x81, 0xd7, 0x3a, 0xac, 0x81, 0x09, 0x4c, 0x61,
                0x03, 0xff, 0xd5, 0xb0, 0x81, 0xe7, 0x82, 0xd8,
                0xc0, 0x84, 0x03, 0x55, 0x98, 0x82, 0x11, 0xfd,
                0x0f, 0x8c, 0xa9, 0x38, 0xf2, 0xf9, 0xe2, 0x36,
                0x3a, 0x53, 0xb9, 0xc9, 0x80, 0x1a, 0xba, 0xf2,
                0x93, 0x0f, 0xb6,
            },
        },
    }{
        b := &bytes.Buffer{}
        s := &bitWriter{Buffer: b}

        err := writeBitStreamData(s, img, tt.colorBits, tt.histoBits, tt.transBits, tt.transforms)
        if err != nil {
            t.Fatalf("test %v: writeBitStreamData returned error: %v", id, err)
        }

        result := b.Bytes()

        if !bytes.Equal(result, tt.expectedBytes) {
            t.Errorf("test %v: BitStream mismatch. Got %s, expected %s", id, result, tt.expectedBytes)
        }
    }
}

func TestWriteBitStreamDataColorTransform(t *testing.T) {
    // red and blue follow green, so the color transform makes the image smaller.
    img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
    for i := 0; i < 64 * 64; i++ {
        g := uint8(uint32(i * i * 2654435761) >> 26)
        img.SetNRGBA(i % 64, i / 64, color.NRGBA{g * 2, g, g / 2, 255})
    }

    var sizes []int
    for id, useColor := range []bool{false, true} {
        b := &bytes.Buffer{}
        s := &bitWriter{Buffer: b}
        writeBitStreamHeader(s, img.Bounds(), false)

        err := writeBitStreamData(s, img, 11, 3, 2, [4]bool{true, useColor, true, false})
        if err != nil {
            t.Fatalf("test %v: unexpected error %v", id, err)
        }

        s.alignByte()
        if b.Len() % 2 != 0 {
            b.WriteByte(0)
        }
        sizes = append(sizes, b.Len())

        file := &bytes.Buffer{}
        file.WriteString("RIFF")
        binary.Write(file, binary.LittleEndian, uint32(12 + b.Len()))
        file.WriteString("WEBPVP8L")
        binary.Write(file, binary.LittleEndian, uint32(b.Len()))
        file.Write(b.Bytes())

        decoded, err := Decode(file)
        if err != nil {
            t.Fatalf("test %v: unexpected decode error %v", id, err)
        }

        for i := 0; i < 64 * 64; i++ {
            got := color.NRGBAModel.Convert(decoded.At(i % 64, i / 64))
            expected := img.NRGBAAt(i % 64, i / 64)
            if got != expected {
                t.Fatalf("test %v: pixel %v expected %v got %v", id, i, expected, got)
            }
        }
    }

    if sizes[1] >= sizes[0] {
        t.Errorf("expected color transform to reduce the size, got %v without and %v with", sizes[0], sizes[1])
    }
}

func TestIsColorTransformUseful(t *testing.T) {
    for id, tt := range []struct {
        redScale        int
        expected        bool
    }{
        {0, false}, // red is constant, nothing to predict
        {1, true},  // red follows green
    }{
        pixels := make([]color.NRGBA, 64 * 64)
        for i := range pixels {
            g := int(uint32(i * i * 2654435761) >> 26) - 32
            pixels[i] = color.NRGBA{uint8(g * tt.redScale), uint8(g), 0, 255}
        }

        result := isColorTransformUseful(pixels, 64, 64, 3, 0)
        if result != tt.expected {
            t.Errorf("test %v: expected %v got %v", id, tt.expected, result)
        }
    }
}

func TestWriteImageData(t *testing.T) {
    for id, tt := range []struct {
        inputPixels     []color.NRGBA
        width           int
        height          int
        isRecursive     bool
        colorBits       int
        expectedBits    []byte
    }{
        {
            inputPixels: []color.NRGBA{
                {R: 100, G: 50, B: 150, A: 255},
                {R: 200, G: 100, B: 50, A: 255},
                {R: 100, G: 50, B: 150, A: 255}, // Same as the first pixel
            },
            width: 3,
            height: 1,
            isRecursive: false,
            colorBits: 2,
            expectedBits: []byte{
                0x45, 0x20, 0x90, 0x38, 0xcd, 0x94, 0xbf, 0xd0,
                0x27, 0x43, 0xbe, 0x8c, 0x65, 0xff, 0x23,
            },
        },
        {
            inputPixels: []color.NRGBA{
                {R: 100, G: 50, B: 150, A: 255},
                {R: 200, G: 100, B: 50, A: 255},
                {R: 100, G: 50, B: 150, A: 255}, // Same as the first pixel
            },
            width: 3,
            height: 1,
            isRecursive: false,
            colorBits: 0,
            expectedBits: []byte{
                0x2e, 0x43, 0x76, 0x32, 0xe4, 0xcb, 0x58, 0xf6, 
                0x3f, 0x38,
            },
        },
        {
            inputPixels: []color.NRGBA{
                {R: 100, G: 50, B: 150, A: 255},
                {R: 200, G: 100, B: 50, A: 255},
                {R: 100, G: 50, B: 150, A: 255}, // Same as the first pixel
            },
            width: 3,
            height: 1,
            isRecursive: true,
            colorBits: 2,
            expectedBits: []byte{
                0x85, 0x40, 0x20, 0x71, 0x9a, 0x29, 0x7f, 0xa1,
                0x4f, 0x86, 0x7c, 0x19, 0xcb, 0xfe, 0x47,
            },
        },
        {
            inputPixels: []color.NRGBA{
                {R: 100, G: 50, B: 150, A: 255},
                {R: 200, G: 100, B: 50, A: 255},
                {R: 100, G: 50, B: 150, A: 255}, // Same as the first pixel
            },
            width: 3,
            height: 1,
            isRecursive: true,
            colorBits: 0,
            expectedBits: []byte{
                0x5c, 0x86, 0xec, 0x64, 0xc8, 0x97, 0xb1, 0xec, 
                0x7f, 0x70,
            },
        },
    } {
        buffer := &bytes.Buffer{}
        writer := &bitWriter{
            Buffer:        buffer,
            BitBuffer:     0,
            BitBufferSize: 0,
        }

        writeImageData(writer, tt.inputPixels, tt.width, tt.height, tt.isRecursive, tt.colorBits)

        if !bytes.Equal(buffer.Bytes(), tt.expectedBits) {
            t.Errorf("test %d: buffer mismatch\nexpected: %v got: %v", id, tt.expectedBits, buffer.Bytes())
            continue
        }
    }
}

func TestGroupHistograms(t *testing.T) {
    // dark noise in the top half and bright noise in the bottom half, large enough to use groups.
    img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
    rnd := uint32(1)
    for i := range img.Pix {
        rnd = rnd * 1664525 + 1013904223
        img.Pix[i] = uint8(rnd >> 28)
        if i >= len(img.Pix) / 2 {
            img.Pix[i] = 255 - img.Pix[i]
        }
    }

    // repeat a part of the previous row every 8 rows, so there are matches of different lengths.
    for y := 7; y < 256; y += 8 {
        copy(img.Pix[y * img.Stride:][:y * 4], img.Pix[(y - 1) * img.Stride:])
    }

    pixels, err := flatten(img)
    if err != nil {
        t.Fatalf("unexpected error %v", err)
    }

    encoded := encodeImageData(pixels, 256, 256, 4)
    blocks, index, histos := groupHistograms(encoded, 256, 256, 4, 5)

    if len(blocks) != 64 || len(index) != len(encoded) {
        t.Fatalf("expected 64 blocks and %v indexes got %v and %v", len(encoded), len(blocks), len(index))
    }

    last := 0
    for i, block := range blocks {
        last = max(last, int(block.G))
        for _, other := range blocks[32:] {
            if i < 32 && block.G == other.G {
                t.Fatalf("block %v: expected dark and bright blocks in different groups", i)
            }
        }
    }

    if len(histos) != (last + 1) * 5 {
        t.Errorf("expected %v histograms got %v", (last + 1) * 5, len(histos))
    }

    // all groups together should contain the same symbols as the whole image.
    for i, histo := range computeHistograms(encoded, 4) {
        for s, expected := range histo {
            got := 0
            for j := i; j < len(histos); j += 5 {
                got += histos[j][s]
            }

            if got != expected {
                t.Fatalf("histogram %v: symbol %v expected %v got %v", i, s, expected, got)
            }
        }
    }

    for _, level := range []CompressionLevel{BestSpeed, DefaultCompression, BestCompression} {
        buf := &bytes.Buffer{}
        err := Encode(buf, img, &Options{CompressionLevel: level})
        if err != nil {
            t.Fatalf("level %v: unexpected error %v", level, err)
        }

        decoded, err := Decode(buf)
        if err != nil {
            t.Fatalf("level %v: unexpected decode error %v", level, err)
        }

        for i := 0; i < 256 * 256; i++ {
            got := color.NRGBAModel.Convert(decoded.At(i % 256, i / 256))
            expected := img.NRGBAAt(i % 256, i / 256)
            if got != expected {
                t.Fatalf("level %v: pixel %v expected %v got %v", level, i, expected, got)
            }
        }
    }
}

func TestEncodeImageData(t *testing.T) {
    for id, tt := range []struct {
        inputPixels     []color.NRGBA
        width           int
        height          int
        colorBits       int
        expectedEncoded []int
    }{
        {   //cached encoding
            inputPixels: []color.NRGBA{
                {R: 100, G: 50, B: 150, A: 255},
                {R: 200, G: 100, B: 50, A: 255},
                {R: 100, G: 50, B: 150, A: 255}, // Same as the first pixel
            },
            width: 3,
            height: 1,
            colorBits: 2,
            expectedEncoded: []int{
                50, 100, 150, 255, // First pixel
                100, 200, 50, 255, // Second pixel
                256 + 24 + 3,       // Cached first pixel (hash index 0)
            },
        },
        {   //full RGBA encoding
            inputPixels: []color.NRGBA{
                {R: 100, G: 50, B: 150, A: 255},
                {R: 200, G: 100, B: 50, A: 255},
                {R: 100, G: 50, B: 150, A: 255}, // Same as the first pixel
            },
            width: 3,
            height: 1,
            colorBits: 0,
            expectedEncoded: []int{
                50, 100, 150, 255,
                100, 200, 50, 255, 
                50, 100, 150, 255,  
            },
        },
    } {
        encoded := encodeImageData(tt.inputPixels, tt.width, tt.height, tt.colorBits)

        if !reflect.DeepEqual(encoded, tt.expectedEncoded) {
            t.Errorf("test %d: encoded data mismatch\nexpected: %+v\n     got: %+v", id, tt.expectedEncoded, encoded)
            continue
        }
    }
}

func TestEncodeImageDataMatches(t *testing.T) {
    for id, tt := range []struct {
        inputValues     []uint8
        expectedLengths []int
    }{
        // a repeat of 4 pixels is too short
        {[]uint8{1, 2, 3, 4, 5, 1, 2, 3, 4, 6}, nil},
        // a repeat of 5 pixels is long enough
        {[]uint8{1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 7}, []int{5}},
        // the second match (3, 4, 5, 7, 8) starts inside the first match
        {[]uint8{1, 2, 3, 4, 5, 6, 1, 2, 3, 4, 5, 7, 8, 9, 3, 4, 5, 7, 8, 10}, []int{5, 5}},
        // matches are limited to 4096 pixels
        {make([]uint8, 4200), []int{4096, 103}},
    } {
        pixels := make([]color.NRGBA, len(tt.inputValues))
        for i, v := range tt.inputValues {
            pixels[i] = color.NRGBA{v, v, v, 255}
        }

        encoded := encodeImageData(pixels, len(pixels), 1, 0)

        var got [][2]int
        for i := 0; i < len(encoded); i += 4 {
            if encoded[i + 0] >= 256 {
                got = append(got, [2]int{encoded[i + 0] - 256, encoded[i + 1]})
            }
        }

        var expected [][2]int
        for _, length := range tt.expectedLengths {
            s, l := prefixEncodeCode(length)
            expected = append(expected, [2]int{s, l})
        }

        if !reflect.DeepEqual(got, expected) {
            t.Errorf("test %v: expected matches %v got %v", id, expected, got)
        }
    }
}

func TestPrefixEncodeCode(t *testing.T) {
    tests := []struct {
        n                 int  // input value
        expectedCode      int  // expected prefix code
        expectedRemainder int  // expected remainder value
    }{
        // n <= 5: code should be max(0, n-1) and remainder 0.
        {-1, 0, 0}, // even negative numbers fall in this branch
        {0, 0, 0},
        {1, 0, 0},
        {2, 1, 0},
        {3, 2, 0},
        {4, 3, 0},
        {5, 4, 0},

        // n > 5: calculations using shifts.
        // For n = 6: n-1 = 5, loop runs once (5 >> 1 = 2) → shift=1, rem=2,
        // so returns (2 + 2*1, 6 - (2<<1) - 1) = (4, 1).
        {6, 4, 1},

        // For n = 7: n-1 = 6, loop: 6 >> 1 = 3 → shift=1, rem=3,
        // so returns (3 + 2*1, 7 - (3<<1) - 1) = (5, 0).
        {7, 5, 0},

        // For n = 8: n-1 = 7, loop: 7 >> 1 = 3 → shift=1, rem=3,
        // returns (3 + 2*1, 8 - (3<<1) - 1) = (5, 1).
        {8, 5, 1},

        // For n = 9: n-1 = 8, loop:
        // 8 >> 1 = 4, shift becomes 1; then 4 >> 1 = 2, shift becomes 2;
        // rem == 2 so returns (2 + 2*2, 9 - (2<<2) - 1) = (6, 0).
        {9, 6, 0},

        // For n = 10: returns (6, 1)
        {10, 6, 1},

        // For n = 11: returns (6, 2)
        {11, 6, 2},

        // For n = 12: returns (6, 3)
        {12, 6, 3},

        // For n = 13: n-1 = 12, loop: 12 >> 1 = 6 (shift=1),
        // then 6 >> 1 = 3 (shift=2), rem becomes 3 so returns (3+2*2, 13 - (3<<2) -1) = (7, 0).
        {13, 7, 0},

        // For n = 14: returns (7, 1)
        {14, 7, 1},

        // For n = 15: returns (7, 2)
        {15, 7, 2},

        // For n = 16: returns (7, 3)
        {16, 7, 3},
    }
    for idx, tt := range tests {
        code, remainder := prefixEncodeCode(tt.n)

        if code != tt.expectedCode {
            t.Errorf("Test %d: expected code %d, got %d", idx, tt.expectedCode, code)
            continue
        }
        if remainder != tt.expectedRemainder {
            t.Errorf("Test %d: expected remainder %d, got %d", idx, tt.expectedRemainder, remainder)
            continue
        }
    }
}

func TestPrefixEncodeBits(t *testing.T) {
    tests := []struct {
        prefix   int
        expected int
    }{
        // For prefix values less than 4, the function returns 0.
        {-10, 0},
        {-1, 0},
        {0, 0},
        {1, 0},
        {2, 0},
        {3, 0},
        // For prefix values 4 and above, the function computes (prefix-2) >> 1.
        // Example: For prefix = 4, (4-2) >> 1 = 2 >> 1 = 1.
        {4, 1},
        // For prefix = 5, (5-2) >> 1 = 3 >> 1 = 1.
        {5, 1},
        // For prefix = 6, (6-2) >> 1 = 4 >> 1 = 2.
        {6, 2},
        // For prefix = 7, (7-2) >> 1 = 5 >> 1 = 2.
        {7, 2},
        // For prefix = 8, (8-2) >> 1 = 6 >> 1 = 3.
        {8, 3},
        // For prefix = 9, (9-2) >> 1 = 7 >> 1 = 3.
        {9, 3},
        // For prefix = 10, (10-2) >> 1 = 8 >> 1 = 4.
        {10, 4},
        // Additional test cases
        {11, 4}, // (11-2)=9, 9 >> 1 = 4 (integer division)
        {12, 5}, // (12-2)=10, 10 >> 1 = 5
    }

    for idx, tt := range tests {
        result := prefixEncodeBits(tt.prefix)
        if result != tt.expected {
            t.Errorf("Test %d: expected %d got %d", idx, tt.expected, result)
        }
    }
}

func TestHash(t *testing.T) {
    tests := []struct {
        c        color.NRGBA
        shifts   int
        expected uint32
    }{
        {
            c:        color.NRGBA{R: 0, G: 0, B: 0, A: 0},
            shifts:   8,
            expected: 0,
        },
        {
            // Note: hash uses c.A as the most significant byte.
            // This test uses A=0, R=0, G=0, B=1 so that:
            //   x = 0<<24 | 0<<16 | 0<<8 | 1 = 1,
            //   then hash = (1 * 0x1e35a7bd) >> (32-8) = 0x1e35a7bd >> 24.
            // 0x1e35a7bd in hex is: 0x1e 0x35 0xa7 0xbd, so shifting right 24 bits yields 0x1e (30 in decimal).
            c:        color.NRGBA{R: 0, G: 0, B: 1, A: 0},
            shifts:   8,
            expected: 30,
        },
        {
            // Here x = 2 and so hash = (2*0x1e35a7bd) >> 24.
            // Since 0x1e35a7bd >> 24 is 30, doubling gives 60.
            c:        color.NRGBA{R: 0, G: 0, B: 2, A: 0},
            shifts:   8,
            expected: 60,
        },
        {
            // For c = {255,255,255,255} we have:
            //   x = 0xFF<<24 | 0xFF<<16 | 0xFF<<8 | 0xFF = 0xFFFFFFFF.
            // In 32-bit arithmetic, multiplying by 0x1e35a7bd gives:
            //   0xFFFFFFFF * 0x1e35a7bd ≡ -0x1e35a7bd (mod 2^32)
            // which equals 0x100000000 - 0x1e35a7bd = 0xE1CA5823 = 3788134467.
            c:        color.NRGBA{R: 255, G: 255, B: 255, A: 255},
            shifts:   32,
            expected: 3788134467,
        },
        {
            // Here x = 1<<24 = 0x01000000.
            // Multiplying by 0x1e35a7bd is equivalent to shifting the magic left 24 bits:
            //   (0x1e35a7bd << 24) mod 2^32.
            // Only the lower 8 bits of the magic survive in the final result,
            // so expected = (0x1e35a7bd & 0xFF) << 24 = 0xbd << 24 = 0xbd000000.
            c:        color.NRGBA{R: 0, G: 0, B: 0, A: 1},
            shifts:   32,
            expected: 0xbd000000,
        },
        {
            // With c = {R:0, G:0, B:1, A:0}, x = 1.
            // Then hash = (0x1e35a7bd) >> (32-16) = (0x1e35a7bd) >> 16.
            // Shifting 0x1e35a7bd right 16 bits yields 0x1e35, which is 7733 in decimal.
            c:        color.NRGBA{R: 0, G: 0, B: 1, A: 0},
            shifts:   16,
            expected: 7733,
        },
        {
            // case where shift is higher than maximum of 32 (should be set back to 32)
            c:        color.NRGBA{R: 255, G: 255, B: 255, A: 255},
            shifts:   33,
            expected: 3788134467,
        },
    }

    for id, tt := range tests {
        result := hash(tt.c, tt.shifts)
        if result != tt.expected {
            t.Errorf("test %v: expected hash as %v got %v", id, tt.expected, result)
        }
    }
}

func TestComputeHistograms(t *testing.T) {
    for id, tt := range []struct {
        pixels         []int
        colorBits      int
        expectedSizes  []int
        expectedCounts []map[int]int
    }{
        {
            pixels: []int{
                0xff, 0x01, 0x00, 0xff,
                0x00, 0xff, 0x00, 0xff,
                0x01, 0x01, 0xff, 0xff,
            },
            colorBits: 0,
            expectedSizes:  []int{256 + 24, 256, 256, 256, 40},
            expectedCounts: []map[int]int{
                {0: 1, 1: 1, 255: 1}, // histos[0]
                {0: 0, 1: 2, 255: 1}, // histos[1]
                {0: 2, 1: 0, 255: 1}, // histos[2]
                {0: 0, 1: 0, 255: 3}, // histos[3]
                {},                   // histos[4] (unused in this case)
            },
        },
        {
            pixels: []int{
                0xff, 0x01, 0x00, 0xff, 
                0x00, 0xff, 0x00, 0xff,
                0x01, 0x01, 0xff, 0xff,
            },
            colorBits: 4,
            expectedSizes:  []int{256 + 24 + (1 << 4), 256, 256, 256, 40},
            expectedCounts: []map[int]int{
                {0: 1, 1: 1, 255: 1}, // histos[0]
                {0: 0, 1: 2, 255: 1}, // histos[1]
                {0: 2, 1: 0, 255: 1}, // histos[2]
                {0: 0, 1: 0, 255: 3}, // histos[3]
                {},                   // histos[4] (unused in this case)
            },
        },
        {
            pixels: []int{
                0x104, 0x01, 0x02, 0x03, // over 256
                0xff, 0x01, 0x00, 0xff, 
                0x00, 0xff, 0x00, 0xff,
                0x01, 0x01, 0xff, 0xff,
            },
            colorBits: 4,
            expectedSizes:  []int{256 + 24 + (1 << 4), 256, 256, 256, 40},
            expectedCounts: []map[int]int{
                {0: 1, 1: 1, 255: 1}, // histos[0]
                {0: 0, 1: 2, 255: 1}, // histos[1]
                {0: 2, 1: 0, 255: 1}, // histos[2]
                {0: 0, 1: 0, 255: 3}, // histos[3]
                {2: 1},               // histos[4] (unused in this case)
            },
        },
    }{
        histos := computeHistograms(tt.pixels, tt.colorBits)

        for i, histo := range histos {
            if len(histo) != tt.expectedSizes[i] {
                t.Errorf("test %d: histos[%d] size mismatch\nexpected: %d\ngot: %d", id, i, tt.expectedSizes[i], len(histo))
                continue
            }
        }

        for histoIdx, expectedCounts := range tt.expectedCounts {
            for value, expectedCount := range expectedCounts {
                if histos[histoIdx][value] != expectedCount {
                    t.Errorf("test %d: histos[%d][%d] count mismatch\nexpected: %d\ngot: %d", id, histoIdx, value, expectedCount, histos[histoIdx][value])
                    continue
                }
            }
        }
    }
}

func TestGetMethodLevel(t *testing.T) {
    tests := []struct {
        lvl      CompressionLevel
        expected int
    }{
        {BestSpeed, 0},
        {DefaultCompression, 4},
        {BestCompression, 6},
        {CompressionLevel(99), 4}, // unknown level falls through to default
    }

    for idx, tt := range tests {
        result := getMethodLevel(tt.lvl)
        if result != tt.expected {
            t.Errorf("Test %d: expected %d got %d", idx, tt.expected, result)
        }
    }
}

func TestGetTransformBits(t *testing.T) {
    tests := []struct {
        method    int
        histoBits int
        expected  int
    }{
        // method < 4: maxBits = 6
        {0, 6, 6},
        // method >= 4: maxBits = 2, histoBits is larger so maxBits caps it
        {4, 6, 2},
        {6, 3, 2},
        // histoBits is smaller than maxBits so histoBits caps it
        {0, 3, 3},
    }

    for idx, tt := range tests {
        result := getTransformBits(tt.method, tt.histoBits)
        if result != tt.expected {
            t.Errorf("Test %d: expected %d got %d", idx, tt.expected, result)
            continue
        }
    }
}

func TestGetHistoBits(t *testing.T) {
    tests := []struct {
        method    int
        isIndexed bool
        width     int
        height    int
        expected  int
    }{
        // small image: bits = 7 - method = 3, size = 8*8 = 64, no adjustment needed
        {4, false, 64, 64, 3},
        // large image: starts at bits=3 with size > MAX_HUFF_IMAGE_SIZE (2600), gets bumped up
        {4, false, 2048, 2048, 6},
        // indexed image: bits = 9 - method = 5, size = 2*2 = 4, no adjustment needed
        {4, true, 64, 64, 5},
        // tiny indexed image: bits = 9, size = 1, walks down via the size==1 loop
        // until bits=3 (where subSample(8,2)=2 makes size=4, breaking the loop)
        {0, true, 8, 8, 3},
    }

    for idx, tt := range tests {
        result := getHistoBits(tt.method, tt.isIndexed, tt.width, tt.height)
        if result != tt.expected {
            t.Errorf("Test %d: expected %d got %d", idx, tt.expected, result)
            continue
        }
    }
}

func TestFlatten(t *testing.T) {
    for id, tt := range []struct {
        width       int
        height      int
        brightness  float64
        hasAlpha    bool
        expectError bool
        expectedErrorMsg string
    }{
        // Valid NRGBA image with alpha
        {
            width:       16,
            height:      16,
            brightness:  64,
            hasAlpha:    true,
            expectError: false,
            expectedErrorMsg: "",
        },
        // Valid NRGBA image without alpha
        {
            width:       16,
            height:      16,
            brightness:  64,
            hasAlpha:    false,
            expectError: false,
            expectedErrorMsg: "",
        },
        // Unsupported image format
        {
            width:       16,
            height:      16,
            brightness:  64,
            hasAlpha:    true,
            expectError: true, // Will convert to an unsupported format
            expectedErrorMsg: "unsupported image format",
        },
    }{
        img := generateTestImageNRGBA(tt.width, tt.height, tt.brightness, tt.hasAlpha)

        var testImage image.Image = img
        if tt.expectError {
            testImage = image.NewGray(img.Bounds())
        }

        pixels, err := flatten(testImage)

        if tt.expectError {
            if err == nil {
                t.Errorf("test %d: expected error but got nil", id)
                continue
            }
            
            if err.Error() != tt.expectedErrorMsg {
                t.Errorf("test %d: expected error %v got %v", id, tt.expectedErrorMsg, err)
                continue
            }

            continue
        }

        if err != nil {
            t.Errorf("test %d: unexpected error: %v", id, err)
            continue
        }

        for y := 0; y < tt.height; y++ {
            for x := 0; x < tt.width; x++ {
                index := y*tt.width + x
                expected := img.At(x, y).(color.NRGBA)
                actual := pixels[index]

                if expected != actual {
                    t.Errorf("test %d: pixel mismatch at (%d, %d): expected %+v, got %+v", id, x, y, expected, actual)
                    continue
                }
            }
        }
    }
}