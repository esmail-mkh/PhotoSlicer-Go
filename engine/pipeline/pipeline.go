package pipeline

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"

	"photoslicer/engine/archive"
	"photoslicer/engine/imageio"
	"photoslicer/engine/psd"
	"photoslicer/engine/slicing"
	"photoslicer/engine/sorting"
	"photoslicer/engine/watermark"
)

type Controller struct {
	mu         sync.Mutex
	cond       *sync.Cond
	isPaused   bool
	isStopped  bool
	ctx        context.Context
	cancelFunc context.CancelFunc
}

func NewController() *Controller {
	ctx, cancel := context.WithCancel(context.Background())
	c := &Controller{
		ctx:        ctx,
		cancelFunc: cancel,
	}
	c.cond = sync.NewCond(&c.mu)
	return c
}

func (c *Controller) Pause() {
	c.mu.Lock()
	c.isPaused = true
	c.mu.Unlock()
}

func (c *Controller) Resume() {
	c.mu.Lock()
	c.isPaused = false
	c.cond.Broadcast()
	c.mu.Unlock()
}

func (c *Controller) Stop() {
	c.mu.Lock()
	c.isStopped = true
	c.cancelFunc()
	c.cond.Broadcast()
	c.mu.Unlock()
}

func (c *Controller) CheckState() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	for c.isPaused && !c.isStopped {
		c.cond.Wait()
	}

	if c.isStopped {
		return fmt.Errorf("process stopped by user")
	}
	return nil
}

type PipelineOptions struct {
	Mode                 string // "single" or "multi"
	NewWidth             int
	IsCustomWidth        bool
	SaveFormat           string
	SaveQuality          int
	SaveDirectory        string
	HeightLimit          int
	CurrentDate          string
	IsZip                bool
	IsPdf                bool
	IsCbz                bool
	IsNoStitch           bool
	ProgressCallback     func(percent float64, curr, total int, item string)
	WebpFallbackCallback func()
	OutputBase           string
	MaxWorkers           int
	AutoTuneWorkers      bool
	FilenamePattern      string
	FilenameDigits       int
	// First slice number; 0 is valid, so never normalize <= 0 to 1 here.
	FilenameStartNumber   int
	WatermarkEnabled      bool
	WatermarkPath         string
	WatermarkCount        int
	WatermarkEdge         string
	WatermarkWidthPercent int
	WatermarkMargin       int
	BannerEnabled         bool
	IntroBannerPath       string
	OutroBannerPath       string
	BannerMode            string // "separate" (default) or "stitch"
	Controller            *Controller
}

func ProcessBatchNoStitch(images []string, savePath string, opts PipelineOptions) (result string, err error) {
	savePath, err = slicing.ReserveOutputDir(savePath)
	if err != nil {
		return "", err
	}
	// 0 is a valid start number, so only negatives are clamped.
	if opts.FilenameStartNumber < 0 {
		opts.FilenameStartNumber = 0
	}
	var startedArchives []string
	defer func() {
		if err != nil {
			slicing.DiscardFailedOutput(savePath, startedArchives)
		}
	}()

	if len(images) == 0 {
		return savePath, nil
	}

	introBanner := ""
	outroBanner := ""
	if opts.BannerEnabled {
		introBanner = strings.TrimSpace(opts.IntroBannerPath)
		outroBanner = strings.TrimSpace(opts.OutroBannerPath)
	}

	// Match banner width to custom width or the chapter's first page width.
	bannerTargetW := 0
	if introBanner != "" || outroBanner != "" {
		if opts.IsCustomWidth && opts.NewWidth > 0 {
			bannerTargetW = opts.NewWidth
		} else if w, _, wErr := imageio.GetImageSizeFast(images[0]); wErr == nil && w > 0 {
			bannerTargetW = w
		}
	}

	type noStitchTask struct {
		index    int
		path     string
		isBanner bool
	}

	tasks := make([]noStitchTask, 0, len(images)+2)
	if introBanner != "" {
		tasks = append(tasks, noStitchTask{index: len(tasks), path: introBanner, isBanner: true})
	}
	for _, p := range images {
		tasks = append(tasks, noStitchTask{index: len(tasks), path: p})
	}
	if outroBanner != "" {
		tasks = append(tasks, noStitchTask{index: len(tasks), path: outroBanner, isBanner: true})
	}
	total := len(tasks)

	if opts.ProgressCallback != nil {
		opts.ProgressCallback(0, 0, total, "Processing...")
	}

	taskChan := make(chan noStitchTask, total)
	var completed int64
	var progressMu sync.Mutex

	workers := opts.MaxWorkers
	if workers <= 0 {
		workers = 4
	}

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

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range taskChan {
				if opts.Controller != nil {
					if err := opts.Controller.CheckState(); err != nil {
						setFirstErr(err)
						return
					}
				}

				img, err := imageio.OpenImageRobust(task.path)
				if err != nil {
					setFirstErr(fmt.Errorf("failed to open image %s: %w", task.path, err))
					continue
				}

				// Resize chapter pages if custom width, or banners to match chapter width.
				targetW := 0
				if task.isBanner {
					targetW = bannerTargetW
				} else if opts.IsCustomWidth && opts.NewWidth > 0 {
					targetW = opts.NewWidth
				}
				if targetW > 0 {
					wPercent := float64(targetW) / float64(img.Bounds().Dx())
					hSize := int(math.Round(float64(img.Bounds().Dy()) * wPercent))
					if hSize < 1 {
						hSize = 1
					}
					img = imageio.ResizeBicubic(img, targetW, hSize)
				}

				isPsd := strings.ToLower(opts.SaveFormat) == "psd"
				if opts.WatermarkEnabled && !task.isBanner && !isPsd && opts.WatermarkPath != "" {
					img = watermark.ApplyWatermark(
						img,
						opts.WatermarkPath,
						opts.WatermarkCount,
						opts.WatermarkEdge,
						opts.WatermarkWidthPercent,
						opts.WatermarkMargin,
					)
				}

				// task.index is 0-based; the first file uses FilenameStartNumber.
				filename := slicing.FormatFilename(
					opts.FilenamePattern,
					task.index+opts.FilenameStartNumber,
					opts.FilenameDigits,
					opts.SaveFormat,
					filepath.Base(savePath),
					total,
				)
				destFile := filepath.Join(savePath, filename)

				var saveErr error
				if isPsd {
					saveErr = psd.SavePSDLayered(
						img,
						destFile,
						opts.WatermarkEnabled && !task.isBanner,
						opts.WatermarkPath,
						opts.WatermarkCount,
						opts.WatermarkEdge,
						opts.WatermarkWidthPercent,
						opts.WatermarkMargin,
					)
				} else {
					saveErr = imageio.SaveImage(img, destFile, opts.SaveFormat, opts.SaveQuality)
				}

				if saveErr != nil {
					setFirstErr(fmt.Errorf("failed to save image %s: %w", filename, saveErr))
					continue
				}

				curr := atomic.AddInt64(&completed, 1)
				if opts.ProgressCallback != nil {
					pct := (float64(curr) / float64(total)) * 100.0
					progressMu.Lock()
					opts.ProgressCallback(pct, int(curr), total, filename)
					progressMu.Unlock()
				}
			}
		}()
	}

	for _, task := range tasks {
		taskChan <- task
	}
	close(taskChan)
	wg.Wait()

	if firstErr != nil {
		return "", firstErr
	}

	if opts.Controller != nil {
		if err := opts.Controller.CheckState(); err != nil {
			return "", err
		}
	}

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

// MergerImages executes the full image stitching/slicing or no-stitch pipeline for a folder.
func MergerImages(inputFolder string, opts PipelineOptions) (string, error) {
	if opts.Controller != nil {
		if err := opts.Controller.CheckState(); err != nil {
			return "", err
		}
	}

	images, err := sorting.GetAllImagesDirectory(inputFolder)
	if err != nil || len(images) == 0 {
		return "", fmt.Errorf("no images found in directory: %s", inputFolder)
	}

	// WebP fallback: if no-stitch mode selected with WebP output and any image exceeds WebP limit,
	// fall back to stitched mode (where slice height is capped under 16383).
	if opts.IsNoStitch && strings.ToLower(opts.SaveFormat) == "webp" {
		if imageio.AnyImageExceedsWebPLimit(images, opts.IsCustomWidth, opts.NewWidth) {
			opts.IsNoStitch = false
			if opts.WebpFallbackCallback != nil {
				opts.WebpFallbackCallback()
			}
		}
	}
	if opts.AutoTuneWorkers {
		opts.MaxWorkers = tunedWorkerCount(opts.MaxWorkers)
	}
	if strings.EqualFold(opts.SaveFormat, "avif") {
		imageio.PrewarmAVIF()
	}

	// Determine output save path
	baseFolder := opts.OutputBase
	if baseFolder == "" {
		baseFolder = "./Results"
	}

	folderName := opts.SaveDirectory
	if folderName == "" {
		folderName = filepath.Base(inputFolder)
	}

	var savePath string
	if opts.Mode == "single" {
		savePath = filepath.Join(baseFolder, folderName)
	} else {
		savePath = filepath.Join(baseFolder, opts.CurrentDate, folderName)
	}

	// PSD format cannot be embedded in PDF; fallback to JPG if PDF is requested
	if opts.IsPdf && strings.ToUpper(opts.SaveFormat) == "PSD" {
		opts.SaveFormat = "JPG"
	}

	if opts.IsNoStitch {
		return ProcessBatchNoStitch(images, savePath, opts)
	}

	// Stitched mode
	if opts.Controller != nil {
		if err := opts.Controller.CheckState(); err != nil {
			return "", err
		}
	}

	introBanner := ""
	outroBanner := ""
	bannerMode := strings.ToLower(strings.TrimSpace(opts.BannerMode))
	if bannerMode != "stitch" {
		bannerMode = "separate"
	}
	if opts.BannerEnabled {
		introBanner = strings.TrimSpace(opts.IntroBannerPath)
		outroBanner = strings.TrimSpace(opts.OutroBannerPath)
	}

	stitchImages := images
	stitchWidth := opts.NewWidth
	stitchCustomWidth := opts.IsCustomWidth
	separateIntro := introBanner
	separateOutro := outroBanner
	if bannerMode == "stitch" && (introBanner != "" || outroBanner != "") {
		// Keep stitched banners sized to the chapter's own width even when custom
		// width is off, so an oversized banner never upscales chapter pages.
		if !stitchCustomWidth || stitchWidth <= 0 {
			maxChapterW := 0
			for _, p := range images {
				if w, _, wErr := imageio.GetImageSizeFast(p); wErr == nil && w > maxChapterW {
					maxChapterW = w
				}
			}
			if maxChapterW > 0 {
				stitchWidth = maxChapterW
				stitchCustomWidth = true
			}
		}
		stitchImages = make([]string, 0, len(images)+2)
		if introBanner != "" {
			stitchImages = append(stitchImages, introBanner)
		}
		stitchImages = append(stitchImages, images...)
		if outroBanner != "" {
			stitchImages = append(stitchImages, outroBanner)
		}
		separateIntro = ""
		separateOutro = ""
	}

	result, err := imageio.GetConcatVOptimized(stitchImages, stitchWidth, stitchCustomWidth, opts.MaxWorkers)
	if err != nil || result == nil {
		return "", fmt.Errorf("failed to stitch images: %w", err)
	}

	if opts.Controller != nil {
		if err := opts.Controller.CheckState(); err != nil {
			return "", err
		}
	}

	hLimit := opts.HeightLimit
	if hLimit <= 0 {
		hLimit = 16000
	}
	slicesCount := float64(result.Bounds().Dy()) / float64(hLimit)
	if slicesCount <= 0 {
		slicesCount = 1
	}

	slicerOpts := slicing.SlicerOptions{
		SaveFormat:            opts.SaveFormat,
		SlicesCount:           slicesCount,
		SaveQuality:           opts.SaveQuality,
		Mode:                  "single",
		CurrentDate:           opts.CurrentDate,
		SaveDirectory:         filepath.Base(savePath),
		IsZip:                 opts.IsZip,
		IsPdf:                 opts.IsPdf,
		IsCbz:                 opts.IsCbz,
		ProgressCallback:      opts.ProgressCallback,
		OutputBase:            filepath.Dir(savePath),
		MaxWorkers:            opts.MaxWorkers,
		FilenamePattern:       opts.FilenamePattern,
		FilenameDigits:        opts.FilenameDigits,
		FilenameStartNumber:   opts.FilenameStartNumber,
		WatermarkEnabled:      opts.WatermarkEnabled,
		WatermarkPath:         opts.WatermarkPath,
		WatermarkCount:        opts.WatermarkCount,
		WatermarkEdge:         opts.WatermarkEdge,
		WatermarkWidthPercent: opts.WatermarkWidthPercent,
		WatermarkMargin:       opts.WatermarkMargin,
		IntroBannerPath:       separateIntro,
		OutroBannerPath:       separateOutro,
		ImageKnownOpaque:      true,
		CheckState: func() error {
			if opts.Controller != nil {
				return opts.Controller.CheckState()
			}
			return nil
		},
	}

	return slicing.Slicer(result, slicerOpts)
}

// tunedWorkerCount compensates for the resize library's own per-image
// parallelism. Four outer workers underutilize this class of CPU because the
// work queue can drain while each resize is switching between its internal
// horizontal/vertical passes. The output, ordering, and algorithms are
// unchanged; only the number of independent in-flight image tasks is tuned.
func tunedWorkerCount(configured int) int {
	if configured <= 0 {
		configured = 4
	}
	if configured == 4 {
		procs := runtime.GOMAXPROCS(0)
		if procs >= 8 {
			if procs > 12 {
				return 12
			}
			return procs
		}
	}
	return configured
}
