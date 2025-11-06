package commands

import (
  "fmt"
  "log"

  "github.com/urfave/cli/v2"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/repositories"
)

type CategoriesHandler struct {
  Db         *gorm.DB
  Repository *repositories.CategoriesRepository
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
      h.Repository = &repositories.CategoriesRepository{
        Db: h.Db,
      }
      return nil
    },
    Subcommands: []*cli.Command{
      {
        Name:  "init",
        Usage: "",
        Action: func(c *cli.Context) error {
          if err := h.Init(); err != nil {
            return cli.Exit(err.Error(), 1)
          }
          return nil
        },
      },
    },
  }
}

func (h *CategoriesHandler) Init() (err error) {
  log.Println(fmt.Sprintf("ai categories apply..."))
  h.Repository.Create(1, "图片", "")
  h.Repository.Create(2, "视频", "")
  return
}
