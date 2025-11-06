package workers

import (
  "fantasi.local/ai-scraper/common"
  workers "fantasi.local/ai-scraper/queue/asynq/workers/scrapers"
)

type Scrapers struct {
  AnsqContext *common.AnsqServerContext
}

func NewScrapers(ansqContext *common.AnsqServerContext) *Scrapers {
  return &Scrapers{
    AnsqContext: ansqContext,
  }
}

func (h *Scrapers) Register() error {
  workers.NewTemplates(h.AnsqContext).Register()
  return nil
}
