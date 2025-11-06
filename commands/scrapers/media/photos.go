package media

import (
  "context"
  "crypto/sha1"
  "encoding/hex"
  "encoding/json"
  "errors"
  "fmt"
  "log"

  "github.com/go-redis/redis/v8"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/repositories"
  mediaRepositories "fantasi.local/ai-scraper/repositories/media"
  scrapersRepositories "fantasi.local/ai-scraper/repositories/scrapers/media"
)

type PhotosHandler struct {
  Db                 *gorm.DB
  Rdb                *redis.Client
  Ctx                context.Context
  Repository         *scrapersRepositories.PhotosRepository
  SessionsRepository *repositories.SessionsRepository
  PhotosRepository   *mediaRepositories.PhotosRepository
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
      h.Repository = &scrapersRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.PhotosRepository = &mediaRepositories.PhotosRepository{
        Db: h.Db,
      }
      h.SessionsRepository = &repositories.SessionsRepository{
        Db: h.Db,
      }
      return nil
    },
    Action: func(c *cli.Context) error {
      url := c.Args().Get(0)
      if url == "" {
        log.Fatal("photo url can not be empty")
        return nil
      }
      if err := h.Download(url); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *PhotosHandler) Download(url string) (err error) {
  log.Println(fmt.Sprintf("photo %v scrapping...", url))
  hash := sha1.Sum([]byte(url))
  urlSha1 := hex.EncodeToString(hash[:])
  if h.PhotosRepository.IsExists(url, urlSha1) {
    log.Println(fmt.Sprintf("photo %v exists", url))
    return
  }

  session := h.SessionsRepository.Current()
  if session == nil {
    return errors.New("current session is empty")
  }

  var sessionData *repositories.SessionData
  buf, _ := session.Data.MarshalJSON()
  json.Unmarshal(buf, &sessionData)

  return h.Repository.Download(url, urlSha1)
}
