package slicing

import (
	"fmt"
	"image"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"photoslicer/engine/archive"
	"photoslicer/engine/constants"
	"photoslicer/engine/imageio"
	"photoslicer/engine/psd"
	"photoslicer/engine/watermark"
)

type SlicerOptions struct {
	SaveFormat       string
	SlicesCount      float64
	SaveQuality      int
	Mode             string // "single" or "multi"
	CurrentDate      string
	SaveDirectory    string
	IsZip            bool
	IsPdf            bool
	IsCbz            bool
	ProgressCallback func(percent float64, curr, total int, item string)
	OutputBase       string
	MaxWorkers       int
	FilenamePattern  string
	FilenameDigits   int
	// First slice number; 0 is valid, so never normalize <= 0 to 1 here.
	FilenameStartNumber   int
	WatermarkEnabled      bool
	WatermarkPath         string
	WatermarkCount        int
	WatermarkEdge         string
	WatermarkWidthPercent int
	WatermarkMargin       int
	// Optional intro/outro banner images saved as separate first/last pages
	// resized to the composite width, without chapter watermarking.
	IntroBannerPath string
	OutroBannerPath string
	// ImageKnownOpaque lets the pipeline skip a full alpha scan after it has
	// already guaranteed an opaque composite.
	ImageKnownOpaque bool
	CheckState       func() error
}

// ReserveOutputDir atomically creates the first free output directory derived
// from original, skipping existing folders and .zip/.cbz/.pdf archives that
// share the same stem. Retrying on os.IsExist makes the claim safe even when
// concurrent runs target the same name.
func ReserveOutputDir(original string) (string, error) {
	if err := os.MkdirAll(filepath.Dir(original), 0755); err != nil {
		return "", err
	}
	for counter := 0; ; counter++ {
		candidate := original
		if counter > 0 {
			candidate = fmt.Sprintf("%s (%d)", original, counter)
		}
		if outputPathTaken(candidate) {
			continue
		}
		if err := os.Mkdir(candidate, 0755); err == nil {
			return candidate, nil
		} else if !os.IsExist(err) {
			return "", err
		}
	}
}

// DiscardFailedOutput removes what a failed or stopped run made: its reserved
// output folder and any archive it started writing. The name is then free
// again, so a rerun gets "1.pdf" instead of "1 (1).pdf".
func DiscardFailedOutput(savePath string, archives []string) {
	_ = os.RemoveAll(savePath)
	for _, p := range archives {
		_ = os.Remove(p)
	}
	archive.NotifyShellChange(filepath.Dir(savePath))
}

func outputPathTaken(stem string) bool {
	for _, p := range []string{stem, stem + ".zip", stem + ".cbz", stem + ".pdf"} {
		if _, err := os.Stat(p); err == nil || !os.IsNotExist(err) {
			return true
		}
	}
	return false
}

// Slicer segments a tall composite image into slices and packages them into folders/archives.
func Slicer(img image.Image, opts SlicerOptions) (result string, err error) {
	if opts.OutputBase == "" {
		opts.OutputBase = "./Results"
	}
	if opts.MaxWorkers <= 0 {
		opts.MaxWorkers = 4
	}
	if opts.FilenamePattern == "" {
		opts.FilenamePattern = "[number]"
	}
	if opts.FilenameDigits <= 0 {
		opts.FilenameDigits = 3
	}
	// 0 is a valid start number, so only negatives are clamped.
	if opts.FilenameStartNumber < 0 {
		opts.FilenameStartNumber = 0
	}

	folderName := opts.SaveDirectory
	if folderName == "" {
		folderName = "PhotoSlicer_Output"
	}

	var savePath string
	if opts.Mode == "single" {
		savePath = filepath.Join(opts.OutputBase, folderName)
	} else {
		savePath = filepath.Join(opts.OutputBase, opts.CurrentDate, folderName)
	}

	savePath, err = ReserveOutputDir(savePath)
	if err != nil {
		return "", err
	}
	var startedArchives []string
	defer func() {
		if err != nil {
			DiscardFailedOutput(savePath, startedArchives)
		}
	}()

	b := img.Bounds()
	imgWidth := b.Dx()
	imgHeight := b.Dy()

	rawCuts := FindSafeCutPoints(img, opts.SlicesCount)
	cutPoints := append([]int{0}, rawCuts...)

	targetMaxH := imgHeight
	if opts.SlicesCount > 0 {
		targetMaxH = int(float64(imgHeight) / opts.SlicesCount)
	}
	if targetMaxH <= 0 {
		targetMaxH = imgHeight
	}

	fmtLower := strings.ToLower(opts.SaveFormat)
	// Watermarking composites onto the opaque slice via draw.Over, so an opaque
	// composite stays opaque even when watermarking is enabled.
	useOpaqueJPEG := (fmtLower == "jpg" || fmtLower == "jpeg") &&
		(opts.ImageKnownOpaque || imageio.IsOpaqueRGBA(img))
	hardMax := constants.JpegMaxDimension
	if fmtLower == "webp" {
		hardMax = constants.WebPMaxDimension
	} else if fmtLower == "psd" {
		hardMax = 30000
	}

	if targetMaxH > hardMax {
		targetMaxH = hardMax
	}

	// Allow up to 15% tolerance above targetMaxH for safe gutters found between panels,
	// bounded by the format's hard maximum dimension limit.
	gutterToleranceH := int(float64(targetMaxH) * 1.15)
	if gutterToleranceH > hardMax {
		gutterToleranceH = hardMax
	}
	if gutterToleranceH < targetMaxH {
		gutterToleranceH = targetMaxH
	}

	cutPoints = CapSliceGapsWithTolerance(cutPoints, targetMaxH, gutterToleranceH)

	// Filter tiny slice gaps (merge micro-slices under minSliceH into previous slice if within hardMax)
	minSliceH := 500
	if targetMaxH/10 < minSliceH {
		minSliceH = targetMaxH / 10
	}
	if minSliceH < 50 {
		minSliceH = 50
	}
	if imgHeight < minSliceH {
		minSliceH = imgHeight
	}

	var filteredCuts []int
	filteredCuts = append(filteredCuts, cutPoints[0])
	for i := 1; i < len(cutPoints); i++ {
		cp := cutPoints[i]
		last := filteredCuts[len(filteredCuts)-1]
		if cp-last >= minSliceH {
			filteredCuts = append(filteredCuts, cp)
		} else if len(filteredCuts) >= 2 {
			prevPrev := filteredCuts[len(filteredCuts)-2]
			if cp-prevPrev <= hardMax {
				// Merge micro-slice into previous slice
				filteredCuts[len(filteredCuts)-1] = cp
			} else {
				// Combined height exceeds hardMax; divide span [prevPrev, cp] evenly into two slices
				mid := prevPrev + (cp-prevPrev)/2
				filteredCuts[len(filteredCuts)-1] = mid
				filteredCuts = append(filteredCuts, cp)
			}
		} else {
			filteredCuts = append(filteredCuts, cp)
		}
	}
	cutPoints = filteredCuts

	numSlices := len(cutPoints) - 1
	if numSlices <= 0 {
		numSlices = 1
		cutPoints = []int{0, imgHeight}
	}

	introBanner := strings.TrimSpace(opts.IntroBannerPath)
	outroBanner := strings.TrimSpace(opts.OutroBannerPath)
	hasIntro := introBanner != ""
	hasOutro := outroBanner != ""
	sliceOffset := 0
	if hasIntro {
		sliceOffset = 1
	}
	totalOutputs := numSlices + sliceOffset
	if hasOutro {
		totalOutputs++
	}

	if opts.ProgressCallback != nil {
		opts.ProgressCallback(0, 0, totalOutputs, "Slicing...")
	}

	type sliceTask struct {
		outputIndex int
		start       int
		end         int
		bannerPath  string
	}

	taskChan := make(chan sliceTask, totalOutputs)
	var completedCount int64
	var progressMu sync.Mutex
	var (
		errOnce  sync.Once
		firstErr error
	)
	setFirstErr := func(err error) {
		if err != nil {
			errOnce.Do(func() {
				firstErr = err
			})
		}
	}

	var workerWg sync.WaitGroup
	for w := 0; w < opts.MaxWorkers; w++ {
		workerWg.Add(1)
		go func() {
			defer workerWg.Done()
			for t := range taskChan {
				if opts.CheckState != nil {
					if err := opts.CheckState(); err != nil {
						setFirstErr(err)
						return
					}
				}

				isPsd := fmtLower == "psd"
				var sliceImg image.Image
				isBanner := t.bannerPath != ""

				if isBanner {
					rawBanner, err := imageio.OpenImageRobust(t.bannerPath)
					if err != nil {
						setFirstErr(fmt.Errorf("failed to open banner %s: %w", t.bannerPath, err))
						continue
					}
					bb := rawBanner.Bounds()
					bw, bh := bb.Dx(), bb.Dy()
					if bw <= 0 || bh <= 0 {
						setFirstErr(fmt.Errorf("invalid banner dimensions for %s", t.bannerPath))
						continue
					}
					targetH := int(math.Round((float64(imgWidth) / float64(bw)) * float64(bh)))
					if targetH < 1 {
						targetH = 1
					}
					if targetH > hardMax {
						targetH = hardMax
					}
					sliceImg = imageio.ResizeBicubic(rawBanner, imgWidth, targetH)
				} else {
					subRect := image.Rect(b.Min.X, b.Min.Y+t.start, b.Min.X+imgWidth, b.Min.Y+t.end)
					if sub, ok := img.(interface {
						SubImage(r image.Rectangle) image.Image
					}); ok {
						sliceImg = sub.SubImage(subRect)
					} else {
						rgba := image.NewRGBA(image.Rect(0, 0, imgWidth, t.end-t.start))
						for sy := t.start; sy < t.end; sy++ {
							for sx := 0; sx < imgWidth; sx++ {
								rgba.Set(sx, sy-t.start, img.At(b.Min.X+sx, b.Min.Y+sy))
							}
						}
						sliceImg = rgba
					}

					if opts.WatermarkEnabled && !isPsd && opts.WatermarkPath != "" {
						sliceImg = watermark.ApplyWatermark(
							sliceImg,
							opts.WatermarkPath,
							opts.WatermarkCount,
							opts.WatermarkEdge,
							opts.WatermarkWidthPercent,
							opts.WatermarkMargin,
						)
					}
				}

				filename := FormatFilename(
					opts.FilenamePattern,
					t.outputIndex+opts.FilenameStartNumber,
					opts.FilenameDigits,
					opts.SaveFormat,
					filepath.Base(savePath),
					totalOutputs,
				)
				destFile := filepath.Join(savePath, filename)

				var saveErr error
				if isPsd {
					wmOnPage := opts.WatermarkEnabled && !isBanner
					saveErr = psd.SavePSDLayered(
						sliceImg,
						destFile,
						wmOnPage,
						opts.WatermarkPath,
						opts.WatermarkCount,
						opts.WatermarkEdge,
						opts.WatermarkWidthPercent,
						opts.WatermarkMargin,
					)
				} else if useOpaqueJPEG || (isBanner && (fmtLower == "jpg" || fmtLower == "jpeg")) {
					saveErr = imageio.SaveOpaqueJPEG(sliceImg, destFile, opts.SaveQuality)
				} else {
					saveErr = imageio.SaveImage(sliceImg, destFile, opts.SaveFormat, opts.SaveQuality)
				}

				if saveErr != nil {
					setFirstErr(fmt.Errorf("failed to save slice %s: %w", filename, saveErr))
					continue
				}

				done := atomic.AddInt64(&completedCount, 1)
				if opts.ProgressCallback != nil {
					pct := (float64(done) / float64(totalOutputs)) * 100.0
					progressMu.Lock()
					opts.ProgressCallback(pct, int(done), totalOutputs, filename)
					progressMu.Unlock()
				}
			}
		}()
	}

	if hasIntro {
		taskChan <- sliceTask{
			outputIndex: 0,
			bannerPath:  introBanner,
		}
	}
	for i := 1; i < len(cutPoints); i++ {
		taskChan <- sliceTask{
			outputIndex: sliceOffset + i - 1,
			start:       cutPoints[i-1],
			end:         cutPoints[i],
		}
	}
	if hasOutro {
		taskChan <- sliceTask{
			outputIndex: sliceOffset + numSlices,
			bannerPath:  outroBanner,
		}
	}
	close(taskChan)
	workerWg.Wait()

	if firstErr != nil {
		return "", firstErr
	}
	if opts.CheckState != nil {
		if err := opts.CheckState(); err != nil {
			return "", err
		}
	}

	// Handle archive outputs
	finalResultPath := savePath
	baseName := filepath.Base(savePath)
	archiveCreated := false

	if opts.IsZip {
		zipPath := filepath.Join(filepath.Dir(savePath), baseName+".zip")
		files, err := archive.ListOutputFiles(savePath)
		if err != nil {
			return "", err
		}
		startedArchives = append(startedArchives, zipPath)
		if err := archive.CreateZip(zipPath, files); err != nil {
			return "", fmt.Errorf("failed to create zip archive: %w", err)
		}
		archiveCreated = true
		finalResultPath = zipPath
	}
	if opts.IsCbz {
		cbzPath := filepath.Join(filepath.Dir(savePath), baseName+".cbz")
		files, err := archive.ListOutputFiles(savePath)
		if err != nil {
			return "", err
		}
		startedArchives = append(startedArchives, cbzPath)
		if err := archive.CreateCbz(cbzPath, files); err != nil {
			return "", fmt.Errorf("failed to create cbz archive: %w", err)
		}
		archiveCreated = true
		finalResultPath = cbzPath
	}
	if opts.IsPdf {
		pdfPath := filepath.Join(filepath.Dir(savePath), baseName+".pdf")
		files, err := archive.ListOutputFiles(savePath)
		if err != nil {
			return "", err
		}
		startedArchives = append(startedArchives, pdfPath)
		if err := archive.CreatePdfFromImages(pdfPath, files); err != nil {
			return "", fmt.Errorf("failed to create pdf archive: %w", err)
		}
		archiveCreated = true
		finalResultPath = pdfPath
	}

	if archiveCreated {
		_ = os.RemoveAll(savePath)
		archive.NotifyShellChange(savePath)
		archive.NotifyShellChange(finalResultPath)
	}

	return finalResultPath, nil
}
