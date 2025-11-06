package models

import (
  "time"
)

type Category struct {
  ID        string    `gorm:"size:20;primaryKey"`
  Code      int64     `gorm:"not null;uniqueIndex"`
  Name      string    `gorm:"size:50;not null"`
  ParentID  string    `gorm:"size:20;index"`
  Status    int       `gorm:"not null"`
  CreatedAt time.Time `gorm:"not null"`
  UpdatedAt time.Time `gorm:"not null"`
}

func (m *Category) TableName() string {
  return "ai_categories"
}
