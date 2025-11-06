package commands

import (
  "fantasi.local/ai-scraper/commands/clouds"
  "github.com/urfave/cli/v2"
)

func NewCloudsCommand() *cli.Command {
  return &cli.Command{
    Name:  "clouds",
    Usage: "",
    Subcommands: []*cli.Command{
      clouds.NewMediaCommand(),
    },
  }
}
