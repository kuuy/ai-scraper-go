package tasks

import (
  "fantasi.local/ai-scraper/common"
  tasks "fantasi.local/ai-scraper/tasks/scrapers"
)

type ScrapersTask struct {
  AnsqContext   *common.AnsqClientContext
  TemplatesTask *tasks.TemplatesTask
}

func NewScrapersTask(ansqContext *common.AnsqClientContext) *ScrapersTask {
  return &ScrapersTask{
    AnsqContext: ansqContext,
  }
}

func (t *ScrapersTask) Templates() *tasks.TemplatesTask {
  if t.TemplatesTask == nil {
    t.TemplatesTask = tasks.NewTemplatesTask(t.AnsqContext)
  }
  return t.TemplatesTask
}
