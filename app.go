package main

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"photoslicer/engine/archive"
	"photoslicer/engine/constants"
	"photoslicer/engine/enhancer"
	"photoslicer/engine/pipeline"
	"photoslicer/engine/queue"
	"photoslicer/engine/sorting"
	"photoslicer/engine/updater"

	"github.com/atotto/clipboard"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

var translations = map[string]map[string]string{
	"en": {
		"ready":                  "Ready to Slice",
		"app_window_title":       "PhotoSlicer v" + constants.Version,
		"paused":                 "Paused...",
		"resuming":               "Resuming...",
		"idle_done":              "Done! Idle.",
		"error_folder":           "Please select a directory first.",
		"error_no_images":        "No images or subfolders found.",
		"error_valid_dir":        "Select Valid Directory!",
		"preparing":              "Preparing: %s...",
		"processing_single":      "Processing single folder...",
		"processing_multi":       "Processing %s - %d/%d...",
		"enhancer_missing":       "Enhancer not found! Ensure 'realesrgan-ncnn-vulkan.exe' is in the 'up-model' folder.",
		"enhancing_load":         "Loading %d images to AI...",
		"enhancing_run":          "Enhancing %d images...",
		"enhancing_fast_run":     "Enhancing %d images (CPU, 2x)...",
		"enhancing_done":         "Enhancement complete.",
		"enhancing_fail":         "Enhancement failed or skipped.",
		"error_pre_process":      "Error during image pre-processing: %s",
		"error_batch":            "Error during batch enhancement: %s",
		"skip_folder":            "Skipping %s (enhancement failed).",
		"no_images_process":      "No images found to process.",
		"no_subfolders":          "No subfolders with images found!",
		"archive_read_fail":      "Could not read %s: %s",
		"open_folder_err":        "Could not open folder: %s",
		"path_not_exist":         "Folder path does not exist.",
		"stopping":               "Stopping...",
		"stopped":                "Stopped by user.",
		"webp_nostitch_fallback": "An image is larger than WebP's limit — stitching normally instead.",
		"error_invalid_input":    "Please enter valid numbers for width, height, and quality.",
		"error_watermark_path":   "Please select a valid PNG watermark image.",
		"error_banner_empty":     "Please select at least an intro or outro banner image.",
		"error_banner_path":      "Selected banner image file was not found.",
		"error_unexpected":       "An unexpected error occurred: %s",
		"status_enhancing":       "AI Enhancing...",
		"status_denoising":       "Denoising...",
		"status_slicing":         "Slicing...",
		"status_stitching":       "Stitching...",
		"status_processing":      "Processing...",
		"queue_done":             "Queue finished: %d of %d jobs completed.",
	},
	"fa": {
		"ready":                  "آماده برای شروع",
		"app_window_title":       "فوتو اسلایسر - نسخه " + constants.Version,
		"paused":                 "توقف...",
		"resuming":               "در حال ادامه...",
		"idle_done":              "تمام شد! آماده.",
		"error_folder":           "لطفا ابتدا یک پوشه انتخاب کنید.",
		"error_no_images":        "هیچ تصویر یا زیرپوشه‌ای یافت نشد.",
		"error_valid_dir":        "پوشه معتبر انتخاب کنید!",
		"preparing":              "آماده‌سازی: %s...",
		"processing_single":      "پردازش پوشه تکی...",
		"processing_multi":       "پردازش %s - %d/%d...",
		"enhancer_missing":       "فایل هوش مصنوعی یافت نشد! مطمئن شوید 'realesrgan-ncnn-vulkan.exe' در پوشه 'up-model' است.",
		"enhancing_load":         "بارگذاری %d تصویر در هوش مصنوعی...",
		"enhancing_run":          "افزایش کیفیت %d تصویر...",
		"enhancing_fast_run":     "افزایش کیفیت %d تصویر (پردازنده، ۲ برابر)...",
		"enhancing_done":         "افزایش کیفیت تکمیل شد.",
		"enhancing_fail":         "افزایش کیفیت شکست خورد.",
		"error_pre_process":      "خطا در پیش‌پردازش تصاویر: %s",
		"error_batch":            "خطا در افزایش کیفیت گروهی: %s",
		"skip_folder":            "رد کردن %s (خطا در AI).",
		"no_images_process":      "تصویری برای پردازش یافت نشد.",
		"no_subfolders":          "هیچ زیرپوشه‌ای یافت نشد!",
		"archive_read_fail":      "خواندن %s ممکن نشد: %s",
		"open_folder_err":        "خطا در باز کردن پوشه: %s",
		"path_not_exist":         "مسیر پوشه وجود ندارد.",
		"stopping":               "در حال توقف...",
		"stopped":                "توسط کاربر متوقف شد.",
		"webp_nostitch_fallback": "یک تصویر بزرگ‌تر از حد مجاز WebP است؛ به‌جای حالت بدون چسباندن، به‌صورت عادی چسبانده می‌شود.",
		"error_invalid_input":    "لطفاً برای عرض، ارتفاع و کیفیت عددهای معتبر وارد کنید.",
		"error_watermark_path":   "لطفاً یک تصویر واترمارک PNG معتبر انتخاب کنید.",
		"error_banner_empty":     "لطفاً حداقل یک تصویر بنر ابتدا یا انتها انتخاب کنید.",
		"error_banner_path":      "فایل تصویر بنر انتخاب‌شده پیدا نشد.",
		"error_unexpected":       "خطای غیرمنتظره‌ای رخ داد: %s",
		"status_enhancing":       "افزایش کیفیت...",
		"status_denoising":       "نویزگیری...",
		"status_slicing":         "برش...",
		"status_stitching":       "چسباندن...",
		"status_processing":      "در حال پردازش...",
		"queue_done":             "صف تمام شد: %d از %d کار انجام شد.",
	},
}

func getMsg(key, lang string, args ...interface{}) string {
	dict, ok := translations[lang]
	if !ok {
		dict = translations["en"]
	}
	msg, ok := dict[key]
	if !ok {
		msg = key
	}
	if len(args) > 0 {
		return fmt.Sprintf(msg, args...)
	}
	return msg
}

func formatDuration(seconds float64) string {
	s := int(math.Round(seconds))
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	minutes := s / 60
	remSec := s % 60
	if minutes < 60 {
		return fmt.Sprintf("%dm %02ds", minutes, remSec)
	}
	hours := minutes / 60
	remMin := minutes % 60
	return fmt.Sprintf("%dh %02dm", hours, remMin)
}

func calculateEta(startTime time.Time, currentPercent float64) string {
	if currentPercent <= 0 || currentPercent >= 100 {
		return ""
	}
	elapsed := time.Since(startTime).Seconds()
	totalEst := elapsed / (currentPercent / 100.0)
	rem := totalEst - elapsed
	return formatDuration(rem)
}

type App struct {
	ctx                  context.Context
	settingsMu           sync.Mutex
	settings             map[string]interface{}
	settingsPathOverride string
	stateMu              sync.RWMutex
	controller           *pipeline.Controller
	isBusy               int32
	startTime            time.Time
	lastOutput           string
	jsSink               func(js string) // tests capture the scripts sent to the page here
	windowShown          int32           // set once the window has been revealed
	windowCloaked        int32           // set when DWM cloaking pre-renders the window off-screen
	jobsMu               sync.Mutex
	jobs                 *queue.Queue
	queueActive          int32
	queueAbort           int32
}

func (a *App) getSettingsFilePath() string {
	if a.settingsPathOverride != "" {
		return a.settingsPathOverride
	}
	return constants.GetSettingsFile()
}

func (a *App) getSettingsBakFilePath() string {
	return a.getSettingsFilePath() + ".bak"
}

func hasValidPresets(m map[string]interface{}) bool {
	if m == nil {
		return false
	}
	presets, ok := m["presets"].([]interface{})
	if !ok || len(presets) == 0 {
		return false
	}
	for _, p := range presets {
		if pMap, ok := p.(map[string]interface{}); ok {
			if _, hasName := pMap["name"]; hasName {
				return true
			}
		}
	}
	return false
}

func (a *App) getController() *pipeline.Controller {
	a.stateMu.RLock()
	defer a.stateMu.RUnlock()
	return a.controller
}

func (a *App) setController(c *pipeline.Controller) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	a.controller = c
}

func (a *App) getLastOutput() string {
	a.stateMu.RLock()
	defer a.stateMu.RUnlock()
	return a.lastOutput
}

func (a *App) setLastOutput(out string) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	a.lastOutput = out
}

func (a *App) getStartTime() time.Time {
	a.stateMu.RLock()
	defer a.stateMu.RUnlock()
	return a.startTime
}

func (a *App) setStartTime(t time.Time) {
	a.stateMu.Lock()
	defer a.stateMu.Unlock()
	a.startTime = t
}

func NewApp() *App {
	return &App{
		settings: make(map[string]interface{}),
	}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	a.fitWindowToScreen(ctx)
	a.UpdateWindowShape()
	// On Windows, cloak the window via DWM and mark it WS_VISIBLE so WebView2
	// composites the initial frame off-screen instead of flashing black on show.
	if cloakWindowForPreRender() {
		atomic.StoreInt32(&a.windowCloaked, 1)
	}
	// The window stays hidden/cloaked until the frontend has applied the saved
	// settings and WebView2 has committed its first GPU frame (see ShowWindow).
	// Reveal it regardless if that never happens.
	time.AfterFunc(startupShowDeadline, func() { a.revealWindow(false) })
	wailsRuntime.WindowExecJS(ctx, fmt.Sprintf("window.__APP_VERSION__ = '%s'; if (typeof applyAppVersion === 'function') applyAppVersion('%s');", constants.Version, constants.Version))
	// File drops are registered by the frontend (setupDragAndDrop in script.js):
	// Wails only resolves dropped file paths on Windows once the JS runtime's
	// OnFileDrop has installed its drag listeners, which Go's OnFileDrop does not.
}

// startupShowDeadline is how long the hidden window may wait for the frontend
// before it is shown anyway.
const startupShowDeadline = 5 * time.Second

// fitWindowToScreen resizes the window for the monitor it is on. The window is
// created hidden (see main.go), so this never shows as a jump.
func (a *App) fitWindowToScreen(ctx context.Context) {
	screens, _ := wailsRuntime.ScreenGetAll(ctx)
	screen, ok := pickScreen(screens)
	if !ok {
		return
	}
	layout := windowLayoutFor(screen.Size.Width, screen.Size.Height)
	if layout == baseWindowLayout {
		return
	}
	wailsRuntime.WindowSetMinSize(ctx, layout.MinWidth, layout.MinHeight)
	wailsRuntime.WindowSetSize(ctx, layout.Width, layout.Height)
	wailsRuntime.WindowCenter(ctx)
}

// GetAppVersion returns the current application version string.
func (a *App) GetAppVersion() string {
	return constants.Version
}

func (a *App) defaultSettings() map[string]interface{} {
	initialEngine, gpuInfo := enhancer.GetOptimalEnhanceEngine()
	return map[string]interface{}{
		"custom_width_checked":  true,
		"width":                 800,
		"height_limit":          16000,
		"save_quality":          95,
		"save_format":           "JPG",
		"zip_checked":           false,
		"pdf_checked":           false,
		"cbz_checked":           false,
		"enhance_checked":       false,
		"enhance_engine":        initialEngine,
		"gpu_detected":          gpuInfo.Name != "",
		"detected_gpu":          gpuInfo.Name,
		"detected_vram_mb":      gpuInfo.DedicatedVRAMMB,
		"no_stitch_checked":     false,
		"selected_tab":          "process",
		"theme":                 "blue",
		"language":              "fa",
		"save_location":         "",
		"save_next_to_source":   false,
		"play_sound":            true,
		"show_notification":     true,
		"thread_count":          4,
		"output_suffix":         " [Stitched]",
		"filename_pattern":      "[number]",
		"filename_digits":       3,
		"filename_start_number": 1,
		"custom_theme_color":    "",
		"watermark_enabled":     false,
		"watermark_path":        "",
		"watermark_count":       1,
		"watermark_edge":        "right",
		"watermark_margin":      0,
		"banner_enabled":        false,
		"intro_banner_path":     "",
		"outro_banner_path":     "",
		"banner_mode":           "separate",
		"presets":               []interface{}{},
		"default_preset":        nil,
	}
}

func (a *App) loadSettings() map[string]interface{} {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()

	defaults := a.defaultSettings()
	filePath := a.getSettingsFilePath()
	bakPath := a.getSettingsBakFilePath()

	readJSONMap := func(p string) (map[string]interface{}, error) {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, err
		}
		var m map[string]interface{}
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, err
		}
		if m == nil {
			return nil, fmt.Errorf("settings must be a JSON object")
		}
		return m, nil
	}

	loaded, errPrimary := readJSONMap(filePath)
	bakLoaded, errBak := readJSONMap(bakPath)

	restoredFromBak := false

	if errPrimary != nil {
		// Primary is missing or corrupted: recover from backup if available
		if errBak == nil && bakLoaded != nil {
			loaded = bakLoaded
			restoredFromBak = true
		} else {
			loaded = defaults
		}
	} else {
		// Primary exists. Check if primary had presets wiped/empty while backup has valid presets
		if !hasValidPresets(loaded) && hasValidPresets(bakLoaded) {
			loaded["presets"] = bakLoaded["presets"]
			if defP, ok := bakLoaded["default_preset"]; ok && defP != nil {
				loaded["default_preset"] = defP
			}
			if val, ok := bakLoaded["custom_theme_color"].(string); ok && val != "" {
				cur, _ := loaded["custom_theme_color"].(string)
				if cur == "" {
					loaded["custom_theme_color"] = val
				}
			}
			if val, ok := bakLoaded["theme"].(string); ok && val != "" {
				cur, _ := loaded["theme"].(string)
				if cur == "" || cur == "blue" {
					loaded["theme"] = val
				}
			}
			if val, ok := bakLoaded["watermark_path"].(string); ok && val != "" {
				cur, _ := loaded["watermark_path"].(string)
				if cur == "" {
					loaded["watermark_path"] = val
					if wmEnabled, ok := bakLoaded["watermark_enabled"].(bool); ok {
						loaded["watermark_enabled"] = wmEnabled
					}
					if wmEdge, ok := bakLoaded["watermark_edge"].(string); ok {
						loaded["watermark_edge"] = wmEdge
					}
				}
			}
			restoredFromBak = true
		}
	}

	for k, v := range defaults {
		if _, exists := loaded[k]; !exists {
			loaded[k] = v
		}
	}

	sanitized := sanitizeSettingsPresets(loaded)

	// Heal primary settings file on disk if restored from backup or sanitized
	if restoredFromBak || sanitized {
		dir := filepath.Dir(filePath)
		_ = os.MkdirAll(dir, 0755)
		bytes, err := json.MarshalIndent(loaded, "", "    ")
		if err == nil {
			tmpFile := fmt.Sprintf("%s.%d.tmp", filePath, time.Now().UnixNano())
			if err := os.WriteFile(tmpFile, bytes, 0644); err == nil {
				_ = os.Rename(tmpFile, filePath)
			}
		}
	}

	// Create backup if primary has valid presets and backup does not exist yet
	if hasValidPresets(loaded) && errBak != nil {
		dir := filepath.Dir(bakPath)
		_ = os.MkdirAll(dir, 0755)
		bytes, err := json.MarshalIndent(loaded, "", "    ")
		if err == nil {
			tmpBak := fmt.Sprintf("%s.%d.tmp", bakPath, time.Now().UnixNano())
			if err := os.WriteFile(tmpBak, bytes, 0644); err == nil {
				_ = os.Rename(tmpBak, bakPath)
			}
		}
	}

	a.settings = loaded
	return cloneSettingsValue(a.settings).(map[string]interface{})
}

// Copy nested JSON values so callers never share mutable settings state.
func cloneSettingsValue(value interface{}) interface{} {
	switch v := value.(type) {
	case map[string]interface{}:
		copy := make(map[string]interface{}, len(v))
		for key, item := range v {
			copy[key] = cloneSettingsValue(item)
		}
		return copy
	case []interface{}:
		copy := make([]interface{}, len(v))
		for i, item := range v {
			copy[i] = cloneSettingsValue(item)
		}
		return copy
	default:
		return value
	}
}

func (a *App) saveSettingsToDisk(settings map[string]interface{}) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	settings = cloneSettingsValue(settings).(map[string]interface{})

	filePath := a.getSettingsFilePath()
	bakPath := a.getSettingsBakFilePath()
	dir := filepath.Dir(filePath)
	_ = os.MkdirAll(dir, 0755)

	// Retain presets if not provided or empty when existing has valid presets
	if pNew, ok := settings["presets"]; !ok || !hasValidPresets(map[string]interface{}{"presets": pNew}) {
		if existing, ok := a.settings["presets"]; ok && hasValidPresets(map[string]interface{}{"presets": existing}) {
			settings["presets"] = existing
		}
	}

	for k, v := range settings {
		a.settings[k] = v
	}

	bytes, err := json.MarshalIndent(a.settings, "", "    ")
	if err != nil {
		return
	}
	tmpFile := fmt.Sprintf("%s.%d.tmp", filePath, time.Now().UnixNano())
	if err := os.WriteFile(tmpFile, bytes, 0644); err != nil {
		return
	}
	_ = os.Rename(tmpFile, filePath)

	// Update .bak ONLY IF current settings contain valid presets.
	// Never overwrite a good backup with empty/wiped presets!
	if hasValidPresets(a.settings) {
		tmpBak := fmt.Sprintf("%s.%d.tmp", bakPath, time.Now().UnixNano())
		if err := os.WriteFile(tmpBak, bytes, 0644); err == nil {
			_ = os.Rename(tmpBak, bakPath)
		}
	}
}

func (a *App) execJS(js string) {
	if a.jsSink != nil {
		a.jsSink(js)
		return
	}
	if a.ctx != nil {
		wailsRuntime.WindowExecJS(a.ctx, js)
	}
}

func (a *App) changeProgress(percent float64) {
	pct := fmt.Sprintf("%.1f", percent)
	a.execJS(fmt.Sprintf(`
		if (typeof setProgress === 'function') setProgress(%s);
		if (typeof updateQueueProgress === 'function') updateQueueProgress(%s);
	`, pct, pct))
}

func (a *App) changeProgressDetail(current, total int, filename, elapsed, eta string) {
	fileJSON, _ := json.Marshal(filename)
	elapsedJSON, _ := json.Marshal(elapsed)
	etaJSON, _ := json.Marshal(eta)
	a.execJS(fmt.Sprintf(`
		if (typeof updateProgressInfo === 'function') {
			updateProgressInfo(%d, %d, %s, %s, %s);
		}
	`, current, total, string(fileJSON), string(elapsedJSON), string(etaJSON)))
}

func (a *App) updateStep(stepName string) {
	sJSON, _ := json.Marshal(stepName)
	a.execJS(fmt.Sprintf(`
		if (typeof updateStepIndicator === 'function') {
			updateStepIndicator(%s);
		}
	`, string(sJSON)))
}

func (a *App) resetProgressUI() {
	a.execJS(`if (typeof resetProgressUI === 'function') resetProgressUI();`)
}

func (a *App) changeStatusText(text string) {
	tJSON, _ := json.Marshal(text)
	a.execJS(fmt.Sprintf(`
		if (document.getElementById('status')) document.getElementById('status').textContent = %s;
	`, string(tJSON)))
}

func (a *App) changeStatusOnly(text string) {
	tJSON, _ := json.Marshal(text)
	a.execJS(fmt.Sprintf(`
		if (document.getElementById('status')) document.getElementById('status').textContent = %s;
	`, string(tJSON)))
}

func (a *App) showError(text string, force bool) {
	tJSON, _ := json.Marshal(text)
	if force {
		a.execJS(fmt.Sprintf(`if (typeof showError === 'function') showError(%s);`, string(tJSON)))
	} else {
		a.execJS(fmt.Sprintf(`if (document.getElementById('show-notifications')?.checked !== false && typeof showError === 'function') showError(%s);`, string(tJSON)))
	}
}

func (a *App) showSuccess(text string) {
	tJSON, _ := json.Marshal(text)
	a.execJS(fmt.Sprintf(`if (document.getElementById('show-notifications')?.checked !== false && typeof showSuccess === 'function') showSuccess(%s);`, string(tJSON)))
}

func (a *App) setButtonState(state string) {
	sJSON, _ := json.Marshal(state)
	a.execJS(fmt.Sprintf(`if (typeof setButtonState === 'function') setButtonState(%s);`, string(sJSON)))
}

func (a *App) showOpenFolderButton(path string) {
	pJSON, _ := json.Marshal(path)
	a.execJS(fmt.Sprintf(`if (typeof showOpenFolderButton === 'function') showOpenFolderButton(%s);`, string(pJSON)))
}

func (a *App) playAudio(path string) {
	pJSON, _ := json.Marshal(path)
	a.execJS(fmt.Sprintf(`if (typeof playAudio === 'function') playAudio(%s);`, string(pJSON)))
}

func (a *App) clearSourceDirectory() {
	a.execJS(`if (typeof clearDirectory === 'function') clearDirectory(false);`)
}

// AppReady is called when the frontend DOM and Wails runtime are ready.
func (a *App) AppReady() {
	a.UpdateWindowShape()
	a.execJS(fmt.Sprintf(`if (typeof applyAppVersion === 'function') applyAppVersion('%s');`, constants.Version))
	settings := a.loadSettings()
	lang, _ := settings["language"].(string)
	if lang == "" {
		lang = "fa"
	}

	wailsRuntime.WindowSetTitle(a.ctx, getMsg("app_window_title", lang))
	a.changeStatusText(getMsg("ready", lang))
	a.applySettingsToDOM(settings)
	a.pushQueue()

	// Inject detected GPU hardware info into DOM without blocking startup paint
	go func() {
		gpu := enhancer.DetectPrimaryGPU()
		gpuJSON, _ := json.Marshal(map[string]interface{}{
			"name":              gpu.Name,
			"vendor":            gpu.Vendor,
			"dedicated_vram_mb": gpu.DedicatedVRAMMB,
			"is_capable":        gpu.IsCapable,
			"has_exe":           enhancer.FindRealEsrganExecutable("") != "",
		})
		a.execJS(fmt.Sprintf(`if (typeof renderGPUInfo === 'function') renderGPUInfo(%s);`, string(gpuJSON)))
	}()

	// Silently check for updates in background (non-blocking, only if online)
	go func() {
		time.Sleep(2 * time.Second)
		info, err := updater.CheckForUpdate(constants.Version)
		if err == nil && info != nil && info.Available {
			infoJSON, mErr := json.Marshal(info)
			if mErr == nil {
				a.execJS(fmt.Sprintf(`if (typeof onUpdateAvailable === 'function') onUpdateAvailable(%s);`, string(infoJSON)))
			}
		}
	}()
}

func (a *App) applySettingsToDOM(settings map[string]interface{}) {
	// Create an effective copy of settings, overlaying default_preset values if configured (matching Python behavior)
	eff := make(map[string]interface{})
	for k, v := range settings {
		eff[k] = v
	}
	if defPresetName, ok := settings["default_preset"].(string); ok && defPresetName != "" {
		if presetsList, ok := settings["presets"].([]interface{}); ok {
			for _, p := range presetsList {
				if pMap, ok := p.(map[string]interface{}); ok {
					if pMap["name"] == defPresetName {
						if vals, ok := pMap["values"].(map[string]interface{}); ok {
							for k, v := range vals {
								eff[k] = v
							}
						}
						break
					}
				}
			}
		}
	}

	sJSON := marshalJSONAscii(eff)
	presetsJSON := marshalJSONAscii(settings["presets"])
	defaultPresetJSON := marshalJSONAscii(settings["default_preset"])

	revealFallbackMs := 120
	if atomic.LoadInt32(&a.windowCloaked) == 1 {
		revealFallbackMs = 300
	}

	js := fmt.Sprintf(`
		(function() {
			var s = %s;
			if (!s) return;

			function setVal(id, val) {
				var el = document.getElementById(id);
				if (el && val !== undefined && val !== null) el.value = val;
			}
			function setChecked(id, val) {
				var el = document.getElementById(id);
				if (el && val !== undefined && val !== null) el.checked = !!val;
			}

			setChecked('custom-width', s.custom_width_checked !== false);
			setVal('width-input', s.width || 800);
			setVal('height-input', s.height_limit || 16000);
			setVal('quality-input', s.save_quality || 95);
			setVal('format-select', (s.save_format || 'JPG').toUpperCase());
			setChecked('is-zip', s.zip_checked);
			setChecked('is-pdf', s.pdf_checked);
			setChecked('is-cbz', s.cbz_checked);
			setChecked('enhance-quality', s.enhance_checked);
			setChecked('no-stitch', s.no_stitch_checked);
			setVal('save-location-input', s.save_location || '');
			setChecked('save-next-to-source', s.save_next_to_source);
			setChecked('play-sound', s.play_sound !== false);
			setChecked('show-notifications', s.show_notification !== false);
			setVal('thread-count', s.thread_count || 4);
			setVal('output-suffix', s.output_suffix || ' [Stitched]');
			setVal('filename-pattern', s.filename_pattern || '[number]');
			setVal('filename-digits', s.filename_digits || 3);
			setVal('filename-start-number', s.filename_start_number ?? 1);
			setVal('custom-theme-color', s.custom_theme_color || '');
			setChecked('watermark-enabled', s.watermark_enabled);
			setVal('watermark-path', s.watermark_path || '');
			setVal('watermark-count', s.watermark_count || 1);
			setVal('watermark-edge', s.watermark_edge || 'right');
			setVal('watermark-margin', s.watermark_margin || 0);
			setChecked('banner-enabled', s.banner_enabled);
			setVal('intro-banner-path', s.intro_banner_path || '');
			setVal('outro-banner-path', s.outro_banner_path || '');
			setVal('banner-mode', s.banner_mode || 'separate');
			setVal('enhance-engine-select', s.enhance_engine || 'fast');

			if (typeof setTheme === 'function') setTheme(s.theme || 'blue');
			if (s.custom_theme_color && typeof applyCustomTheme === 'function') applyCustomTheme(s.custom_theme_color);
			if (typeof setLanguage === 'function') setLanguage(s.language || 'fa');

			// Re-affirm select values after setLanguage to prevent any browser option translation reset
			setVal('enhance-engine-select', s.enhance_engine || 'fast');
			setVal('watermark-edge', s.watermark_edge || 'right');
			setVal('banner-mode', s.banner_mode || 'separate');
			if (typeof updateEngineIcon === 'function') updateEngineIcon();

			if (typeof refreshSaveLocationState === 'function') refreshSaveLocationState();
			if (typeof toggleWatermarkOptions === 'function') toggleWatermarkOptions();
			if (typeof toggleBannerOptions === 'function') toggleBannerOptions();
			if (typeof refreshFilenamePreview === 'function') refreshFilenamePreview();

			if (typeof showTab === 'function') showTab(s.selected_tab || 'process');
			if (typeof syncFormatDropdown === 'function') syncFormatDropdown();
			if (typeof initPresets === 'function') initPresets(%s, %s);

			// Everything is in place: wait for page load (after Wails's navigationCompleted
			// show), local fonts, and two animation frames so WebView2 has committed a
			// fully painted frame before we uncloak/reveal the window.
			(function revealWhenPainted() {
				var revealed = false;
				function show() {
					if (revealed) return;
					revealed = true;
					if (window.pywebview && window.pywebview.api && window.pywebview.api.show_window) {
						window.pywebview.api.show_window();
					}
				}
				function afterLoad() {
					setTimeout(show, %d);
					var fontsReady = (document.fonts && document.fonts.ready)
						? Promise.race([document.fonts.ready, new Promise(function(resolve) { setTimeout(resolve, 300); })])
						: Promise.resolve();
					fontsReady.then(function() {
						requestAnimationFrame(function() {
							requestAnimationFrame(show);
						});
					});
				}
				if (document.readyState === 'complete') {
					afterLoad();
				} else {
					window.addEventListener('load', afterLoad, { once: true });
					setTimeout(afterLoad, 1000);
				}
			})();
		})();
	`, sJSON, presetsJSON, defaultPresetJSON, revealFallbackMs)

	a.execJS(js)
}

func (a *App) SelectFolder() string {
	res, err := wailsRuntime.OpenDirectoryDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Folder",
	})
	if err != nil {
		return ""
	}
	return res
}

func (a *App) SelectWatermarkFile() string {
	res, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Watermark PNG",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "PNG Image (*.png)", Pattern: "*.png"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return ""
	}
	return res
}

func (a *App) SelectBannerFile() string {
	res, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select Banner Image",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Images (*.png;*.jpg;*.jpeg;*.webp;*.avif;*.psd)", Pattern: "*.png;*.jpg;*.jpeg;*.jfif;*.webp;*.avif;*.psd"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil {
		return ""
	}
	return res
}

func (a *App) SelectInputFile() string {
	res, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Select PDF / ZIP / CBZ",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "PDF / ZIP / CBZ", Pattern: "*.pdf;*.zip;*.cbz"},
		},
	})
	if err != nil {
		return ""
	}
	return res
}

func (a *App) ExportPresets(jsonText string, suggestedFilename string) string {
	if suggestedFilename == "" {
		suggestedFilename = "photoslicer-presets.json"
	}
	res, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "Export Presets",
		DefaultFilename: suggestedFilename,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON File (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil || res == "" {
		return ""
	}
	if !strings.HasSuffix(strings.ToLower(res), ".json") {
		res += ".json"
	}
	if err := os.WriteFile(res, []byte(jsonText), 0644); err != nil {
		return ""
	}
	return res
}

func (a *App) ImportPresets() string {
	res, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "Import Presets",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "JSON File (*.json)", Pattern: "*.json"},
			{DisplayName: "All Files (*.*)", Pattern: "*.*"},
		},
	})
	if err != nil || res == "" {
		return ""
	}
	data, err := os.ReadFile(res)
	if err != nil {
		return ""
	}
	return fixPresetsJSONMojibake(string(data))
}

func (a *App) SaveSettings(settings map[string]interface{}) {
	a.saveSettingsToDisk(settings)
	if lang, ok := settings["language"].(string); ok && lang != "" {
		wailsRuntime.WindowSetTitle(a.ctx, getMsg("app_window_title", lang))
	}
}

// GetGPUInfo returns detected graphics hardware details.
func (a *App) GetGPUInfo() map[string]interface{} {
	info := enhancer.DetectPrimaryGPU()
	hasExe := enhancer.FindRealEsrganExecutable("") != ""
	return map[string]interface{}{
		"name":              info.Name,
		"vendor":            info.Vendor,
		"dedicated_vram_mb": info.DedicatedVRAMMB,
		"is_software":       info.IsSoftware,
		"is_capable":        info.IsCapable,
		"has_exe":           hasExe,
	}
}

// AutoDetectEnhanceEngine scans the GPU hardware, sets the optimal enhance engine,
// updates settings on disk, and returns the result with hardware details.
func (a *App) AutoDetectEnhanceEngine() map[string]interface{} {
	engine, info := enhancer.GetOptimalEnhanceEngine()
	hasExe := enhancer.FindRealEsrganExecutable("") != ""

	a.saveSettingsToDisk(map[string]interface{}{
		"enhance_engine":   engine,
		"gpu_detected":     true,
		"detected_gpu":     info.Name,
		"detected_vram_mb": info.DedicatedVRAMMB,
	})

	return map[string]interface{}{
		"engine":            engine,
		"name":              info.Name,
		"vendor":            info.Vendor,
		"dedicated_vram_mb": info.DedicatedVRAMMB,
		"is_software":       info.IsSoftware,
		"is_capable":        info.IsCapable,
		"has_exe":           hasExe,
	}
}

func (a *App) PauseProcessing() {
	if ctrl := a.getController(); ctrl != nil {
		ctrl.Pause()
		settings := a.loadSettings()
		lang, _ := settings["language"].(string)
		a.changeStatusText(getMsg("paused", lang))
	}
}

func (a *App) ResumeProcessing() {
	if ctrl := a.getController(); ctrl != nil {
		ctrl.Resume()
		settings := a.loadSettings()
		lang, _ := settings["language"].(string)
		a.changeStatusText(getMsg("resuming", lang))
	}
}

func (a *App) StopProcessing() {
	// Stopping during a queue run halts the whole queue, not just this job.
	if atomic.LoadInt32(&a.queueActive) == 1 {
		atomic.StoreInt32(&a.queueAbort, 1)
	}
	if ctrl := a.getController(); ctrl != nil {
		ctrl.Stop()
		settings := a.loadSettings()
		lang, _ := settings["language"].(string)
		a.changeStatusText(getMsg("stopped", lang))
		a.setButtonState("idle")
	}
}

func (a *App) OpenFileExplorer(path string) {
	if path == "" {
		return
	}
	cleanPath := filepath.Clean(path)
	fi, err := os.Stat(cleanPath)
	if err != nil {
		return
	}

	openExplorerPlatform(cleanPath, fi.IsDir())
}

func (a *App) GetClipboardText() string {
	text, err := clipboard.ReadAll()
	if err != nil {
		return ""
	}
	return text
}

// CheckForUpdate queries GitHub for any newer release version.
func (a *App) CheckForUpdate() (*updater.UpdateInfo, error) {
	return updater.CheckForUpdate(constants.Version)
}

// OpenURL opens the given URL in the system default browser.
func (a *App) OpenURL(url string) {
	if url != "" && a.ctx != nil {
		wailsRuntime.BrowserOpenURL(a.ctx, url)
	}
}

func (a *App) MinimizeWindow() {
	wailsRuntime.WindowMinimise(a.ctx)
}

func (a *App) CloseWindow() {
	wailsRuntime.Quit(a.ctx)
}

// ToggleMaximiseWindow maximises the window, or restores it if it already is.
func (a *App) ToggleMaximiseWindow() {
	// On Windows this goes straight to the window API and first drops the
	// rounded shape, which would otherwise keep clipping a maximised window to
	// its old size. Elsewhere the Wails call does the job.
	if !toggleMaximise() {
		wailsRuntime.WindowToggleMaximise(a.ctx)
	}
	// The new size settles a moment later; give the window its shape for it.
	go func() {
		time.Sleep(250 * time.Millisecond)
		a.UpdateWindowShape()
	}()
}

// ShowWindow reveals the window. The frontend calls it once the saved theme,
// language and layout are in place, so the user never sees them change.
func (a *App) ShowWindow() {
	a.showWindowOnce()
}

// showWindowOnce reveals the window the first time it is called. Later calls do
// nothing, so the startup deadline cannot pull a window the user has already
// minimised back onto the screen.
func (a *App) showWindowOnce() {
	a.revealWindow(true)
}

func (a *App) revealWindow(waitPaint bool) {
	if a.ctx != nil && atomic.CompareAndSwapInt32(&a.windowShown, 0, 1) {
		cloaked := atomic.LoadInt32(&a.windowCloaked) == 1
		if cloaked {
			if waitPaint {
				waitForWindowPaint(2000 * time.Millisecond)
			}
			// Restore taskbar button style while still cloaked, show via Wails,
			// wait for the warm surface to re-present (~30-60ms), then uncloak.
			restoreTaskbarStyleWhileCloaked()
			a.UpdateWindowShape()
			wailsRuntime.WindowShow(a.ctx)
			if waitPaint {
				waitForWindowPaint(400 * time.Millisecond)
			}
			uncloakWindow()
			return
		}
		a.UpdateWindowShape()
		wailsRuntime.WindowShow(a.ctx)
	}
}

// IsWindowMaximised reports whether the window is currently maximised.
func (a *App) IsWindowMaximised() bool {
	return wailsRuntime.WindowIsMaximised(a.ctx)
}

func (a *App) IsDirectory(path string) bool {
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

func (a *App) FolderName(path string) string {
	return filepath.Base(path)
}

// InspectDirectory provides fast pre-flight analysis of a directory or archive file.
func (a *App) InspectDirectory(path string) map[string]interface{} {
	cleanPath := strings.TrimSpace(path)
	if cleanPath == "" {
		return map[string]interface{}{"status": "empty", "mode": "", "item_count": 0, "path": ""}
	}

	fi, err := os.Stat(cleanPath)
	if err != nil {
		return map[string]interface{}{"status": "not_found", "mode": "", "item_count": 0, "path": cleanPath}
	}

	if !fi.IsDir() {
		extLower := strings.ToLower(filepath.Ext(cleanPath))
		if extLower == ".pdf" {
			count, err := archive.CountPDFPages(cleanPath)
			status := "ok"
			if err != nil {
				status = "error"
			}
			result := map[string]interface{}{"status": status, "mode": "archive_pdf", "item_count": count, "path": cleanPath}
			if err != nil {
				result["error"] = err.Error()
			}
			return result
		}
		if extLower == ".zip" || extLower == ".cbz" {
			r, err := zip.OpenReader(cleanPath)
			if err != nil {
				return map[string]interface{}{"status": "error", "mode": "", "item_count": 0, "path": cleanPath}
			}
			defer r.Close()

			count := 0
			for _, f := range r.File {
				if f.FileInfo().IsDir() {
					continue
				}
				cleanName := filepath.ToSlash(f.Name)
				if strings.Contains(cleanName, "__MACOSX") || strings.HasPrefix(filepath.Base(cleanName), ".") {
					continue
				}
				ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(cleanName), "."))
				if constants.SupportedExtensions[ext] {
					count++
				}
			}
			mode := "archive_zip"
			if extLower == ".cbz" {
				mode = "archive_cbz"
			}
			if count == 0 {
				return map[string]interface{}{"status": "empty", "mode": mode, "item_count": 0, "path": cleanPath}
			}
			return map[string]interface{}{"status": "ok", "mode": mode, "item_count": count, "path": cleanPath}
		}
		return map[string]interface{}{"status": "error", "mode": "", "item_count": 0, "path": cleanPath}
	}

	// It's a directory
	directImages, _ := sorting.GetAllImagesDirectory(cleanPath)
	if len(directImages) > 0 {
		return map[string]interface{}{
			"status":     "ok",
			"mode":       "single",
			"item_count": len(directImages),
			"path":       cleanPath,
		}
	}

	// Check subfolders and archives without extracting them to disk
	entries, err := os.ReadDir(cleanPath)
	if err == nil && len(entries) > 0 {
		validFolders := 0
		for _, entry := range entries {
			fullPath := filepath.Join(cleanPath, entry.Name())
			if entry.IsDir() {
				imgs, _ := sorting.GetAllImagesDirectory(fullPath)
				if len(imgs) > 0 {
					validFolders++
				}
				continue
			}
			ext := strings.ToLower(filepath.Ext(entry.Name()))
			if ext == ".pdf" {
				count, err := archive.CountPDFPages(fullPath)
				if err == nil && count > 0 {
					validFolders++
				}
			}
			if ext == ".zip" || ext == ".cbz" {
				count, err := archive.CountImagesInArchive(fullPath)
				if err == nil && count > 0 {
					validFolders++
				}
			}
		}
		if validFolders > 0 {
			return map[string]interface{}{
				"status":     "ok",
				"mode":       "batch",
				"item_count": validFolders,
				"path":       cleanPath,
			}
		}
	}

	return map[string]interface{}{"status": "empty", "mode": "single", "item_count": 0, "path": cleanPath}
}

// Start launches the main worker thread for single folder or batch slicing.
func (a *App) Start(params map[string]interface{}) {
	// Re-entrancy guard
	if !atomic.CompareAndSwapInt32(&a.isBusy, 0, 1) {
		return
	}

	go func() {
		defer atomic.StoreInt32(&a.isBusy, 0)
		defer archive.CleanupAllTempDirs()

		// A new operation: results of the queue's previous run are stale now
		a.getJobs().ClearFinished()
		a.pushQueue()

		a.beginRun()
		a.runJob(params, false)
		a.endRun()
	}()
}

// beginRun resets the shared progress UI and gives the next job a fresh
// controller and clock.
func (a *App) beginRun() {
	a.setLastOutput("")
	a.setStartTime(time.Now())
	a.setController(pipeline.NewController())
	a.execJS("resetTimer(); startTimer(); if (typeof resetProgressUI === 'function') resetProgressUI();")
	a.setButtonState("processing")
}

// endRun returns the shared progress UI to its idle state.
func (a *App) endRun() {
	a.setButtonState("idle")
	a.execJS("stopTimer();")
}

// runJob processes one input (a folder, a parent of chapter folders, or a
// ZIP/CBZ/PDF file) with the given settings and reports the outcome. It drives
// the progress UI but leaves the idle/processing button state to its caller.
// With inQueue set, the per-job success sound and toast are skipped and the
// path field is left alone, since the queue reports on the batch as a whole.
func (a *App) runJob(params map[string]interface{}, inQueue bool) queue.Result {
	failed := func(msg string) queue.Result {
		return queue.Result{Status: queue.StatusFailed, Error: msg}
	}
	stopped := queue.Result{Status: queue.StatusStopped}

	checkState := func() error {
		if c := a.getController(); c != nil {
			return c.CheckState()
		}
		return nil
	}

	settings := a.loadSettings()
	lang, _ := settings["language"].(string)
	if lang == "" {
		lang = "fa"
	}

	dirAddress, _ := params["directory"].(string)
	dirAddress = strings.TrimSpace(dirAddress)

	if dirAddress == "" {
		a.showError(getMsg("error_folder", lang), true)
		a.changeStatusText(getMsg("error_valid_dir", lang))
		return failed(getMsg("error_folder", lang))
	}

	originalInputPath := dirAddress

	// Handle direct ZIP/CBZ/PDF input file
	fi, err := os.Stat(dirAddress)
	if err != nil {
		a.showError(getMsg("path_not_exist", lang), true)
		a.changeStatusText(getMsg("error_valid_dir", lang))
		return failed(getMsg("path_not_exist", lang))
	}

	originalIsFile := !fi.IsDir()
	var archiveTempDir string
	if originalIsFile {
		extLower := strings.ToLower(filepath.Ext(dirAddress))
		if extLower == ".zip" || extLower == ".cbz" || extLower == ".pdf" {
			a.updateStep("scan")
			tempRoot, err := os.MkdirTemp("", "photoslicer_extract_")
			if err != nil {
				a.showError(err.Error(), true)
				a.changeStatusText(getMsg("error_valid_dir", lang))
				return failed(err.Error())
			}
			archive.RegisterTempDir(tempRoot)
			extracted, err := archive.ExtractInputFile(dirAddress, tempRoot, checkState)
			if err != nil || extracted == "" {
				errMsg := getMsg("error_no_images", lang)
				if err != nil {
					errMsg = fmt.Sprintf("%s: %s", errMsg, err.Error())
				}
				a.showError(errMsg, true)
				a.changeStatusText(getMsg("error_valid_dir", lang))
				return failed(errMsg)
			}
			dirAddress = extracted
			archiveTempDir = tempRoot
		} else {
			a.showError(getMsg("error_folder", lang), true)
			a.changeStatusText(getMsg("error_valid_dir", lang))
			return failed(getMsg("error_folder", lang))
		}
	}

	// Output base directory
	saveLocation, _ := params["save_location"].(string)
	saveLocation = strings.TrimSpace(saveLocation)
	outputBase := "./Results"
	if saveLocation != "" {
		outputBase = saveLocation
	}

	saveNextSrc, _ := params["save_next_to_source"].(bool)
	outputSuffix, _ := params["output_suffix"].(string)
	outputSuffix = strings.TrimSpace(outputSuffix)
	outputSuffix = strings.ReplaceAll(outputSuffix, "..", "")
	outputSuffix = strings.ReplaceAll(outputSuffix, "/", "")
	outputSuffix = strings.ReplaceAll(outputSuffix, "\\", "")
	outputSuffix = strings.ReplaceAll(outputSuffix, ":", "")
	if outputSuffix == "" {
		outputSuffix = " [Stitched]"
	} else if !strings.HasPrefix(outputSuffix, " ") {
		outputSuffix = " " + outputSuffix
	}

	// Watermark check
	wmEnabled, _ := params["watermark_enabled"].(bool)
	wmPath, _ := params["watermark_path"].(string)
	if wmEnabled {
		if wmPath == "" {
			a.showError(getMsg("error_watermark_path", lang), true)
			a.changeStatusText(getMsg("error_valid_dir", lang))
			return failed(getMsg("error_watermark_path", lang))
		}
		if _, err := os.Stat(wmPath); err != nil {
			a.showError(getMsg("error_watermark_path", lang), true)
			a.changeStatusText(getMsg("error_valid_dir", lang))
			return failed(getMsg("error_watermark_path", lang))
		}
	}

	// Intro / Outro banner check
	bannerEnabled, _ := params["banner_enabled"].(bool)
	introBannerPath, _ := params["intro_banner_path"].(string)
	outroBannerPath, _ := params["outro_banner_path"].(string)
	introBannerPath = strings.TrimSpace(introBannerPath)
	outroBannerPath = strings.TrimSpace(outroBannerPath)
	bannerMode, _ := params["banner_mode"].(string)
	if strings.ToLower(strings.TrimSpace(bannerMode)) == "stitch" {
		bannerMode = "stitch"
	} else {
		bannerMode = "separate"
	}
	if bannerEnabled {
		if introBannerPath == "" && outroBannerPath == "" {
			a.showError(getMsg("error_banner_empty", lang), true)
			a.changeStatusText(getMsg("error_valid_dir", lang))
			return failed(getMsg("error_banner_empty", lang))
		}
		for _, bp := range []string{introBannerPath, outroBannerPath} {
			if bp == "" {
				continue
			}
			if _, err := os.Stat(bp); err != nil {
				a.showError(getMsg("error_banner_path", lang), true)
				a.changeStatusText(getMsg("error_valid_dir", lang))
				return failed(getMsg("error_banner_path", lang))
			}
		}
	}

	// Update UI watermark step visibility
	a.execJS(fmt.Sprintf("if (typeof setWatermarkStepVisible === 'function') setWatermarkStepVisible(%t);", wmEnabled))

	// Parse parameters
	isCustomWidth, _ := params["custom_width_checked"].(bool)
	widthVal := int(getFloatOrInt(params["width"], 800))
	heightLimitVal := int(getFloatOrInt(params["height_limit"], 16000))
	saveQualityVal := int(getFloatOrInt(params["save_quality"], 95))
	saveFormat, _ := params["save_format"].(string)
	if saveFormat == "" {
		saveFormat = "JPG"
	}
	isZip, _ := params["zip_checked"].(bool)
	isPdf, _ := params["pdf_checked"].(bool)
	isCbz, _ := params["cbz_checked"].(bool)
	isEnhance, _ := params["enhance_checked"].(bool)
	enhanceEngine, _ := params["enhance_engine"].(string)
	if enhanceEngine == "" {
		enhanceEngine = "fast"
	}
	isNoStitch, _ := params["no_stitch_checked"].(bool)
	wmCount := int(getFloatOrInt(params["watermark_count"], 1))
	wmEdge, _ := params["watermark_edge"].(string)
	if wmEdge == "" {
		wmEdge = "right"
	}
	wmMargin := int(getFloatOrInt(params["watermark_margin"], 0))
	threadCount := int(getFloatOrInt(params["thread_count"], 4))
	filenamePattern, _ := params["filename_pattern"].(string)
	if filenamePattern == "" {
		filenamePattern = "[number]"
	}
	filenameDigits := int(getFloatOrInt(params["filename_digits"], 3))
	filenameStartNumber := int(getFloatOrInt(params["filename_start_number"], 1))

	// Bounds validation
	if saveQualityVal < 1 {
		saveQualityVal = 1
	} else if saveQualityVal > 100 {
		saveQualityVal = 100
	}
	if widthVal < 10 {
		widthVal = 10
	} else if widthVal > 30000 {
		widthVal = 30000
	}
	if heightLimitVal < 100 {
		heightLimitVal = 100
	} else if heightLimitVal > 100000 {
		heightLimitVal = 100000
	}
	if threadCount < 1 {
		threadCount = 1
	} else if threadCount > 64 {
		threadCount = 64
	}
	switch strings.ToUpper(saveFormat) {
	case "PNG", "WEBP", "AVIF", "PSD":
		saveFormat = strings.ToUpper(saveFormat)
	default:
		saveFormat = "JPG"
	}
	switch strings.ToLower(wmEdge) {
	case "left", "center":
		wmEdge = strings.ToLower(wmEdge)
	default:
		wmEdge = "right"
	}
	if filenameDigits < 1 {
		filenameDigits = 1
	} else if filenameDigits > 10 {
		filenameDigits = 10
	}
	if filenameStartNumber < 0 {
		filenameStartNumber = 0
	} else if filenameStartNumber > 999999 {
		filenameStartNumber = 999999
	}

	// Detect mode: check if directory contains supported images directly or subfolders
	directImages, _ := sorting.GetAllImagesDirectory(dirAddress)
	isSingleMode := len(directImages) > 0

	stitchedSaveName := filepath.Base(dirAddress)
	if saveNextSrc {
		absSrc, err := filepath.Abs(originalInputPath)
		if err == nil {
			sourceParent := filepath.Dir(absSrc)
			sourceName := filepath.Base(absSrc)
			if originalIsFile {
				sourceName = strings.TrimSuffix(sourceName, filepath.Ext(sourceName))
			}
			stitchedName := fmt.Sprintf("%s%s", sourceName, outputSuffix)
			if isSingleMode {
				outputBase = sourceParent
				stitchedSaveName = stitchedName
			} else {
				outputBase = filepath.Join(sourceParent, stitchedName)
			}
		}
	}
	_ = os.MkdirAll(outputBase, 0755)

	currentDate := time.Now().Format("2006-01-02 15-04-05")

	var result queue.Result

	if isSingleMode {
		a.changeProgress(0)
		a.updateStep("scan")
		a.changeStatusOnly(getMsg("processing_single", lang))
		a.updateStep("process")

		processFolder := dirAddress
		if isEnhance {
			a.updateStep("process")
			if enhanceEngine == "fast" {
				a.changeStatusOnly(getMsg("enhancing_fast_run", lang, len(directImages)))
				enhancedDir, err := enhancer.RunFastEnhancement(dirAddress, threadCount, checkState, func(pct, curr, total int) {
					a.changeProgress(float64(pct))
					st := a.getStartTime()
					elapsed := time.Since(st).Seconds()
					eta := calculateEta(st, float64(pct))
					a.changeProgressDetail(curr, total, getMsg("status_denoising", lang), formatDuration(elapsed), eta)
				})
				if err != nil {
					if checkState() != nil {
						a.changeStatusText(getMsg("stopped", lang))
						a.updateStep("ready")
						return stopped
					}
					enhanceMsg := fmt.Sprintf("%s: %s", getMsg("enhancing_fail", lang), err.Error())
					a.showError(enhanceMsg, true)
					a.changeStatusText(getMsg("enhancing_fail", lang))
					a.updateStep("ready")
					return failed(enhanceMsg)
				}
				if enhancedDir != "" {
					processFolder = enhancedDir
				}
			} else {
				exePath := enhancer.FindRealEsrganExecutable("")
				if exePath == "" {
					a.showError(getMsg("enhancer_missing", lang), true)
					a.changeStatusText(getMsg("enhancing_fail", lang))
					a.updateStep("ready")
					return failed(getMsg("enhancer_missing", lang))
				}
				a.changeStatusOnly(getMsg("enhancing_run", lang, len(directImages)))
				enhancedDir, err := enhancer.RunRealEsrganAI(exePath, dirAddress, "", checkState, func(pct, curr, total int) {
					a.changeProgress(float64(pct))
					st := a.getStartTime()
					elapsed := time.Since(st).Seconds()
					eta := calculateEta(st, float64(pct))
					a.changeProgressDetail(curr, total, getMsg("status_enhancing", lang), formatDuration(elapsed), eta)
				})
				if err != nil {
					if checkState() != nil {
						a.changeStatusText(getMsg("stopped", lang))
						a.updateStep("ready")
						return stopped
					}
					enhanceMsg := fmt.Sprintf("%s: %s", getMsg("enhancing_fail", lang), err.Error())
					a.showError(enhanceMsg, true)
					a.changeStatusText(getMsg("enhancing_fail", lang))
					a.updateStep("ready")
					return failed(enhanceMsg)
				}
				if enhancedDir != "" {
					processFolder = enhancedDir
				}
			}
		}

		a.updateStep("process")

		opts := pipeline.PipelineOptions{
			Mode:                  "single",
			NewWidth:              widthVal,
			IsCustomWidth:         isCustomWidth,
			SaveFormat:            saveFormat,
			SaveQuality:           saveQualityVal,
			SaveDirectory:         stitchedSaveName,
			HeightLimit:           heightLimitVal,
			CurrentDate:           currentDate,
			IsZip:                 isZip,
			IsPdf:                 isPdf,
			IsCbz:                 isCbz,
			IsNoStitch:            isNoStitch,
			OutputBase:            outputBase,
			MaxWorkers:            threadCount,
			AutoTuneWorkers:       true,
			FilenamePattern:       filenamePattern,
			FilenameDigits:        filenameDigits,
			FilenameStartNumber:   filenameStartNumber,
			WatermarkEnabled:      wmEnabled,
			WatermarkPath:         wmPath,
			WatermarkCount:        wmCount,
			WatermarkEdge:         wmEdge,
			WatermarkWidthPercent: 0,
			WatermarkMargin:       wmMargin,
			BannerEnabled:         bannerEnabled,
			IntroBannerPath:       introBannerPath,
			OutroBannerPath:       outroBannerPath,
			BannerMode:            bannerMode,
			Controller:            a.getController(),
			ProgressCallback: func(pct float64, curr, total int, item string) {
				a.changeProgress(pct)
				st := a.getStartTime()
				elapsed := time.Since(st).Seconds()
				eta := calculateEta(st, pct)
				displayItem := item
				if displayItem == "" {
					displayItem = filepath.Base(dirAddress)
				} else {
					switch displayItem {
					case "Slicing...":
						displayItem = getMsg("status_slicing", lang)
					case "Processing...":
						displayItem = getMsg("status_processing", lang)
					case "Stitching...":
						displayItem = getMsg("status_stitching", lang)
					}
				}
				a.changeProgressDetail(curr, total, displayItem, formatDuration(elapsed), eta)
			},
			WebpFallbackCallback: func() {
				a.showError(getMsg("webp_nostitch_fallback", lang), false)
			},
		}

		resPath, err := pipeline.MergerImages(processFolder, opts)
		if err != nil {
			if checkState() != nil {
				a.changeStatusText(getMsg("stopped", lang))
				a.updateStep("ready")
				return stopped
			}
			a.showError(err.Error(), true)
			a.changeStatusText(getMsg("error_unexpected", lang, err.Error()))
			a.updateStep("ready")
			return failed(err.Error())
		} else {
			a.updateStep("save")
			a.setLastOutput(resPath)
			a.showOpenFolderButton(resPath)
			a.changeProgress(100)
			a.updateStep("done")
			a.changeStatusText(getMsg("idle_done", lang))
			result = queue.Result{Status: queue.StatusDone, OutputPath: resPath, OK: 1, Total: 1}
			if !inQueue {
				playSound, _ := params["play_sound"].(bool)
				if playSound {
					a.playAudio("success.wav")
				}
				successMsg := getMsg("idle_done", lang)
				if resPath != "" {
					successMsg = fmt.Sprintf("%s (%s)", successMsg, filepath.Base(resPath))
				}
				a.showSuccess(successMsg)
				a.clearSourceDirectory()
			}
		}
	} else {
		// Batch mode
		a.changeProgress(0)
		a.updateStep("scan")
		subfolders, scanFailures, scanErr := archive.ScanBatchDir(dirAddress, checkState)
		if scanErr != nil {
			a.showError(scanErr.Error(), true)
			a.updateStep("ready")
			if checkState() != nil {
				return stopped
			}
			return failed(scanErr.Error())
		}
		var validFolders []string
		for _, sf := range subfolders {
			imgs, _ := sorting.GetAllImagesDirectory(sf)
			if len(imgs) > 0 {
				validFolders = append(validFolders, sf)
			}
		}

		// Archives that could not be read count as failed chapters, so the
		// batch reports them instead of silently leaving them out.
		for _, f := range scanFailures {
			a.showError(getMsg("archive_read_fail", lang, f.Name, f.Err.Error()), true)
		}

		if len(validFolders) == 0 {
			if len(scanFailures) > 0 {
				a.changeStatusText(getMsg("error_valid_dir", lang))
				a.updateStep("ready")
				return queue.Result{Status: queue.StatusFailed, Error: scanFailures[0].Error(), Failed: len(scanFailures), Total: len(scanFailures)}
			}
			a.showError(getMsg("no_subfolders", lang), true)
			a.changeStatusText(getMsg("error_valid_dir", lang))
			a.updateStep("ready")
			return failed(getMsg("no_subfolders", lang))
		}

		totalFolders := len(validFolders)
		var aiExePath string
		if isEnhance && enhanceEngine != "fast" {
			aiExePath = enhancer.FindRealEsrganExecutable("")
			if aiExePath == "" {
				a.showError(getMsg("enhancer_missing", lang), true)
				a.changeStatusText(getMsg("enhancing_fail", lang))
				a.updateStep("ready")
				return failed(getMsg("enhancer_missing", lang))
			}
		}

		totalItems := totalFolders + len(scanFailures)
		successCount := 0
		failCount := len(scanFailures)
		firstErr := ""
		if len(scanFailures) > 0 {
			firstErr = scanFailures[0].Error()
		}

		for idx, fld := range validFolders {
			if checkState() != nil {
				break
			}

			fldName := filepath.Base(fld)
			a.changeStatusOnly(getMsg("processing_multi", lang, fldName, idx+1, totalFolders))
			a.updateStep("process")

			processFolder := fld
			if isEnhance {
				a.updateStep("process")
				if enhanceEngine == "fast" {
					enhancedDir, err := enhancer.RunFastEnhancement(fld, threadCount, checkState, func(pct, curr, total int) {
						overallPct := (float64(idx)/float64(totalFolders))*100.0 + (float64(pct) / float64(totalFolders))
						a.changeProgress(overallPct)
						st := a.getStartTime()
						elapsed := time.Since(st).Seconds()
						eta := calculateEta(st, overallPct)
						a.changeProgressDetail(idx+1, totalFolders, fldName, formatDuration(elapsed), eta)
					})
					if err != nil {
						if checkState() != nil {
							break
						}
						a.showError(fmt.Sprintf("%s (%s): %s", getMsg("enhancing_fail", lang), fldName, err.Error()), true)
					} else if enhancedDir != "" {
						processFolder = enhancedDir
					}
				} else {
					enhancedDir, err := enhancer.RunRealEsrganAI(aiExePath, fld, "", checkState, func(pct, curr, total int) {
						overallPct := (float64(idx)/float64(totalFolders))*100.0 + (float64(pct) / float64(totalFolders))
						a.changeProgress(overallPct)
						st := a.getStartTime()
						elapsed := time.Since(st).Seconds()
						eta := calculateEta(st, overallPct)
						a.changeProgressDetail(idx+1, totalFolders, fldName, formatDuration(elapsed), eta)
					})
					if err != nil {
						if checkState() != nil {
							break
						}
						a.showError(fmt.Sprintf("%s (%s): %s", getMsg("enhancing_fail", lang), fldName, err.Error()), true)
					} else if enhancedDir != "" {
						processFolder = enhancedDir
					}
				}
			}

			a.updateStep("process")

			opts := pipeline.PipelineOptions{
				Mode:                  "multi",
				NewWidth:              widthVal,
				IsCustomWidth:         isCustomWidth,
				SaveFormat:            saveFormat,
				SaveQuality:           saveQualityVal,
				SaveDirectory:         fldName,
				HeightLimit:           heightLimitVal,
				CurrentDate:           currentDate,
				IsZip:                 isZip,
				IsPdf:                 isPdf,
				IsCbz:                 isCbz,
				IsNoStitch:            isNoStitch,
				OutputBase:            outputBase,
				MaxWorkers:            threadCount,
				AutoTuneWorkers:       true,
				FilenamePattern:       filenamePattern,
				FilenameDigits:        filenameDigits,
				FilenameStartNumber:   filenameStartNumber,
				WatermarkEnabled:      wmEnabled,
				WatermarkPath:         wmPath,
				WatermarkCount:        wmCount,
				WatermarkEdge:         wmEdge,
				WatermarkWidthPercent: 0,
				WatermarkMargin:       wmMargin,
				BannerEnabled:         bannerEnabled,
				IntroBannerPath:       introBannerPath,
				OutroBannerPath:       outroBannerPath,
				BannerMode:            bannerMode,
				Controller:            a.getController(),
				ProgressCallback: func(pct float64, curr, total int, item string) {
					overallPct := (float64(idx)/float64(totalFolders))*100.0 + (pct / float64(totalFolders))
					a.changeProgress(overallPct)
					st := a.getStartTime()
					elapsed := time.Since(st).Seconds()
					eta := calculateEta(st, overallPct)
					a.changeProgressDetail(idx+1, totalFolders, fldName, formatDuration(elapsed), eta)
				},
			}

			resPath, err := pipeline.MergerImages(processFolder, opts)
			if err == nil {
				a.setLastOutput(resPath)
				successCount++
			} else {
				failCount++
				if firstErr == "" {
					firstErr = fmt.Sprintf("%s: %s", fldName, err.Error())
				}
				if checkState() != nil {
					break
				}
				a.showError(fmt.Sprintf("%s (%s): %s", getMsg("error_folder", lang), fldName, err.Error()), true)
			}
		}

		if checkState() != nil {
			a.changeStatusText(getMsg("stopped", lang))
			a.updateStep("ready")
			return queue.Result{Status: queue.StatusStopped, OK: successCount, Failed: failCount, Total: totalItems}
		}

		if successCount == 0 {
			batchErr := firstErr
			if batchErr == "" {
				batchErr = getMsg("no_images_process", lang)
			}
			a.changeStatusText(getMsg("no_images_process", lang))
			a.updateStep("ready")
			return queue.Result{Status: queue.StatusFailed, Error: batchErr, Failed: failCount, Total: totalItems}
		}

		a.updateStep("save")
		a.changeProgress(100)
		a.updateStep("done")
		if failCount > 0 {
			a.changeStatusText(fmt.Sprintf("%s (%d/%d)", getMsg("idle_done", lang), successCount, totalItems))
		} else {
			a.changeStatusText(getMsg("idle_done", lang))
		}

		lastOut := a.getLastOutput()
		if lastOut != "" {
			openTarget := outputBase
			dateTarget := filepath.Join(outputBase, currentDate)
			if fi, err := os.Stat(dateTarget); err == nil && fi.IsDir() {
				openTarget = dateTarget
			}
			if fi, err := os.Stat(openTarget); err == nil && fi.IsDir() {
				a.showOpenFolderButton(openTarget)
			} else {
				a.showOpenFolderButton(lastOut)
			}
		}
		result = queue.Result{Status: queue.StatusDone, OutputPath: lastOut, OK: successCount, Failed: failCount, Total: totalItems}
		if failCount > 0 {
			result.Status = queue.StatusPartial
			result.Error = firstErr
		}
		if !inQueue {
			playSound, _ := params["play_sound"].(bool)
			if playSound {
				a.playAudio("success.wav")
			}
			if failCount > 0 {
				a.showError(fmt.Sprintf("%d/%d %s", failCount, totalItems, getMsg("error_folder", lang)), true)
			} else {
				a.showSuccess(getMsg("idle_done", lang))
			}
			a.clearSourceDirectory()
		}
	}

	_ = archiveTempDir
	return result
}

func getFloatOrInt(v interface{}, def float64) float64 {
	switch val := v.(type) {
	case float64:
		return val
	case float32:
		return float64(val)
	case int:
		return float64(val)
	case int64:
		return float64(val)
	default:
		return def
	}
}
