package scrapers

import (
  "errors"
  "fmt"
  "log"
  "strconv"

  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/repositories"
  scrapersRepositories "fantasi.local/ai-scraper/repositories/scrapers"
)

type CategoriesHandler struct {
  Db                 *gorm.DB
  Repository         *scrapersRepositories.CategoriesRepository
  SessionsRepository *repositories.SessionsRepository
}

func NewCategoriesCommand() *cli.Command {
  var h CategoriesHandler
  return &cli.Command{
    Name:  "categories",
    Usage: "",
    Before: func(c *cli.Context) error {
      h = CategoriesHandler{
        Db: common.NewDB(),
      }
      h.Repository = &scrapersRepositories.CategoriesRepository{
        Db: h.Db,
      }
      h.SessionsRepository = &repositories.SessionsRepository{
        Db: h.Db,
      }
      h.Repository.SessionsRepository = h.SessionsRepository
      h.Repository.Repository = &repositories.CategoriesRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "process",
        Usage: "",
        Action: func(c *cli.Context) error {
          if c.Args().Get(0) == "" {
            log.Fatal("ai categories code can not be empty")
            return nil
          }
          code, _ := strconv.ParseInt(c.Args().Get(0), 10, 64)
          if err := h.Process(code); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *CategoriesHandler) Process(code int64) (err error) {
  log.Println(fmt.Sprintf("ai categories apply..."))
  session := h.SessionsRepository.Current()
  if session == nil {
    return errors.New("current session is empty")
  }
  return h.Repository.Process(session, code)
}
