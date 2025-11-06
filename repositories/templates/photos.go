package templates

import (
  "context"
  "fmt"

  "github.com/go-redis/redis/v8"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/models"
  templatesModels "fantasi.local/ai-scraper/models/templates"
)

type PhotosRepository struct {
  Db  *gorm.DB
  Rdb *redis.Client
  Ctx context.Context
}

func (r *PhotosRepository) Count(conditions map[string]interface{}) int64 {
  var total int64
  query := r.Db.Model(&templatesModels.Photo{})
  if _, ok := conditions["category_code"]; ok {
    subQuery := r.Db.Model(&models.Category{}).Select([]string{"id"})
    subQuery.Where("code=?", conditions["category_code"].(string))
    query.Where("category_id IN(?)", subQuery)
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Count(&total)
  return total
}

func (r *PhotosRepository) Listings(conditions map[string]interface{}, current int, pageSize int) []*templatesModels.Photo {
  var photos []*templatesModels.Photo
  query := r.Db.Select([]string{
    "id",
    "code",
    "name",
    "category_id",
    "url",
    "price",
    "fake_count",
    "used_count",
    "used_count",
    "hot",
    "score",
    "timestamp",
  })
  if _, ok := conditions["category_code"]; ok {
    subQuery := r.Db.Model(&models.Category{}).Select([]string{"id"})
    subQuery.Where("code=?", conditions["category_code"].(string))
    query.Where("category_id IN(?)", subQuery)
  }
  if _, ok := conditions["status"]; ok {
    query.Where("status", conditions["status"].(int))
  } else {
    query.Where("status IN (1,2,3)")
  }
  query.Order("timestamp desc")
  query.Offset((current - 1) * pageSize).Limit(pageSize).Find(&photos)
  return photos
}

func (r *PhotosRepository) Ranking(
  fields []string,
  conditions map[string]interface{},
  sortField string,
  sortType int,
  limit int,
) []*templatesModels.Photo {
  var photos []*templatesModels.Photo
  query := r.Db.Select(fields)
  if _, ok := conditions["ids"]; ok {
    query.Where("id IN ?", conditions["ids"].([]string))
  }
  if _, ok := conditions["timestamp"]; ok {
    if sortType == 1 {
      query.Where("timestamp>?", conditions["timestamp"].(int64))
    } else if sortType == -1 {
      query.Where("timestamp<?", conditions["timestamp"].(int64))
    }
  }
  if _, ok := conditions["status"]; ok {
    switch conditions["status"].(type) {
    case []int:
      query.Where("status IN ?", conditions["status"].([]int))
    default:
      query.Where("status", conditions["status"].(int))
    }
  } else {
    query.Where("status=1")
  }
  if sortType == 1 {
    query.Order(fmt.Sprintf("%v ASC", sortField))
  } else if sortType == -1 {
    query.Order(fmt.Sprintf("%v DESC", sortField))
  }
  query.Limit(limit).Find(&photos)
  return photos
}

func (r *PhotosRepository) Find(id string) (photo *templatesModels.Photo, err error) {
  err = r.Db.First(&photo, "id=?", id).Error
  return
}

func (r *PhotosRepository) Get(code int64) (entity *templatesModels.Photo, err error) {
  err = r.Db.Where("code", code).Take(&entity).Error
  return
}

func (r *PhotosRepository) Create(
  code int64,
  name string,
  categoryID string,
  url string,
  price float64,
  fakeCount int,
  usedCount int,
  hot float64,
  score float64,
  timestamp int64,
) (id string, err error) {
  id = xid.New().String()
  entity := &templatesModels.Photo{
    ID:         id,
    Code:       code,
    Name:       name,
    CategoryID: categoryID,
    Url:        url,
    Price:      price,
    FakeCount:  fakeCount,
    UsedCount:  usedCount,
    Hot:        hot,
    Score:      score,
    Timestamp:  timestamp,
    Status:     1,
  }
  err = r.Db.Create(&entity).Error
  return
}

func (r *PhotosRepository) Update(photo *templatesModels.Photo, column string, value interface{}) (err error) {
  r.Db.Model(&photo).Update(column, value)
  return nil
}

func (r *PhotosRepository) Updates(photo *templatesModels.Photo, values map[string]interface{}) (err error) {
  r.Db.Model(&photo).Updates(values)
  return nil
}
