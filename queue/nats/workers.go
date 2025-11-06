package nats

import (
  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/queue/nats/workers"
)

type Workers struct {
  NatsContext *common.NatsContext
}

func NewWorkers(natsContext *common.NatsContext) *Workers {
  return &Workers{
    NatsContext: natsContext,
  }
}

func (h *Workers) Subscribe() error {
  workers.NewTasks(h.NatsContext).Subscribe()
  return nil
}
