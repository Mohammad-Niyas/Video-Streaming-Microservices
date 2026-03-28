package repository

import (
	"github.com/niyas/video-service/models"
	"gorm.io/gorm"
)

type VideoRepository struct {
	DB *gorm.DB
}

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{DB: db}
}

// SaveVideo inserts a new video record
func (r *VideoRepository) SaveVideo(title, filename, userID string) (*models.Video, error) {
	video := &models.Video{
		Title:    title,
		Filename: filename,
		UserID:   userID,
		Status:   "processing",
	}
	result := r.DB.Create(video)
	if result.Error != nil {
		return nil, result.Error
	}
	return video, nil
}

// GetVideoByID fetches a single video by its ID
func (r *VideoRepository) GetVideoByID(id string) (*models.Video, error) {
	var video models.Video
	result := r.DB.Where("id = ?", id).First(&video)
	if result.Error != nil {
		return nil, result.Error
	}
	return &video, nil
}

// ListVideos returns all videos
func (r *VideoRepository) ListVideos() ([]models.Video, error) {
	var videos []models.Video
	result := r.DB.Find(&videos)
	return videos, result.Error
}

// UpdateStatus changes video status to "ready" after FFmpeg finishes
func (r *VideoRepository) UpdateStatus(id string, status string) error {
	return r.DB.Model(&models.Video{}).Where("id = ?", id).Update("status", status).Error
}
