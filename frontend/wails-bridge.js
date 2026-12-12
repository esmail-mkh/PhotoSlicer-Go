// Wails v2 bridge providing 1:1 window.pywebview.api compatibility
(function() {
    function gatherUIParams() {
        // 0 is a valid start number, so only fall back to 1 when the input is empty/invalid.
        const startNumberRaw = parseInt(document.getElementById('filename-start-number')?.value, 10);
        return {
            directory: document.getElementById('directory-input')?.value || '',
            custom_width_checked: !!document.getElementById('custom-width')?.checked,
            width: parseInt(document.getElementById('width-input')?.value, 10) || 800,
            height_limit: parseInt(document.getElementById('height-input')?.value, 10) || 16000,
            save_quality: parseInt(document.getElementById('quality-input')?.value, 10) || 95,
            save_format: document.getElementById('format-select')?.value || 'JPG',
            zip_checked: !!document.getElementById('is-zip')?.checked,
            pdf_checked: !!document.getElementById('is-pdf')?.checked,
            cbz_checked: !!document.getElementById('is-cbz')?.checked,
            enhance_checked: !!document.getElementById('enhance-quality')?.checked,
            enhance_engine: document.getElementById('enhance-engine-select')?.value || 'fast',
            no_stitch_checked: !!document.getElementById('no-stitch')?.checked,
            watermark_enabled: !!document.getElementById('watermark-enabled')?.checked,
            watermark_path: document.getElementById('watermark-path')?.value || '',
            watermark_count: parseInt(document.getElementById('watermark-count')?.value, 10) || 1,
            watermark_edge: document.getElementById('watermark-edge')?.value || 'right',
            watermark_margin: parseInt(document.getElementById('watermark-margin')?.value, 10) || 0,
            banner_enabled: !!document.getElementById('banner-enabled')?.checked,
            intro_banner_path: document.getElementById('intro-banner-path')?.value || '',
            outro_banner_path: document.getElementById('outro-banner-path')?.value || '',
            banner_mode: document.getElementById('banner-mode')?.value || 'separate',
            save_location: document.getElementById('save-location-input')?.value || '',
            save_next_to_source: !!document.getElementById('save-next-to-source')?.checked,
            play_sound: !!document.getElementById('play-sound')?.checked,
            show_notification: !!document.getElementById('show-notifications')?.checked,
            thread_count: parseInt(document.getElementById('thread-count')?.value, 10) || 4,
            output_suffix: document.getElementById('output-suffix')?.value || ' [Stitched]',
            filename_pattern: document.getElementById('filename-pattern')?.value || '[number]',
            filename_digits: parseInt(document.getElementById('filename-digits')?.value, 10) || 3,
            filename_start_number: Number.isNaN(startNumberRaw) ? 1 : Math.max(0, startNumberRaw)
        };
    }

    const api = {
        app_ready: () => window.go?.main?.App?.AppReady(),
        select_folder: () => window.go?.main?.App?.SelectFolder(),
        select_input_file: () => window.go?.main?.App?.SelectInputFile(),
        select_watermark_file: () => window.go?.main?.App?.SelectWatermarkFile(),
        select_banner_file: () => window.go?.main?.App?.SelectBannerFile(),
        export_presets: (jsonText, filename) => window.go?.main?.App?.ExportPresets(jsonText, filename),
        import_presets: () => window.go?.main?.App?.ImportPresets(),
        save_settings: (settings) => window.go?.main?.App?.SaveSettings(settings),
        pause_processing: () => window.go?.main?.App?.PauseProcessing(),
        resume_processing: () => window.go?.main?.App?.ResumeProcessing(),
        stop_processing: () => window.go?.main?.App?.StopProcessing(),
        open_file_explorer: (path) => window.go?.main?.App?.OpenFileExplorer(path),
        start: () => {
            if (typeof updateSettings === 'function') updateSettings();
            return window.go?.main?.App?.Start(gatherUIParams());
        },
        enqueue_job: () => {
            if (typeof updateSettings === 'function') updateSettings();
            return window.go?.main?.App?.EnqueueJob(gatherUIParams());
        },
        get_queue: () => window.go?.main?.App?.GetQueue(),
        start_queue: () => window.go?.main?.App?.StartQueue(),
        remove_queue_job: (id) => window.go?.main?.App?.RemoveQueueJob(id),
        move_queue_job: (id, direction) => window.go?.main?.App?.MoveQueueJob(id, direction),
        retry_queue_job: (id) => window.go?.main?.App?.RetryQueueJob(id),
        clear_finished_jobs: () => window.go?.main?.App?.ClearFinishedJobs(),
        minimize_window: () => window.go?.main?.App?.MinimizeWindow(),
        toggle_maximise_window: () => window.go?.main?.App?.ToggleMaximiseWindow(),
        is_window_maximised: () => window.go?.main?.App?.IsWindowMaximised(),
        update_window_shape: () => window.go?.main?.App?.UpdateWindowShape(),
        show_window: () => window.go?.main?.App?.ShowWindow(),
        close_window: () => window.go?.main?.App?.CloseWindow(),
        get_clipboard_text: () => window.go?.main?.App?.GetClipboardText(),
        isDirectory: (path) => window.go?.main?.App?.IsDirectory(path),
        folderName: (path) => window.go?.main?.App?.FolderName(path),
        inspect_directory: (path) => window.go?.main?.App?.InspectDirectory(path),
        get_app_version: () => window.go?.main?.App?.GetAppVersion(),
        auto_detect_enhance_engine: () => window.go?.main?.App?.AutoDetectEnhanceEngine(),
        get_gpu_info: () => window.go?.main?.App?.GetGPUInfo(),
        check_for_update: () => window.go?.main?.App?.CheckForUpdate(),
        open_url: (url) => {
            if (window.go?.main?.App?.OpenURL) {
                return window.go.main.App.OpenURL(url);
            } else if (window.runtime?.BrowserOpenURL) {
                window.runtime.BrowserOpenURL(url);
            }
        }
    };

    window.pywebview = { api: api };

    function checkWailsReady() {
        if (window.go && window.go.main && window.go.main.App) {
            window.dispatchEvent(new Event('pywebviewready'));
        } else {
            setTimeout(checkWailsReady, 25);
        }
    }
    if (document.readyState === 'loading') {
        document.addEventListener('DOMContentLoaded', checkWailsReady);
    } else {
        checkWailsReady();
    }
})();
