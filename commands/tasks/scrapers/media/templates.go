package media

import (
  "fantasi.local/ai-scraper/commands/tasks/scrapers/media/templates"
  "github.com/urfave/cli/v2"
)

func NewTemplatesCommand() *cli.Command {
  return &cli.Command{
    Name:  "templates",
    Usage: "",
    Subcommands: []*cli.Command{
      templates.NewPhotosCommand(),
      templates.NewVideosCommand(),
    },
  }
}
