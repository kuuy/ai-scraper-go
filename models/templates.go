package models

import (
  "fantasi.local/ai-scraper/models/templates"
  "gorm.io/gorm"
)

type Templates struct{}

func NewTemplates() *Templates {
  return &Templates{}
}

func (m *Templates) AutoMigrate(db *gorm.DB) error {
  db.AutoMigrate(
    &templates.Photo{},
    &templates.Video{},
  )
  return nil
}
