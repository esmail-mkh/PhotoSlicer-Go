package slicing

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func TestSlicing(t *testing.T) {
	t.Run("FormatFilenamePlaceholders", func(t *testing.T) {
		pattern := "[folder]_[number]_page"
		result := FormatFilename(pattern, 5, 3, "jpg", "Chapter1", 10)
		expected := "Chapter1_005_page.jpg"
		if result != expected {
			t.Errorf("Expected %s, got %s", expected, result)
		}

		// Trailing space/dot cleanup & empty fallback
		resBlank := FormatFilename(".  ", 5, 3, "jpg", "", 10)
		if resBlank != "005.jpg" {
			t.Errorf("Expected fallback 005.jpg, got %s", resBlank)
		}
	})

	t.Run("CapSliceGapsLimitsExcessiveHeights", func(t *testing.T) {
		cuts := []int{0, 5000, 15000}
		capped := CapSliceGaps(cuts, 4000)
		expected := []int{0, 2500, 5000, 8333, 11667, 15000}
		if !reflect.DeepEqual(capped, expected) {
			t.Errorf("Expected %v, got %v", expected, capped)
		}
	})

	t.Run("CapSliceGapsWithTolerancePreservesSafeGutters", func(t *testing.T) {
		cuts := []int{0, 15164}
		capped := CapSliceGapsWithTolerance(cuts, 15000, 17250)
		expected := []int{0, 15164}
		if !reflect.DeepEqual(capped, expected) {
			t.Errorf("Expected %v, got %v", expected, capped)
		}
	})

	t.Run("FindSafeCutPoints", func(t *testing.T) {
		// Create a synthetic image with two panels separated by a white gutter
		img := image.NewRGBA(image.Rect(0, 0, 100, 300))
		// Fill panels with dark, and gutter [140, 160] with solid white
		for y := 0; y < 300; y++ {
			c := color.RGBA{R: 50, G: 50, B: 50, A: 255}
			if y >= 135 && y <= 165 {
				c = color.RGBA{R: 255, G: 255, B: 255, A: 255}
			}
			for x := 0; x < 100; x++ {
				img.Set(x, y, c)
			}
		}

		cuts := FindSafeCutPoints(img, 2)
		if len(cuts) == 0 {
			t.Fatalf("expected cut points, got none")
		}
		// The cut should fall inside or close to the white gutter [135, 165]
		foundInGutter := false
		for _, cp := range cuts {
			if cp >= 130 && cp <= 170 {
				foundInGutter = true
				break
			}
		}
		if !foundInGutter {
			t.Errorf("expected a cut point in white gutter [130, 170], got %v", cuts)
		}
	})

	t.Run("SlicerMultiArchiveBothZipAndPdf", func(t *testing.T) {
		tempOut := t.TempDir()
		img := image.NewRGBA(image.Rect(0, 0, 100, 200))
		draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 100, G: 150, B: 200, A: 255}}, image.Point{}, draw.Src)

		opts := SlicerOptions{
			SaveFormat:      "JPG",
			SlicesCount:     2,
			SaveQuality:     90,
			Mode:            "single",
			OutputBase:      tempOut,
			MaxWorkers:      2,
			IsZip:           true,
			IsPdf:           true,
			FilenamePattern: "[number]",
			FilenameDigits:  2,
		}

		resPath, err := Slicer(img, opts)
		if err != nil {
			t.Fatalf("Slicer failed: %v", err)
		}

		baseDir := filepath.Dir(resPath)
		baseStem := strings.TrimSuffix(filepath.Base(resPath), filepath.Ext(resPath))

		zipPath := filepath.Join(baseDir, baseStem+".zip")
		pdfPath := filepath.Join(baseDir, baseStem+".pdf")

		if fi, err := os.Stat(zipPath); err != nil || fi.Size() == 0 {
			t.Errorf("expected valid zip at %s", zipPath)
		}
		if fi, err := os.Stat(pdfPath); err != nil || fi.Size() == 0 {
			t.Errorf("expected valid pdf at %s", pdfPath)
		}
	})

	t.Run("SlicerSubImageNonZeroBounds", func(t *testing.T) {
		tempOut := t.TempDir()
		fullImg := image.NewRGBA(image.Rect(0, 0, 200, 300))
		draw.Draw(fullImg, fullImg.Bounds(), &image.Uniform{C: color.RGBA{R: 200, G: 100, B: 50, A: 255}}, image.Point{}, draw.Src)

		sub := fullImg.SubImage(image.Rect(20, 30, 180, 270))

		opts := SlicerOptions{
			SaveFormat:      "JPG",
			SlicesCount:     2,
			SaveQuality:     90,
			Mode:            "single",
			OutputBase:      tempOut,
			MaxWorkers:      2,
			FilenamePattern: "[number]",
			FilenameDigits:  2,
		}

		resPath, err := Slicer(sub, opts)
		if err != nil {
			t.Fatalf("Slicer failed with SubImage: %v", err)
		}

		files, err := os.ReadDir(resPath)
		if err != nil || len(files) == 0 {
			t.Fatalf("expected output slices from SubImage, got none")
		}
	})
}

func TestReserveOutputDir(t *testing.T) {
	base := filepath.Join(t.TempDir(), "Chapter 1")

	first, err := ReserveOutputDir(base)
	if err != nil {
		t.Fatalf("first reservation failed: %v", err)
	}
	if first != base {
		t.Fatalf("expected %q, got %q", base, first)
	}
	if fi, err := os.Stat(first); err != nil || !fi.IsDir() {
		t.Fatalf("reserved directory was not created: %v", err)
	}

	second, err := ReserveOutputDir(base)
	if err != nil {
		t.Fatalf("second reservation failed: %v", err)
	}
	if second != base+" (1)" {
		t.Fatalf("expected %q, got %q", base+" (1)", second)
	}

	archiveStem := filepath.Join(t.TempDir(), "Chapter 2")
	if err := os.WriteFile(archiveStem+".zip", []byte("existing"), 0644); err != nil {
		t.Fatal(err)
	}
	third, err := ReserveOutputDir(archiveStem)
	if err != nil {
		t.Fatalf("archive stem reservation failed: %v", err)
	}
	if third != archiveStem+" (1)" {
		t.Fatalf("expected to skip existing .zip stem, got %q", third)
	}
}

func TestReserveOutputDirConcurrent(t *testing.T) {
	base := filepath.Join(t.TempDir(), "Run")
	const workers = 16

	results := make(chan string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := ReserveOutputDir(base)
			if err != nil {
				t.Errorf("reservation failed: %v", err)
				return
			}
			results <- p
		}()
	}
	wg.Wait()
	close(results)

	seen := make(map[string]bool)
	for p := range results {
		if seen[p] {
			t.Errorf("duplicate reserved path: %s", p)
		}
		seen[p] = true
		if fi, err := os.Stat(p); err != nil || !fi.IsDir() {
			t.Errorf("reserved path missing on disk: %s", p)
		}
	}
	if len(seen) != workers {
		t.Errorf("expected %d unique paths, got %d", workers, len(seen))
	}
}

func tallTestImage() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 100, 4000))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: color.RGBA{R: 120, G: 60, B: 30, A: 255}}, image.Point{}, draw.Src)
	return img
}

// A stopped run must not leave a half-written folder behind, and a rerun
// must get the same output name instead of "Chapter (1)".
func TestSlicerStoppedRunLeavesNothing(t *testing.T) {
	out := t.TempDir()
	calls := 0
	var mu sync.Mutex
	opts := SlicerOptions{
		SaveFormat:    "JPG",
		SlicesCount:   4,
		SaveQuality:   90,
		Mode:          "single",
		SaveDirectory: "Chapter",
		OutputBase:    out,
		MaxWorkers:    1,
		IsPdf:         true,
		CheckState: func() error {
			mu.Lock()
			defer mu.Unlock()
			calls++
			if calls > 1 {
				return os.ErrDeadlineExceeded
			}
			return nil
		},
	}
	if _, err := Slicer(tallTestImage(), opts); err == nil {
		t.Fatal("expected the stopped run to fail")
	}
	if entries, _ := os.ReadDir(out); len(entries) != 0 {
		t.Fatalf("stopped run left output behind: %v", entries)
	}

	opts.CheckState = nil
	res, err := Slicer(tallTestImage(), opts)
	if err != nil {
		t.Fatalf("rerun failed: %v", err)
	}
	if filepath.Base(res) != "Chapter.pdf" {
		t.Fatalf("rerun should reuse the name, got %s", filepath.Base(res))
	}
}

func TestSlicerStartNumber(t *testing.T) {
	for _, start := range []int{0, 1, 5} {
		tempOut := t.TempDir()
		opts := SlicerOptions{
			SaveFormat:          "JPG",
			SlicesCount:         4,
			SaveQuality:         90,
			Mode:                "single",
			SaveDirectory:       "Chapter",
			OutputBase:          tempOut,
			MaxWorkers:          1,
			FilenamePattern:     "[number]",
			FilenameDigits:      2,
			FilenameStartNumber: start,
		}
		resPath, err := Slicer(tallTestImage(), opts)
		if err != nil {
			t.Fatalf("Slicer failed (start %d): %v", start, err)
		}
		entries, err := os.ReadDir(resPath)
		if err != nil {
			t.Fatalf("Failed to read output dir (start %d): %v", start, err)
		}
		if len(entries) == 0 {
			t.Fatalf("expected slices (start %d), got none", start)
		}
		// os.ReadDir returns entries sorted by filename, so the names must
		// form the sequence starting at the configured start number.
		for i, e := range entries {
			want := fmt.Sprintf("%02d.jpg", start+i)
			if e.Name() != want {
				t.Errorf("start %d: slice %d = %q, want %q", start, i, e.Name(), want)
			}
		}
	}
}

// genericImageWrapper hides the concrete *image.RGBA type so FindSafeCutPoints
// exercises its generic image.Image fallback path.
type genericImageWrapper struct {
	image.Image
}

func TestFindSafeCutPointsRGBAMatchesGenericPath(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 240, 2400))
	for y := 0; y < 2400; y++ {
		gutter := (y >= 760 && y <= 830) || (y >= 1560 && y <= 1640)
		for x := 0; x < 240; x++ {
			if gutter {
				img.SetRGBA(x, y, color.RGBA{R: 250, G: 250, B: 250, A: 255})
			} else {
				img.SetRGBA(x, y, color.RGBA{
					R: uint8((x*5 + y*3) & 0xff),
					G: uint8((x*7 ^ y*2) & 0xff),
					B: uint8((x + y*11) & 0xff),
					A: 255,
				})
			}
		}
	}

	gotRGBA := FindSafeCutPoints(img, 3)
	gotGeneric := FindSafeCutPoints(genericImageWrapper{img}, 3)
	if !reflect.DeepEqual(gotRGBA, gotGeneric) {
		t.Fatalf("RGBA fast path mismatch: got %v, want %v", gotRGBA, gotGeneric)
	}

	// Also verify non-zero origin SubImage matches identically.
	sub := img.SubImage(image.Rect(20, 100, 220, 2200))
	gotSubRGBA := FindSafeCutPoints(sub, 3)
	gotSubGeneric := FindSafeCutPoints(genericImageWrapper{sub}, 3)
	if !reflect.DeepEqual(gotSubRGBA, gotSubGeneric) {
		t.Fatalf("SubImage RGBA fast path mismatch: got %v, want %v", gotSubRGBA, gotSubGeneric)
	}
}

