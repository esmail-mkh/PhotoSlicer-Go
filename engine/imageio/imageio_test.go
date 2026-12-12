package imageio

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"photoslicer/engine/constants"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/gen2brain/avif"
)

func createTestPsd(path string, w, h int) error {
	var buf bytes.Buffer
	buf.WriteString("8BPS")
	buf.Write([]byte{0, 1})
	buf.Write(make([]byte, 6))
	_ = binary.Write(&buf, binary.BigEndian, uint16(3))
	_ = binary.Write(&buf, binary.BigEndian, uint32(h))
	_ = binary.Write(&buf, binary.BigEndian, uint32(w))
	_ = binary.Write(&buf, binary.BigEndian, uint16(8))
	_ = binary.Write(&buf, binary.BigEndian, uint16(3))
	_ = binary.Write(&buf, binary.BigEndian, uint32(0))
	_ = binary.Write(&buf, binary.BigEndian, uint32(0))
	_ = binary.Write(&buf, binary.BigEndian, uint32(0))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0))
	buf.Write(make([]byte, 3*w*h))
	return os.WriteFile(path, buf.Bytes(), 0644)
}

func createTestPng(path string, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 50, G: 120, B: 200, A: 255}}, image.Point{}, draw.Src)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func createTestWebp(path string, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 80, G: 180, B: 90, A: 255}}, image.Point{}, draw.Src)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return webp.Encode(f, img, &webp.Options{Quality: 90})
}

func createTestJpeg(path string, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 200, G: 80, B: 40, A: 255}}, image.Point{}, draw.Src)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return jpeg.Encode(f, img, &jpeg.Options{Quality: 90})
}

func TestOpenImageRobustFormats(t *testing.T) {
	tempDir := t.TempDir()

	pngPath := filepath.Join(tempDir, "test.png")
	if err := createTestPng(pngPath, 100, 150); err != nil {
		t.Fatalf("failed to create png: %v", err)
	}

	jpgPath := filepath.Join(tempDir, "test.jpg")
	if err := createTestJpeg(jpgPath, 120, 80); err != nil {
		t.Fatalf("failed to create jpg: %v", err)
	}

	jfifPath := filepath.Join(tempDir, "test.jfif")
	if err := createTestJpeg(jfifPath, 115, 85); err != nil {
		t.Fatalf("failed to create jfif: %v", err)
	}

	webpPath := filepath.Join(tempDir, "test.webp")
	if err := createTestWebp(webpPath, 90, 110); err != nil {
		t.Fatalf("failed to create webp: %v", err)
	}

	psdPath := filepath.Join(tempDir, "test.psd")
	if err := createTestPsd(psdPath, 70, 95); err != nil {
		t.Fatalf("failed to create psd: %v", err)
	}

	// Test decoding all supported formats
	formats := []struct {
		name string
		path string
		w    int
		h    int
	}{
		{"PNG", pngPath, 100, 150},
		{"JPEG", jpgPath, 120, 80},
		{"JFIF", jfifPath, 115, 85},
		{"WEBP", webpPath, 90, 110},
		{"PSD", psdPath, 70, 95},
	}

	for _, tc := range formats {
		t.Run(tc.name, func(t *testing.T) {
			img, err := OpenImageRobust(tc.path)
			if err != nil {
				t.Fatalf("OpenImageRobust failed for %s: %v", tc.name, err)
			}
			b := img.Bounds()
			if b.Dx() != tc.w || b.Dy() != tc.h {
				t.Errorf("%s bounds mismatch: expected %dx%d, got %dx%d", tc.name, tc.w, tc.h, b.Dx(), b.Dy())
			}

			// Test GetImageSizeFast
			w, h, err := GetImageSizeFast(tc.path)
			if err != nil {
				t.Fatalf("GetImageSizeFast failed for %s: %v", tc.name, err)
			}
			if w != tc.w || h != tc.h {
				t.Errorf("GetImageSizeFast %s size mismatch: expected %dx%d, got %dx%d", tc.name, tc.w, tc.h, w, h)
			}
		})
	}
}

func TestAnyImageExceedsWebPLimit(t *testing.T) {
	tempDir := t.TempDir()

	smallPath := filepath.Join(tempDir, "small.png")
	_ = createTestPng(smallPath, 800, 2000)

	if AnyImageExceedsWebPLimit([]string{smallPath}, false, 800) {
		t.Errorf("expected small image not to exceed limit")
	}

	tallPath := filepath.Join(tempDir, "tall.png")
	_ = createTestPng(tallPath, 800, constants.WebPMaxDimension+500)

	if !AnyImageExceedsWebPLimit([]string{tallPath}, false, 800) {
		t.Errorf("expected tall image to exceed WebP limit")
	}
}

func TestResizeBicubic(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 200, 400))
	resized := ResizeBicubic(img, 100, 200)
	b := resized.Bounds()
	if b.Dx() != 100 || b.Dy() != 200 {
		t.Errorf("expected 100x200, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestSaveImageFormats(t *testing.T) {
	tempDir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 50, 50))

	for _, fmtName := range []string{"JPG", "PNG", "WEBP", "AVIF"} {
		outPath := filepath.Join(tempDir, "out."+fmtName)
		if err := SaveImage(img, outPath, fmtName, 90); err != nil {
			t.Errorf("SaveImage failed for %s: %v", fmtName, err)
		}
		fi, err := os.Stat(outPath)
		if err != nil || fi.Size() == 0 {
			t.Errorf("expected non-empty file for %s", fmtName)
		}
	}
}

func TestAVIFConcurrentEncodes(t *testing.T) {
	tempDir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))

	const n = 4
	errs := make(chan error, n)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			outPath := filepath.Join(tempDir, fmt.Sprintf("concurrent_%d.avif", i))
			errs <- SaveImage(img, outPath, "AVIF", 80)
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("concurrent AVIF encode failed: %v", err)
		}
	}
}

func TestAVIFEncodesSubImageSlice(t *testing.T) {
	// A slice taken from a taller strip, like the slicer produces.
	strip := image.NewRGBA(image.Rect(0, 0, 32, 96))
	for y := 0; y < 96; y++ {
		c := color.RGBA{R: uint8(y * 2), G: 80, B: 160, A: 255}
		for x := 0; x < 32; x++ {
			strip.SetRGBA(x, y, c)
		}
	}
	slice := strip.SubImage(image.Rect(0, 32, 32, 64)).(*image.RGBA)

	view, ok := compactRGBA(slice).(*image.RGBA)
	if !ok {
		t.Fatalf("expected *image.RGBA")
	}
	if len(view.Pix) != 32*32*4 || view.Stride != 32*4 || view.Rect != image.Rect(0, 0, 32, 32) {
		t.Fatalf("slice not compacted: len=%d stride=%d rect=%v", len(view.Pix), view.Stride, view.Rect)
	}
	if view.RGBAAt(0, 0) != strip.RGBAAt(0, 32) || view.RGBAAt(31, 31) != strip.RGBAAt(31, 63) {
		t.Fatalf("compacted pixels do not match the source slice")
	}

	// Narrower sub-image: stride differs from width and must be repacked.
	narrow := strip.SubImage(image.Rect(8, 10, 24, 20)).(*image.RGBA)
	packed := compactRGBA(narrow).(*image.RGBA)
	if packed.Stride != 16*4 || len(packed.Pix) != 16*10*4 {
		t.Fatalf("narrow slice not repacked: stride=%d len=%d", packed.Stride, len(packed.Pix))
	}
	if packed.RGBAAt(0, 0) != strip.RGBAAt(8, 10) || packed.RGBAAt(15, 9) != strip.RGBAAt(23, 19) {
		t.Fatalf("repacked pixels do not match the source slice")
	}

	var buf bytes.Buffer
	if err := EncodeImage(&buf, slice, "avif", 80); err != nil {
		t.Fatalf("AVIF encode of sub-image failed: %v", err)
	}
	dec, err := avif.Decode(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if b := dec.Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("expected 32x32, got %v", b)
	}
}

// The slicer hands the JPEG encoder SubImage slices of one tall stitched
// strip, so the encoder must read each row at the parent's stride. A row's
// grey value encodes its own Y, making a misread row visible.
func TestJPEGEncodesSubImageSlice(t *testing.T) {
	strip := image.NewRGBA(image.Rect(0, 0, 32, 96))
	for y := 0; y < 96; y++ {
		v := uint8(y * 2)
		for x := 0; x < 32; x++ {
			strip.SetRGBA(x, y, color.RGBA{R: v, G: v, B: v, A: 255})
		}
	}
	slice := strip.SubImage(image.Rect(0, 32, 32, 64))

	path := filepath.Join(t.TempDir(), "slice.jpg")
	if err := SaveOpaqueJPEG(slice, path, 95); err != nil {
		t.Fatalf("encode failed: %v", err)
	}
	dec, err := OpenImageRobust(path)
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	if b := dec.Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("expected 32x32, got %v", b)
	}
	// Row 0 of the slice is row 32 of the strip: grey 64, not 0.
	if r, _, _, _ := dec.At(16, 0).RGBA(); int(r>>8) < 56 || int(r>>8) > 72 {
		t.Fatalf("wrong rows encoded: row 0 grey = %d, want ~64", r>>8)
	}
}

func TestPixelLimiterBounds(t *testing.T) {
	l := newPixelLimiter(100, 3)
	var (
		mu             sync.Mutex
		active, peak   int
		used, peakUsed int64
		wg             sync.WaitGroup
	)
	for _, px := range []int64{40, 40, 40, 10, 10, 250, 30, 60} {
		wg.Add(1)
		go func(px int64) {
			defer wg.Done()
			l.acquire(px)
			w := l.weight(px)
			mu.Lock()
			active++
			used += w
			if active > peak {
				peak = active
			}
			if used > peakUsed {
				peakUsed = used
			}
			mu.Unlock()
			time.Sleep(5 * time.Millisecond)
			mu.Lock()
			active--
			used -= w
			mu.Unlock()
			l.release(px)
		}(px)
	}
	wg.Wait()
	if peak > 3 {
		t.Errorf("more than maxActive holders at once: %d", peak)
	}
	if peakUsed > 100 {
		t.Errorf("pixel budget exceeded: %d", peakUsed)
	}
}

func TestGetConcatVOptimized(t *testing.T) {
	tempDir := t.TempDir()

	p1 := filepath.Join(tempDir, "p1.jpg")
	p2 := filepath.Join(tempDir, "p2.jpg")
	_ = createTestJpeg(p1, 200, 300)
	_ = createTestJpeg(p2, 200, 400)

	concat, err := GetConcatVOptimized([]string{p1, p2}, 200, true, 2)
	if err != nil {
		t.Fatalf("GetConcatVOptimized failed: %v", err)
	}

	b := concat.Bounds()
	if b.Dx() != 200 {
		t.Errorf("expected width 200, got %d", b.Dx())
	}
	if b.Dy() != 700 {
		t.Errorf("expected height 700 (300+400), got %d", b.Dy())
	}
}

func TestPSDDecodingScenarios(t *testing.T) {
	t.Run("PositiveLayerCount_IgnoredAlphaChannel", func(t *testing.T) {
		w, h := 10, 10
		var buf bytes.Buffer
		buf.WriteString("8BPS")
		buf.Write([]byte{0, 1})
		buf.Write(make([]byte, 6))
		_ = binary.Write(&buf, binary.BigEndian, uint16(4)) // 4 channels
		_ = binary.Write(&buf, binary.BigEndian, uint32(h))
		_ = binary.Write(&buf, binary.BigEndian, uint32(w))
		_ = binary.Write(&buf, binary.BigEndian, uint16(8)) // 8-bit
		_ = binary.Write(&buf, binary.BigEndian, uint16(3)) // RGB
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Color mode
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Image resources

		// Layer & Mask section with layerCount = +2 (positive)
		var lmBuf bytes.Buffer
		_ = binary.Write(&lmBuf, binary.BigEndian, uint32(10)) // layer info len
		_ = binary.Write(&lmBuf, binary.BigEndian, int16(2))   // layerCount = +2
		lmBuf.Write(make([]byte, 8))                           // padding
		_ = binary.Write(&buf, binary.BigEndian, uint32(lmBuf.Len()))
		buf.Write(lmBuf.Bytes())

		// Image Data (compression = 0: raw bytes)
		_ = binary.Write(&buf, binary.BigEndian, uint16(0))
		rPlane := bytes.Repeat([]byte{200}, w*h)
		gPlane := bytes.Repeat([]byte{100}, w*h)
		bPlane := bytes.Repeat([]byte{50}, w*h)
		aPlane := bytes.Repeat([]byte{0}, w*h) // User channel is all 0s
		buf.Write(rPlane)
		buf.Write(gPlane)
		buf.Write(bPlane)
		buf.Write(aPlane)

		img, err := DecodePSDComposite(&buf)
		if err != nil {
			t.Fatalf("DecodePSDComposite failed: %v", err)
		}
		rgba := img.(*image.RGBA)
		// Alpha must be 255 because layerCount >= 0
		for i := 0; i < len(rgba.Pix); i += 4 {
			if rgba.Pix[i] != 200 || rgba.Pix[i+1] != 100 || rgba.Pix[i+2] != 50 || rgba.Pix[i+3] != 255 {
				t.Fatalf("Pixel %d mismatch: got RGBA(%d,%d,%d,%d), expected (200,100,50,255)",
					i/4, rgba.Pix[i], rgba.Pix[i+1], rgba.Pix[i+2], rgba.Pix[i+3])
			}
		}
	})

	t.Run("NegativeLayerCount_RealTransparency", func(t *testing.T) {
		w, h := 5, 5
		var buf bytes.Buffer
		buf.WriteString("8BPS")
		buf.Write([]byte{0, 1})
		buf.Write(make([]byte, 6))
		_ = binary.Write(&buf, binary.BigEndian, uint16(4)) // 4 channels
		_ = binary.Write(&buf, binary.BigEndian, uint32(h))
		_ = binary.Write(&buf, binary.BigEndian, uint32(w))
		_ = binary.Write(&buf, binary.BigEndian, uint16(8)) // 8-bit
		_ = binary.Write(&buf, binary.BigEndian, uint16(3)) // RGB
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Color mode
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Image resources

		// Layer & Mask section with layerCount = -1 (negative: transparency present)
		var lmBuf bytes.Buffer
		_ = binary.Write(&lmBuf, binary.BigEndian, uint32(10))
		_ = binary.Write(&lmBuf, binary.BigEndian, int16(-1)) // layerCount = -1
		lmBuf.Write(make([]byte, 8))
		_ = binary.Write(&buf, binary.BigEndian, uint32(lmBuf.Len()))
		buf.Write(lmBuf.Bytes())

		// Image Data
		_ = binary.Write(&buf, binary.BigEndian, uint16(0))
		rPlane := bytes.Repeat([]byte{255}, w*h)
		gPlane := bytes.Repeat([]byte{255}, w*h)
		bPlane := bytes.Repeat([]byte{255}, w*h)
		aPlane := bytes.Repeat([]byte{128}, w*h) // 50% transparency
		buf.Write(rPlane)
		buf.Write(gPlane)
		buf.Write(bPlane)
		buf.Write(aPlane)

		img, err := DecodePSDComposite(&buf)
		if err != nil {
			t.Fatalf("DecodePSDComposite failed: %v", err)
		}
		rgba := img.(*image.RGBA)
		if rgba.Pix[3] != 128 {
			t.Errorf("expected alpha 128, got %d", rgba.Pix[3])
		}
	})

	t.Run("CMYKDecoding", func(t *testing.T) {
		w, h := 4, 4
		var buf bytes.Buffer
		buf.WriteString("8BPS")
		buf.Write([]byte{0, 1})
		buf.Write(make([]byte, 6))
		_ = binary.Write(&buf, binary.BigEndian, uint16(4)) // 4 channels (CMYK)
		_ = binary.Write(&buf, binary.BigEndian, uint32(h))
		_ = binary.Write(&buf, binary.BigEndian, uint32(w))
		_ = binary.Write(&buf, binary.BigEndian, uint16(8)) // 8-bit
		_ = binary.Write(&buf, binary.BigEndian, uint16(4)) // CMYK
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Color mode
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Image resources
		_ = binary.Write(&buf, binary.BigEndian, uint32(0)) // Layer and mask

		// Image Data: pure cyan (C=255, M=0, Y=0, K=0)
		_ = binary.Write(&buf, binary.BigEndian, uint16(0))
		buf.Write(bytes.Repeat([]byte{255}, w*h)) // C
		buf.Write(bytes.Repeat([]byte{0}, w*h))   // M
		buf.Write(bytes.Repeat([]byte{0}, w*h))   // Y
		buf.Write(bytes.Repeat([]byte{0}, w*h))   // K

		img, err := DecodePSDComposite(&buf)
		if err != nil {
			t.Fatalf("DecodePSDComposite failed: %v", err)
		}
		rgba := img.(*image.RGBA)
		// Pure cyan in RGB is (0, 255, 255)
		if rgba.Pix[0] != 0 || rgba.Pix[1] != 255 || rgba.Pix[2] != 255 || rgba.Pix[3] != 255 {
			t.Errorf("expected RGB (0, 255, 255, 255), got (%d, %d, %d, %d)",
				rgba.Pix[0], rgba.Pix[1], rgba.Pix[2], rgba.Pix[3])
		}
	})
}

func createTestAvif(path string, w, h int) error {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 200, G: 100, B: 50, A: 255}}, image.Point{}, draw.Src)
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return avif.Encode(f, img)
}

func TestOpenImageAndGetSizeAVIF(t *testing.T) {
	tempDir := t.TempDir()
	avifPath := filepath.Join(tempDir, "test.avif")
	if err := createTestAvif(avifPath, 320, 240); err != nil {
		t.Fatalf("failed to create test avif: %v", err)
	}

	w, h, err := GetImageSizeFast(avifPath)
	if err != nil {
		t.Fatalf("GetImageSizeFast failed on AVIF: %v", err)
	}
	if w != 320 || h != 240 {
		t.Errorf("expected 320x240, got %dx%d", w, h)
	}

	img, err := OpenImageRobust(avifPath)
	if err != nil {
		t.Fatalf("OpenImageRobust failed on AVIF: %v", err)
	}
	b := img.Bounds()
	if b.Dx() != 320 || b.Dy() != 240 {
		t.Errorf("expected bounds 320x240, got %dx%d", b.Dx(), b.Dy())
	}
}

func TestPSDValidation(t *testing.T) {
	// Test corrupted PSD with channels = 0
	var buf bytes.Buffer
	buf.WriteString("8BPS")
	buf.Write([]byte{0, 1})
	buf.Write(make([]byte, 6))
	_ = binary.Write(&buf, binary.BigEndian, uint16(0)) // 0 channels
	_ = binary.Write(&buf, binary.BigEndian, uint32(100))
	_ = binary.Write(&buf, binary.BigEndian, uint32(100))
	_ = binary.Write(&buf, binary.BigEndian, uint16(8))
	_ = binary.Write(&buf, binary.BigEndian, uint16(3))

	_, err := DecodePSDComposite(&buf)
	if err == nil {
		t.Errorf("expected error for 0 channels, got nil")
	}

	// Test corrupted PSD with channels = 1 in RGB mode
	var buf2 bytes.Buffer
	buf2.WriteString("8BPS")
	buf2.Write([]byte{0, 1})
	buf2.Write(make([]byte, 6))
	_ = binary.Write(&buf2, binary.BigEndian, uint16(1)) // only 1 channel for RGB mode
	_ = binary.Write(&buf2, binary.BigEndian, uint32(100))
	_ = binary.Write(&buf2, binary.BigEndian, uint32(100))
	_ = binary.Write(&buf2, binary.BigEndian, uint16(8))
	_ = binary.Write(&buf2, binary.BigEndian, uint16(3))

	_, err2 := DecodePSDComposite(&buf2)
	if err2 == nil {
		t.Errorf("expected error for RGB mode with 1 channel, got nil")
	}
}

func TestResizeBicubicMatchesReference(t *testing.T) {
	// Build a detailed non-uniform source image (opaque RGBA).
	srcRGBA := image.NewRGBA(image.Rect(0, 0, 120, 180))
	for y := 0; y < 180; y++ {
		for x := 0; x < 120; x++ {
			off := srcRGBA.PixOffset(x, y)
			srcRGBA.Pix[off+0] = uint8((x*2 + y) & 0xff)
			srcRGBA.Pix[off+1] = uint8((x*3 ^ y*5) & 0xff)
			srcRGBA.Pix[off+2] = uint8((255 - x*2 + y/2) & 0xff)
			srcRGBA.Pix[off+3] = 255
		}
	}

	// Also build a YCbCr version (via JPEG roundtrip) and a semi-transparent NRGBA image.
	var jpgBuf bytes.Buffer
	if err := jpeg.Encode(&jpgBuf, srcRGBA, &jpeg.Options{Quality: 92}); err != nil {
		t.Fatalf("jpeg encode failed: %v", err)
	}
	srcYCbCr, err := jpeg.Decode(bytes.NewReader(jpgBuf.Bytes()))
	if err != nil {
		t.Fatalf("jpeg decode failed: %v", err)
	}

	srcAlpha := image.NewNRGBA(image.Rect(0, 0, 90, 120))
	for y := 0; y < 120; y++ {
		for x := 0; x < 90; x++ {
			off := srcAlpha.PixOffset(x, y)
			srcAlpha.Pix[off+0] = uint8((x * 3) & 0xff)
			srcAlpha.Pix[off+1] = uint8((y * 2) & 0xff)
			srcAlpha.Pix[off+2] = 180
			srcAlpha.Pix[off+3] = uint8((x * 255) / 89)
		}
	}

	subRGBA := srcRGBA.SubImage(image.Rect(10, 15, 110, 165))

	cases := []struct {
		name string
		src  image.Image
		w, h int
	}{
		{"RGBA_Downscale2D", srcRGBA, 80, 120},
		{"RGBA_Upscale2D", srcRGBA, 160, 240},
		{"RGBA_HorizOnly", srcRGBA, 80, 180},
		{"RGBA_VertOnly", srcRGBA, 120, 120},
		{"RGBA_SameSize", srcRGBA, 120, 180},
		{"RGBA_SubImage", subRGBA, 64, 96},
		{"YCbCr_Downscale2D", srcYCbCr, 80, 120},
		{"Alpha_NRGBA_Downscale", srcAlpha, 60, 80},
		{"Alpha_NRGBA_SameSize", srcAlpha, 90, 120},
	}

	refFlatten := func(img image.Image) *image.RGBA {
		b := img.Bounds()
		dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
		draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Over)
		return dst
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ResizeBicubic(tc.src, tc.w, tc.h)
			var want *image.RGBA
			if tc.src.Bounds().Dx() == tc.w && tc.src.Bounds().Dy() == tc.h {
				want = refFlatten(tc.src)
			} else {
				want = refFlatten(imaging.Resize(tc.src, tc.w, tc.h, imaging.CatmullRom))
			}

			if got.Bounds() != want.Bounds() {
				t.Fatalf("bounds mismatch: got %v want %v", got.Bounds(), want.Bounds())
			}

			maxDiff := 0
			for i := 0; i < len(got.Pix); i++ {
				d := int(got.Pix[i]) - int(want.Pix[i])
				if d < 0 {
					d = -d
				}
				if d > maxDiff {
					maxDiff = d
				}
			}
			// Fixed-point Catmull-Rom matches float64 within <= 1 LSB (PSNR > 70 dB);
			// YCbCr->RGB chroma rounding can differ by at most 2 LSB vs imaging's scanner.
			limit := 1
			if tc.name == "YCbCr_Downscale2D" {
				limit = 2
			}
			if maxDiff > limit {
				t.Errorf("%s: max channel diff %d exceeds tolerance %d", tc.name, maxDiff, limit)
			}
		})
	}
}

func TestOpenImageRobustRejectsTruncatedJPEG(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good.jpg")
	if err := createTestJpeg(good, 160, 160); err != nil {
		t.Fatalf("createTestJpeg failed: %v", err)
	}
	data, err := os.ReadFile(good)
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	truncated := filepath.Join(dir, "truncated.jpg")
	if err := os.WriteFile(truncated, data[:len(data)/2], 0644); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if _, err := OpenImageRobust(truncated); err == nil {
		t.Fatalf("expected error decoding truncated JPEG, got nil")
	}
}


