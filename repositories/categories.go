package repositories

import (
  "fantasi.local/ai-scraper/models"
  "github.com/rs/xid"
  "gorm.io/gorm"
)

type CategoriesRepository struct {
  Db *gorm.DB
}

func (r *CategoriesRepository) Find(id string) (entity *models.Category, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *CategoriesRepository) Get(code int64) (entity *models.Category, err error) {
  err = r.Db.Where("code", code).Take(&entity).Error
  return
}

func (r *CategoriesRepository) Gets(code int64) (entities []*models.Category, err error) {
  var parent *models.Category
  err = r.Db.Where("code", code).Take(&parent).Error
  if err != nil {
    return
  }
  err = r.Db.Where("parent_id", parent.ID).Find(&entities).Error
  return
}

func (r *CategoriesRepository) Create(
  code int64,
  name string,
  parentID string,
) (id string, err error) {
  id = xid.New().String()
  entity := &models.Category{
    ID:       id,
    Code:     code,
    Name:     name,
    ParentID: parentID,
    Status:   1,
  }
  err = r.Db.Create(&entity).Error
  return
}

func (r *CategoriesRepository) Update(category *models.Category, column string, value interface{}) (err error) {
  r.Db.Model(&category).Update(column, value)
  return nil
}

func (r *CategoriesRepository) Updates(category *models.Category, values map[string]interface{}) (err error) {
  r.Db.Model(&category).Updates(values)
  return nil
}
