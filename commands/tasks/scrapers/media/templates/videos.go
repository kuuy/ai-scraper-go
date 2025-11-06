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

type VideosHandler struct {
  Db                       *gorm.DB
  Rdb                      *redis.Client
  Ctx                      context.Context
  Repository               *templatesRepositories.VideosRepository
  PhotosRepository         *mediaRepositories.PhotosRepository
  VideosRepository         *mediaRepositories.VideosRepository
  ScrapersPhotosRepository *scrapersRepositories.PhotosRepository
  ScrapersVideosRepository *scrapersRepositories.VideosRepository
}

func NewVideosCommand() *cli.Command {
  var h VideosHandler
  return &cli.Command{
    Name:  "videos",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = VideosHandler{
        Db:  common.NewDB(),
        Rdb: common.NewRedis(),
        Ctx: context.Background(),
      }
      h.Repository = &templatesRepositories.VideosRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.VideosRepository = &mediaRepositories.VideosRepository{
        Db: h.Db,
      }
      h.ScrapersPhotosRepository = &scrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.ScrapersVideosRepository = &scrapersRepositories.VideosRepository{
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

func (h *VideosHandler) Process(limit int) error {
  log.Println(fmt.Sprintf("tasks media videos processing..."))

  videos := h.Repository.Ranking(
    []string{"id", "url", "cover_url", "timestamp"},
    map[string]interface{}{},
    "timestamp",
    -1,
    limit,
  )
  for _, video := range videos {
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_MEDIA_TEMPLATES_VIDEOS_FLUSH, video.ID),
    )
    if !mutex.Lock(15 * time.Minute) {
      continue
    }

    timestamp := time.Now().UnixMicro()
    if timestamp-video.Timestamp < 900*1e6 {
      log.Println("waiting for next process")
      mutex.Unlock()
      continue
    }

    if video.Url != "" {
      hash := sha1.Sum([]byte(video.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.VideosRepository.IsExists(video.Url, urlSha1) {
        if err := h.ScrapersVideosRepository.Download(video.Url, urlSha1); err != nil {
          log.Println("error", err)
          h.Repository.Update(video, "status", 3)
          continue
        }
      }
    }

    if video.CoverUrl != "" {
      hash := sha1.Sum([]byte(video.CoverUrl))
      urlSha1 := hex.EncodeToString(hash[:])
      if !h.PhotosRepository.IsExists(video.CoverUrl, urlSha1) {
        if err := h.ScrapersPhotosRepository.Download(video.CoverUrl, urlSha1); err != nil {
          log.Println("error", err)
          h.Repository.Update(video, "status", 3)
          continue
        }
      }
    }

    h.Repository.Update(video, "status", 2)
    mutex.Unlock()
  }
  return nil
}
