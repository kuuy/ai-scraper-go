package tasks

import (
  "fantasi.local/ai-scraper/common"
)

type Media struct {
  NatsContext *common.NatsContext
}

func NewMedia(natsContext *common.NatsContext) *Media {
  return &Media{
    NatsContext: natsContext,
  }
}

func (h *Media) Subscribe() error {
  return nil
}
