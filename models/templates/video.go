package templates

import (
  "time"
)

type Video struct {
  ID         string    `gorm:"size:20;primaryKey"`
  Code       int64     `gorm:"not null;uniqueIndex"`
  Name       string    `gorm:"size:50;not null"`
  CategoryID string    `gorm:"size:20;index"`
  Url        string    `gorm:"size:155;not null;"`
  CoverUrl   string    `gorm:"size:155;not null"`
  Price      float64   `gorm:"not null"`
  FakeCount  int       `gorm:"not null"`
  UsedCount  int       `gorm:"not null"`
  Hot        float64   `gorm:"not null"`
  Score      float64   `gorm:"not null"`
  Timestamp  int64     `gorm:"not null;index:idx_ai_templates_videos,priority:1"`
  Status     int       `gorm:"not null;index:idx_ai_templates_videos,priority:2"`
  CreatedAt  time.Time `gorm:"not null"`
  UpdatedAt  time.Time `gorm:"not null"`
}

func (m *Video) TableName() string {
  return "ai_templates_videos"
}
