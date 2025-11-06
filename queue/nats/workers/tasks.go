package workers

import (
  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/queue/nats/workers/tasks"
)

type Tasks struct {
  NatsContext *common.NatsContext
}

func NewTasks(natsContext *common.NatsContext) *Tasks {
  return &Tasks{
    NatsContext: natsContext,
  }
}

func (h *Tasks) Subscribe() error {
  tasks.NewMedia(h.NatsContext).Subscribe()
  return nil
}
