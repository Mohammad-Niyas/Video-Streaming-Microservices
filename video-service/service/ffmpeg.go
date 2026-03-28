package service

import (
    "fmt"
    "log"
    "os"
    "os/exec"
)

// ProcessVideo converts a raw video file into HLS streaming format using FFmpeg
// Input:  storage/raw/<filename>
// Output: storage/hls/<videoID>/index.m3u8 + .ts segment files
func ProcessVideo(videoID, filename string) error {
    rawPath := fmt.Sprintf("%s/%s", os.Getenv("RAW_STORAGE"), filename)
    hlsDir  := fmt.Sprintf("%s/%s", os.Getenv("HLS_STORAGE"), videoID)

    // Create the output directory for this video
    if err := os.MkdirAll(hlsDir, os.ModePerm); err != nil {
        return fmt.Errorf("failed to create HLS directory: %v", err)
    }

    outputPath := fmt.Sprintf("%s/index.m3u8", hlsDir)

    // FFmpeg command:
    // -i            → input file
    // -codec:v      → video codec (h264)
    // -codec:a      → audio codec (aac)
    // -hls_time     → each segment = 10 seconds
    // -hls_list_size 0 → keep all segments in playlist
    // -f hls        → output format is HLS
    cmd := exec.Command("ffmpeg",
        "-i", rawPath,
        "-codec:v", "libx264",
        "-codec:a", "aac",
        "-hls_time", "10",
        "-hls_list_size", "0",
        "-f", "hls",
        outputPath,
    )

    // Capture FFmpeg output for logging
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    log.Printf("🎬 Processing video %s with FFmpeg...", videoID)

    if err := cmd.Run(); err != nil {
        return fmt.Errorf("FFmpeg failed: %v", err)
    }

    log.Printf("✅ Video %s processed successfully!", videoID)
    return nil
}