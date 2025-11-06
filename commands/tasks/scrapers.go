package tasks

import (
  "fantasi.local/ai-scraper/commands/tasks/scrapers"
  "github.com/urfave/cli/v2"
)

func NewScrapersCommand() *cli.Command {
  return &cli.Command{
    Name:  "scrapers",
    Usage: "",
    Subcommands: []*cli.Command{
      scrapers.NewMediaCommand(),
    },
  }
}
