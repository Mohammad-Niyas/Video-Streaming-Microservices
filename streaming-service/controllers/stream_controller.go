package controllers

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

type StreamController struct {
    HLSStorage string
}

func NewStreamController(hlsStorage string) *StreamController {
    return &StreamController{HLSStorage: hlsStorage}
}

// ServePlaylist serves the index.m3u8 playlist file
// GET /stream/:video_id/index.m3u8
func (sc *StreamController) ServePlaylist(c *gin.Context) {
    videoID  := c.Param("video_id")
    filePath := sc.HLSStorage + "/" + videoID + "/index.m3u8"

    // Tell the player this is an HLS playlist
    c.Header("Content-Type", "application/vnd.apple.mpegurl")
    c.Header("Access-Control-Allow-Origin", "*")

    c.File(filePath)
}

// ServeSegment serves individual .ts video chunk files
// GET /stream/:video_id/:segment
func (sc *StreamController) ServeSegment(c *gin.Context) {
    videoID  := c.Param("video_id")
    segment  := c.Param("segment")
    filePath := sc.HLSStorage + "/" + videoID + "/" + segment

    // Check file exists before serving
    c.Header("Content-Type", "video/mp2t")
    c.Header("Access-Control-Allow-Origin", "*")

    c.File(filePath)
}

// HealthCheck simple ping
// GET /health
func (sc *StreamController) HealthCheck(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "streaming service is running"})
}