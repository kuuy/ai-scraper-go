package scrapers

import (
  "fantasi.local/ai-scraper/common"
  workers "fantasi.local/ai-scraper/queue/asynq/workers/scrapers/templates"
)

type Templates struct {
  AnsqContext *common.AnsqServerContext
}

func NewTemplates(ansqContext *common.AnsqServerContext) *Templates {
  return &Templates{
    AnsqContext: ansqContext,
  }
}

func (h *Templates) Register() error {
  workers.NewPhotos(h.AnsqContext).Register()
  workers.NewVideos(h.AnsqContext).Register()
  return nil
}
