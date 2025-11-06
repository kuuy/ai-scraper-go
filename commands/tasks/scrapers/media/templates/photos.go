package templates

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "fmt"
  "log"
  "strconv"
  "time"

  "github.com/go-redis/redis/v8"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/config"
  mediaRepositories "fantasi.local/ai-scraper/repositories/media"
  scrapersRepositories "fantasi.local/ai-scraper/repositories/scrapers/media"
  templatesRepositories "fantasi.local/ai-scraper/repositories/templates"
)

type PhotosHandler struct {
  Db                       *gorm.DB
  Rdb                      *redis.Client
  Ctx                      context.Context
  Repository               *templatesRepositories.PhotosRepository
  PhotosRepository         *mediaRepositories.PhotosRepository
  ScrapersPhotosRepository *scrapersRepositories.PhotosRepository
}

func NewPhotosCommand() *cli.Command {
  var h PhotosHandler
  return &cli.Command{
    Name:  "photos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = PhotosHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.Repository = &templatesRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScrapersPhotosRepository = &scrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "process",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Process(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *PhotosHandler) Process(limit int) error {
  log.Println(fmt.Sprintf("tasks media photos processing..."))

  photos := h.Repository.Ranking(
    []string{"id", "url", "timestamp"},
    map[string]interface{}{},
    "timestamp",
    -1,
    limit,
  )
  for _, photo := range photos {
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_MEDIA_TEMPLATES_PHOTOS_FLUSH, photo.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      continue
    }

    timestamp := time.Now().UnixMicro()
    if timestamp-photo.Timestamp < 900*1e6 {
      log.Println("waiting for next process")
      mutex.Unlock()
      continue
    }

    if photo.Url != "" {
      hash := sha1.Sum([]byte(photo.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(photo.Url, urlSha1) {
        if err := h.ScrapersPhotosRepository.Download(photo.Url, urlSha1); err != nil {
          log.Println("error", err)
          h.Repository.Update(photo, "status", 3)
          continue
        }
      }
    }

    h.Repository.Update(photo, "status", 2)
    mutex.Unlock()
  }
  return nil
}
