package controllers

import (
	"context"
	"fmt"

	pb "github.com/niyas/video-service/pkg/pb/proto"
	"github.com/niyas/video-service/repository"
	"github.com/niyas/video-service/service"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type VideoController struct {
	pb.UnimplementedVideoServiceServer
	videoRepo *repository.VideoRepository
}

func NewVideoController(videoRepo *repository.VideoRepository) *VideoController {
	return &VideoController{videoRepo: videoRepo}
}

// UploadVideo saves video metadata and triggers FFmpeg in background
func (c *VideoController) UploadVideo(ctx context.Context, req *pb.UploadRequest) (*pb.UploadResponse, error) {
	// 1. Save video record to database (status = "processing")
	video, err := c.videoRepo.SaveVideo(req.Title, req.Filename, req.UserId)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to save video")
	}

	videoID := fmt.Sprintf("%d", video.ID)

	// 2. Run FFmpeg in background — don't block the gRPC response
	go func() {
		err := service.ProcessVideo(videoID, req.Filename)
		if err != nil {
			// Update status to "failed" if FFmpeg errors
			c.videoRepo.UpdateStatus(videoID, "failed")
			return
		}
		// Update status to "ready" when FFmpeg succeeds
		c.videoRepo.UpdateStatus(videoID, "ready")
	}()

	return &pb.UploadResponse{
		VideoId: videoID,
		Status:  "processing",
	}, nil
}

// GetVideo returns a single video by ID
func (c *VideoController) GetVideo(ctx context.Context, req *pb.GetVideoRequest) (*pb.VideoResponse, error) {
	video, err := c.videoRepo.GetVideoByID(req.VideoId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "video not found")
	}

	return &pb.VideoResponse{
		Id:       fmt.Sprintf("%d", video.ID),
		Title:    video.Title,
		Filename: video.Filename,
		UserId:   video.UserID,
		Status:   video.Status,
	}, nil
}

// ListVideos returns all videos
func (c *VideoController) ListVideos(ctx context.Context, req *pb.ListRequest) (*pb.ListResponse, error) {
	videos, err := c.videoRepo.ListVideos()
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to fetch videos")
	}

	var pbVideos []*pb.VideoResponse
	for _, v := range videos {
		pbVideos = append(pbVideos, &pb.VideoResponse{
			Id:       fmt.Sprintf("%d", v.ID),
			Title:    v.Title,
			Filename: v.Filename,
			UserId:   v.UserID,
			Status:   v.Status,
		})
	}

	return &pb.ListResponse{Videos: pbVideos}, nil
}
