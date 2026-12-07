package connector

import (
	"bytes"
	"context"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"os/exec"
	"strings"
)

func isHEICMime(mime string) bool {
	switch strings.ToLower(strings.TrimSpace(mime)) {
	case "image/heic", "image/heif", "image/heic-sequence", "image/heif-sequence":
		return true
	default:
		return false
	}
}

func detectHEICHeader(hdr []byte) string {
	if len(hdr) < 12 || !bytes.Equal(hdr[4:8], []byte("ftyp")) {
		return ""
	}
	brand := string(hdr[8:12])
	switch brand {
	case "msf1", "hevc", "hevx":
		return "image/heic-sequence"
	case "heic", "heix", "mif1":
		return "image/heic"
	case "heif":
		return "image/heif"
	default:
		return ""
	}
}

func replaceHEICExt(name, newExt string) string {
	low := strings.ToLower(name)
	for _, ext := range []string{".heics", ".heic", ".heif"} {
		if strings.HasSuffix(low, ext) {
			return name[:len(name)-len(ext)] + newExt
		}
	}
	if !strings.ContainsRune(name, '.') {
		return name + newExt
	}
	return name
}

func heicHasAlpha(ctx context.Context, inputPath string) bool {
	heifInfo, err := exec.LookPath("heif-info")
	if err != nil {
		return true // safe default: preserve potential transparency as PNG
	}
	out, err := exec.CommandContext(ctx, heifInfo, inputPath).CombinedOutput()
	if err != nil {
		return true
	}
	return strings.Contains(strings.ToLower(string(out)), "alpha channel: yes")
}

func parseWebPDims(path string) (int, int) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0
	}
	defer f.Close()
	var hdr [32]byte
	if _, err := f.Read(hdr[:]); err != nil {
		return 0, 0
	}
	if string(hdr[0:4]) == "RIFF" && string(hdr[8:12]) == "WEBP" && string(hdr[12:16]) == "VP8X" {
		w := 1 + (int(hdr[24]) | int(hdr[25])<<8 | int(hdr[26])<<16)
		h := 1 + (int(hdr[27]) | int(hdr[28])<<8 | int(hdr[29])<<16)
		return w, h
	}
	return 0, 0
}

func convertHEICFile(ctx context.Context, inputPath, mime string) (outPath, outMime, outExt string, width, height int, size int64, err error) {
	lowMime := strings.ToLower(strings.TrimSpace(mime))
	if lowMime == "image/heic-sequence" || lowMime == "image/heif-sequence" {
		ffmpegBin, lookErr := exec.LookPath("ffmpeg")
		if lookErr != nil {
			return "", "", "", 0, 0, 0, fmt.Errorf("ffmpeg not found: %w", lookErr)
		}
		outPath = inputPath + ".webp"
		cmd := exec.CommandContext(ctx, ffmpegBin,
			"-y", "-hide_banner", "-loglevel", "error",
			"-i", inputPath,
			"-filter_complex", "[0:2][0:3]alphamerge",
			"-vcodec", "libwebp", "-loop", "0", "-quality", "82",
			outPath,
		)
		if out, runErr := cmd.CombinedOutput(); runErr != nil {
			// Fallback without alpha stream if sequence has no auxiliary alpha plane
			cmd2 := exec.CommandContext(ctx, ffmpegBin,
				"-y", "-hide_banner", "-loglevel", "error",
				"-i", inputPath,
				"-map", "0:2",
				"-vcodec", "libwebp", "-loop", "0", "-quality", "82",
				outPath,
			)
			if out2, runErr2 := cmd2.CombinedOutput(); runErr2 != nil {
				_ = os.Remove(outPath)
				return "", "", "", 0, 0, 0, fmt.Errorf("ffmpeg heic-sequence convert failed: %v (%s) / %v (%s)", runErr, strings.TrimSpace(string(out)), runErr2, strings.TrimSpace(string(out2)))
			}
		}
		info, statErr := os.Stat(outPath)
		if statErr != nil {
			return "", "", "", 0, 0, 0, statErr
		}
		w, h := parseWebPDims(outPath)
		return outPath, "image/webp", ".webp", w, h, info.Size(), nil
	}

	heifDec, lookErr := exec.LookPath("heif-dec")
	if lookErr != nil {
		return "", "", "", 0, 0, 0, fmt.Errorf("heif-dec not found: %w", lookErr)
	}
	var args []string
	if heicHasAlpha(ctx, inputPath) {
		outPath = inputPath + ".png"
		outMime = "image/png"
		outExt = ".png"
		args = []string{inputPath, outPath}
	} else {
		outPath = inputPath + ".jpg"
		outMime = "image/jpeg"
		outExt = ".jpg"
		args = []string{"-q", "92", inputPath, outPath}
	}
	if out, runErr := exec.CommandContext(ctx, heifDec, args...).CombinedOutput(); runErr != nil {
		_ = os.Remove(outPath)
		return "", "", "", 0, 0, 0, fmt.Errorf("heif-dec failed: %w (%s)", runErr, strings.TrimSpace(string(out)))
	}
	info, statErr := os.Stat(outPath)
	if statErr != nil {
		return "", "", "", 0, 0, 0, statErr
	}
	if f, openErr := os.Open(outPath); openErr == nil {
		if cfg, _, decErr := image.DecodeConfig(f); decErr == nil {
			width, height = cfg.Width, cfg.Height
		}
		_ = f.Close()
	}
	return outPath, outMime, outExt, width, height, info.Size(), nil
}
