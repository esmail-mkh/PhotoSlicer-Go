// Command photoslicer is the headless entry point of PhotoSlicer.
//
// It drives the same engine the desktop app uses (stitching, content-aware
// slicing, resizing, watermarking and ZIP/PDF/CBZ packaging) without Wails,
// a WebView or an X server, so it can run on a server over SSH or in a
// container.
//
//	go run ./cmd/photoslicer -in ./chapter-01 -out ./Results
//	go run ./cmd/photoslicer -in ./series -out ./Results -format webp -cbz
package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"photoslicer/engine/archive"
	"photoslicer/engine/constants"
	"photoslicer/engine/pipeline"
	"photoslicer/engine/sorting"
)

type options struct {
	input      string
	outputBase string
	width      int
	noResize   bool
	format     string
	quality    int
	height     int
	isZip      bool
	isPdf      bool
	isCbz      bool
	noStitch   bool
	workers    int
	pattern    string
	digits     int
	start      int
	wmPath     string
	wmCount    int
	wmEdge     string
	wmMargin   int
	batch      bool
	single     bool
	listOnly   bool
	quiet      bool
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "photoslicer: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	var o options
	fs := flag.NewFlagSet("photoslicer", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	fs.Usage = func() { usage(fs) }

	fs.StringVar(&o.input, "in", "", "input folder, or a .zip/.cbz/.pdf file (required)")
	fs.StringVar(&o.outputBase, "out", "./Results", "output base directory")
	fs.IntVar(&o.width, "width", constants.DefaultWidth, "output width in pixels")
	fs.BoolVar(&o.noResize, "no-resize", false, "keep the original image width")
	fs.StringVar(&o.format, "format", "jpg", "output format: jpg, png, webp or psd")
	fs.IntVar(&o.quality, "quality", constants.DefaultQuality, "output quality (1-100)")
	fs.IntVar(&o.height, "height", constants.DefaultHeight, "maximum slice height in pixels")
	fs.BoolVar(&o.isZip, "zip", false, "also write a ZIP archive of the output")
	fs.BoolVar(&o.isPdf, "pdf", false, "also write a PDF document of the output")
	fs.BoolVar(&o.isCbz, "cbz", false, "also write a CBZ archive of the output")
	fs.BoolVar(&o.noStitch, "no-stitch", false, "process each image on its own instead of stitching first")
	fs.IntVar(&o.workers, "workers", 0, "number of parallel workers (0 = let the engine choose)")
	fs.StringVar(&o.pattern, "pattern", "[number]", "output filename pattern: [number] [folder] [date] [total]")
	fs.IntVar(&o.digits, "digits", 3, "zero-padding of the slice number (1-6)")
	fs.IntVar(&o.start, "start", 1, "first slice number")
	fs.StringVar(&o.wmPath, "watermark", "", "watermark PNG path (enables the watermark)")
	fs.IntVar(&o.wmCount, "wm-count", 1, "watermark instances per slice (1-10)")
	fs.StringVar(&o.wmEdge, "wm-edge", "left", "watermark edge: left or right")
	fs.IntVar(&o.wmMargin, "wm-margin", 0, "watermark distance from the edge in pixels")
	fs.BoolVar(&o.batch, "batch", false, "treat the input folder's subfolders as chapters")
	fs.BoolVar(&o.single, "single", false, "treat the input folder as one chapter")
	fs.BoolVar(&o.listOnly, "list", false, "print the chapters that would be processed and exit")
	fs.BoolVar(&o.quiet, "quiet", false, "print errors only")
	version := fs.Bool("version", false, "print the version and exit")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if *version {
		fmt.Println(constants.Version)
		return nil
	}
	if o.input == "" {
		fs.Usage()
		return fmt.Errorf("missing -in")
	}
	if o.batch && o.single {
		return fmt.Errorf("-batch and -single are mutually exclusive")
	}
	if err := validate(&o); err != nil {
		return err
	}

	controller := pipeline.NewController()
	stop := watchSignals(controller)
	defer stop()

	// A single archive/PDF file, or a folder of images, is one chapter.
	// A folder of folders (or archives) is a whole series.
	chapters, batchMode, err := resolveChapters(&o, controller)
	if err != nil {
		return err
	}
	defer archive.CleanupAllTempDirs()
	if len(chapters) == 0 {
		return fmt.Errorf("no images found in %s", o.input)
	}

	if o.listOnly {
		for _, c := range chapters {
			fmt.Println(c.path)
		}
		return nil
	}

	runDate := time.Now().Format("2006-01-02 15-04-05")
	mode := "single"
	if batchMode {
		mode = "multi"
	}

	progress := newProgressPrinter(o.quiet)
	failed := 0
	var firstErr error
	for i, ch := range chapters {
		if err := controller.CheckState(); err != nil {
			progress.close()
			return err
		}
		if batchMode {
			progress.status(fmt.Sprintf("[%d/%d] %s", i+1, len(chapters), filepath.Base(ch.path)))
		} else {
			progress.status(filepath.Base(ch.path))
		}

		opts := pipeline.PipelineOptions{
			Mode:                  mode,
			NewWidth:              o.width,
			IsCustomWidth:         !o.noResize,
			SaveFormat:            o.format,
			SaveQuality:           o.quality,
			SaveDirectory:         filepath.Base(ch.path),
			HeightLimit:           o.height,
			CurrentDate:           runDate,
			IsZip:                 o.isZip,
			IsPdf:                 o.isPdf,
			IsCbz:                 o.isCbz,
			IsNoStitch:            o.noStitch,
			OutputBase:            o.outputBase,
			MaxWorkers:            o.workers,
			AutoTuneWorkers:       true,
			FilenamePattern:       o.pattern,
			FilenameDigits:        o.digits,
			FilenameStartNumber:   o.start,
			WatermarkEnabled:      o.wmPath != "",
			WatermarkPath:         o.wmPath,
			WatermarkCount:        o.wmCount,
			WatermarkEdge:         o.wmEdge,
			WatermarkMargin:       o.wmMargin,
			Controller:            controller,
			ProgressCallback:      progress.update,
			WebpFallbackCallback:  func() { progress.note("webp: falling back to stitched mode (image too tall for WebP)") },
		}

		resPath, err := pipeline.MergerImages(ch.path, opts)
		progress.closeLine()
		if err != nil {
			if controller.CheckState() != nil {
				return err
			}
			failed++
			if firstErr == nil {
				firstErr = err
			}
			fmt.Fprintf(os.Stderr, "photoslicer: %s: %v\n", filepath.Base(ch.path), err)
			continue
		}
		if !o.quiet {
			fmt.Printf("done: %s\n", resPath)
		}
	}

	if failed > 0 {
		return fmt.Errorf("%d of %d chapters failed (first: %v)", failed, len(chapters), firstErr)
	}
	return nil
}

func validate(o *options) error {
	switch strings.ToLower(o.format) {
	case "jpg", "jpeg", "png", "webp", "psd":
	default:
		return fmt.Errorf("unsupported -format %q (use jpg, png, webp or psd)", o.format)
	}
	if o.quality < 1 || o.quality > 100 {
		return fmt.Errorf("-quality must be between 1 and 100")
	}
	if o.height < 100 {
		return fmt.Errorf("-height must be at least 100")
	}
	if o.noResize {
		o.width = 0
	} else if o.width < 100 {
		return fmt.Errorf("-width must be at least 100")
	}
	if o.digits < 1 || o.digits > 6 {
		return fmt.Errorf("-digits must be between 1 and 6")
	}
	if o.start < 0 {
		return fmt.Errorf("-start must be zero or more")
	}
	if o.wmCount < 1 || o.wmCount > 10 {
		return fmt.Errorf("-wm-count must be between 1 and 10")
	}
	switch strings.ToLower(o.wmEdge) {
	case "left", "right":
	default:
		return fmt.Errorf("-wm-edge must be left or right")
	}
	if o.wmMargin < 0 || o.wmMargin > 200 {
		return fmt.Errorf("-wm-margin must be between 0 and 200")
	}
	if o.wmPath != "" {
		if fi, err := os.Stat(o.wmPath); err != nil || fi.IsDir() {
			return fmt.Errorf("watermark image not found: %s", o.wmPath)
		}
	}
	o.format = strings.ToLower(o.format)
	o.wmEdge = strings.ToLower(o.wmEdge)
	return nil
}

type chapter struct {
	path string
}

// resolveChapters turns -in into the list of folders the pipeline will read.
// An archive or PDF file is extracted once; a folder of images is one chapter;
// anything else is treated as a series of subfolders, unless -single says
// otherwise.
func resolveChapters(o *options, controller *pipeline.Controller) ([]chapter, bool, error) {
	info, err := os.Stat(o.input)
	if err != nil {
		return nil, false, fmt.Errorf("cannot read input: %w", err)
	}
	checkState := controller.CheckState

	if !info.IsDir() {
		ext := strings.ToLower(filepath.Ext(o.input))
		if ext != ".zip" && ext != ".cbz" && ext != ".pdf" {
			return nil, false, fmt.Errorf("%s is not a folder or a .zip/.cbz/.pdf file", o.input)
		}
		if o.batch {
			return nil, false, fmt.Errorf("-batch needs a folder, not a single archive")
		}
		tempRoot, err := os.MkdirTemp("", "photoslicer_extract_")
		if err != nil {
			return nil, false, err
		}
		archive.RegisterTempDir(tempRoot)
		extracted, err := archive.ExtractInputFile(o.input, tempRoot, checkState)
		if err != nil {
			return nil, false, err
		}
		return []chapter{{path: extracted}}, false, nil
	}

	if !o.batch {
		if images, _ := sorting.GetAllImagesDirectory(o.input); len(images) > 0 {
			return []chapter{{path: o.input}}, false, nil
		}
		if o.single {
			return nil, false, fmt.Errorf("no images found in %s", o.input)
		}
	}

	dirs, failures, err := archive.ScanBatchDir(o.input, checkState)
	if err != nil {
		return nil, false, err
	}
	for _, f := range failures {
		fmt.Fprintf(os.Stderr, "photoslicer: skipping %v\n", f)
	}

	chapters := make([]chapter, 0, len(dirs))
	for _, dir := range dirs {
		if images, _ := sorting.GetAllImagesDirectory(dir); len(images) > 0 {
			chapters = append(chapters, chapter{path: dir})
		}
	}
	return chapters, true, nil
}

// watchSignals stops the engine cleanly on Ctrl-C or SIGTERM.
func watchSignals(controller *pipeline.Controller) func() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
	done := make(chan struct{})
	go func() {
		select {
		case <-ch:
			controller.Stop()
		case <-done:
		}
	}()
	return func() {
		signal.Stop(ch)
		close(done)
	}
}

// progressPrinter draws one updating line on stderr. Percentages are printed
// only when the integer value changes, so very chatty engines stay readable.
type progressPrinter struct {
	mu      sync.Mutex
	quiet   bool
	lastPct int
	drawn   bool
}

func newProgressPrinter(quiet bool) *progressPrinter {
	return &progressPrinter{quiet: quiet, lastPct: -1}
}

func (p *progressPrinter) update(percent float64, curr, total int, item string) {
	if p.quiet {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	pct := int(percent)
	if pct == p.lastPct {
		return
	}
	p.lastPct = pct
	line := fmt.Sprintf("\r%3d%%", pct)
	if total > 0 {
		line += fmt.Sprintf("  %d/%d", curr, total)
	}
	if item != "" {
		line += "  " + item
	}
	fmt.Fprint(os.Stderr, line)
	p.drawn = true
}

func (p *progressPrinter) status(text string) {
	if p.quiet {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closeLineLocked()
	fmt.Fprintf(os.Stderr, "%s\n", text)
	p.lastPct = -1
}

// note prints a message above the progress line.
func (p *progressPrinter) note(text string) {
	if p.quiet {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closeLineLocked()
	fmt.Fprintf(os.Stderr, "%s\n", text)
	p.lastPct = -1
}

func (p *progressPrinter) closeLine() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.closeLineLocked()
}

func (p *progressPrinter) closeLineLocked() {
	if p.drawn {
		fmt.Fprint(os.Stderr, "\n")
		p.drawn = false
	}
}

func (p *progressPrinter) close() { p.closeLine() }

func usage(fs *flag.FlagSet) {
	fmt.Fprintf(fs.Output(), `PhotoSlicer %s - headless stitcher/slicer

Usage:
  photoslicer -in <folder|file> [-out <dir>] [options]

Examples:
  photoslicer -in ./chapter-01 -out ./Results
  photoslicer -in ./chapter-01 -format webp -width 900 -cbz
  photoslicer -in ./chapter-01.pdf -out ./Results -pdf
  photoslicer -in ./series -out ./Results -batch -format jpg -zip
  photoslicer -in ./series -list          # show what would be processed

Options:
`, constants.Version)
	fs.PrintDefaults()
}
