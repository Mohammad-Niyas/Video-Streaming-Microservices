package models

import "time"

type Video struct {
    ID        uint      `gorm:"primaryKey;autoIncrement"`
    Title     string    `gorm:"not null"`
    Filename  string    `gorm:"not null"`
    UserID    string    `gorm:"not null"`
    Status    string    `gorm:"default:processing"`
    CreatedAt time.Time
}