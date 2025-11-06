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
        Name:  "flush",
        Usage: "",
        Action: func(c *cli.Context) error {
          limit, _ := strconv.Atoi(c.Args().Get(0))
          if limit < 20 {
            limit = 20
          }
          if err := h.Flush(limit); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *VideosHandler) Flush(limit int) error {
  log.Println(fmt.Sprintf("tasks templates videos flush..."))

  videos := h.Repository.Ranking(
    []string{"id", "url", "cover_url", "timestamp"},
    map[string]interface{}{
      "status": []int{1, 2},
    },
    "timestamp",
    -1,
    limit,
  )
  for _, video := range videos {
    mutex := common.NewMutex(
      h.Rdb,
      h.Ctx,
      fmt.Sprintf(config.LOCKS_TASKS_TEMPLATES_VIDEOS_FLUSH, video.ID),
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

    isSynced := true

    if video.Url != "" {
      hash := sha1.Sum([]byte(video.Url))
      urlSha1 := hex.EncodeToString(hash[:])
      if media, err := h.VideosRepository.Get(video.Url, urlSha1); err == nil && media.Status == 1 {
        if !media.IsSynced {
          isSynced = false
        }
      } else {
        isSynced = false
      }
    }

    if video.CoverUrl != "" {
      hash := sha1.Sum([]byte(video.CoverUrl))
      urlSha1 := hex.EncodeToString(hash[:])
      if media, err := h.PhotosRepository.Get(video.CoverUrl, urlSha1); err == nil && media.Status == 1 {
        if !media.IsSynced {
          isSynced = false
        }
      } else {
        isSynced = false
      }
    }

    if isSynced {
      h.Repository.Update(video, "status", 3)
    }

    mutex.Unlock()
  }
  return nil
}
