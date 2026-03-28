package controllers

import (
    "context"
    "net/http"
    "path/filepath"

    videopb "github.com/niyas/api-gateway/pkg/pb/video"

    "github.com/gin-gonic/gin"
    "google.golang.org/grpc"
)

type VideoController struct {
    client videopb.VideoServiceClient
}

func NewVideoController(conn *grpc.ClientConn) *VideoController {
    return &VideoController{
        client: videopb.NewVideoServiceClient(conn),
    }
}

// POST /videos/upload
func (vc *VideoController) Upload(c *gin.Context) {
    // Get user_id injected by AuthMiddleware
    userID := c.GetString("user_id")

    title := c.PostForm("title")

    // Get the uploaded file
    file, err := c.FormFile("file")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "file is required"})
        return
    }

    filename := filepath.Base(file.Filename)

    // Save the uploaded file to video-service raw storage
    savePath := "../video-service/storage/raw/" + filename
    if err := c.SaveUploadedFile(file, savePath); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to save file"})
        return
    }

    // Notify video-service via gRPC
    resp, err := vc.client.UploadVideo(context.Background(), &videopb.UploadRequest{
        Title:    title,
        Filename: filename,
        UserId:   userID,
    })
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "video_id": resp.VideoId,
        "status":   resp.Status,
        "message":  "Video uploaded! FFmpeg is processing it in the background.",
    })
}

// GET /videos
func (vc *VideoController) List(c *gin.Context) {
    resp, err := vc.client.ListVideos(context.Background(), &videopb.ListRequest{})
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"videos": resp.Videos})
}

// GET /videos/:id
func (vc *VideoController) GetVideo(c *gin.Context) {
    videoID := c.Param("id")

    resp, err := vc.client.GetVideo(context.Background(), &videopb.GetVideoRequest{
        VideoId: videoID,
    })
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "video not found"})
        return
    }

    c.JSON(http.StatusOK, resp)
}