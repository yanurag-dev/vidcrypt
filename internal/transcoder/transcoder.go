package transcoder

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"text/template"
	"vidcrypt/internal/config"
	"vidcrypt/internal/model"
	"vidcrypt/internal/storage"
)

type Transcoder struct {
	cfg     *config.Config
	store   *model.VideoStore
	storage *storage.LocalStorage
}

func New(cfg *config.Config, store *model.VideoStore, st *storage.LocalStorage) *Transcoder {
	return &Transcoder{cfg: cfg, store: store, storage: st}
}

func (t *Transcoder) Process(videoID, inputPath string) {
	total := len(t.cfg.Qualities)

	for i, q := range t.cfg.Qualities {
		t.store.Publish(videoID, model.SSEEvent{
			Stage:   "transcoding",
			Quality: q.Name,
			Overall: int(float64(i) / float64(total) * 100),
		})

		if err := t.transcodeQuality(videoID, inputPath, q); err != nil {
			t.store.Publish(videoID, model.SSEEvent{
				Stage: "failed",
				Error: err.Error(),
			})
			return
		}
	}

	if err := t.generateMasterManifest(videoID); err != nil {
		t.store.Publish(videoID, model.SSEEvent{
			Stage: "failed",
			Error: err.Error(),
		})
		return
	}

	t.store.Publish(videoID, model.SSEEvent{
		Stage:   "completed",
		Overall: 100,
	})
}

func (t *Transcoder) transcodeQuality(videoID, inputPath string, q config.Quality) error {
	if err := t.storage.EnsureQualityDir(videoID, q.Name); err != nil {
		return fmt.Errorf("ensure quality dir: %w", err)
	}

	outDir := t.storage.QualityDir(videoID, q.Name)
	segmentPattern := filepath.Join(outDir, "segment_%03d.ts")
	manifestPath := filepath.Join(outDir, "index.m3u8")

	args := []string{
		"-i", inputPath,
		"-vf", fmt.Sprintf("scale=%d:%d", q.Width, q.Height),
		"-b:v", q.Bitrate,
		"-c:v", "libx264",
		"-c:a", "aac",
		"-hls_time", "6",
		"-hls_playlist_type", "vod",
		"-hls_segment_filename", segmentPattern,
		manifestPath,
	}

	cmd := exec.Command("ffmpeg", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("ffmpeg %s: %w", q.Name, err)
	}
	return nil
}

const masterManifestTpl = `#EXTM3U
#EXT-X-VERSION:3
{{range .Qualities}}#EXT-X-STREAM-INF:BANDWIDTH={{.BandwidthBps}},RESOLUTION={{.Width}}x{{.Height}}
{{.Name}}/index.m3u8
{{end}}`

type qualityEntry struct {
	Name         string
	Width        int
	Height       int
	BandwidthBps int
}

func (t *Transcoder) generateMasterManifest(videoID string) error {
	outDir := t.storage.VideoOutputDir(videoID)
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return err
	}

	var entries []qualityEntry
	for _, q := range t.cfg.Qualities {
		bps := parseBitrateToBps(q.Bitrate)
		entries = append(entries, qualityEntry{
			Name:         q.Name,
			Width:        q.Width,
			Height:       q.Height,
			BandwidthBps: bps,
		})
	}

	tpl, err := template.New("master").Parse(masterManifestTpl)
	if err != nil {
		return err
	}

	f, err := os.Create(filepath.Join(outDir, "manifest.m3u8"))
	if err != nil {
		return err
	}
	defer f.Close()

	return tpl.Execute(f, map[string]interface{}{"Qualities": entries})
}

func parseBitrateToBps(bitrate string) int {
	bitrate = strings.ToLower(bitrate)
	var val int
	if strings.HasSuffix(bitrate, "k") {
		fmt.Sscanf(strings.TrimSuffix(bitrate, "k"), "%d", &val)
		return val * 1000
	}
	if strings.HasSuffix(bitrate, "m") {
		fmt.Sscanf(strings.TrimSuffix(bitrate, "m"), "%d", &val)
		return val * 1000000
	}
	fmt.Sscanf(bitrate, "%d", &val)
	return val
}
