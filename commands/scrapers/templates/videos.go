package templates

import (
  "context"
  "errors"
  "fmt"
  "log"
  "strconv"

  "github.com/go-redis/redis/v8"
  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/repositories"
  scrapersRepositories "fantasi.local/ai-scraper/repositories/scrapers/templates"
  templateRepositories "fantasi.local/ai-scraper/repositories/templates"
)

type VideosHandler struct {
  Db                 *gorm.DB
  Rdb                *redis.Client
  Ctx                context.Context
  Repository         *scrapersRepositories.VideosRepository
  SessionsRepository *repositories.SessionsRepository
  VideosRepository   *templateRepositories.VideosRepository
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
      h.Repository = &scrapersRepositories.VideosRepository{
        Db: h.Db,
      }
      h.SessionsRepository = &repositories.SessionsRepository{
        Db: h.Db,
      }
      h.VideosRepository = &templateRepositories.VideosRepository{
        Db: h.Db,
      }
      h.Repository.CategoriesRepository = &repositories.CategoriesRepository{
        Db: h.Db,
      }
      h.Repository.SessionsRepository = h.SessionsRepository
      h.Repository.VideosRepository = h.VideosRepository
      return nil
    },
    Action: func(c *cli.Context) error {
      if c.Args().Get(0) == "" {
        log.Fatal("category code can not be empty")
        return nil
      }
      categoryCode, _ := strconv.ParseInt(c.Args().Get(0), 10, 64)
      if err := h.Process(categoryCode); err != nil {
        return cli.Exit(err.Error(), 1)
      }
      return nil
    },
  }
}

func (h *VideosHandler) Process(categoryCode int64) (err error) {
  log.Println(fmt.Sprintf("ai templates videos process..."))
  session := h.SessionsRepository.Current()
  if session == nil {
    return errors.New("current session is empty")
  }
  return h.Repository.Process(session, categoryCode)
}
