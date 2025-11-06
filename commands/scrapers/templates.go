package scrapers

import (
  "fantasi.local/ai-scraper/commands/scrapers/templates"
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
