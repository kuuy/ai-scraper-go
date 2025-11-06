package scrapers

import (
  "fantasi.local/ai-scraper/common"
  tasks "fantasi.local/ai-scraper/tasks/scrapers/templates"
)

type TemplatesTask struct {
  AnsqContext *common.AnsqClientContext
  VideosTask  *tasks.VideosTask
  PhotosTask  *tasks.PhotosTask
}

func NewTemplatesTask(ansqContext *common.AnsqClientContext) *TemplatesTask {
  return &TemplatesTask{
    AnsqContext: ansqContext,
  }
}

func (t *TemplatesTask) Videos() *tasks.VideosTask {
  if t.VideosTask == nil {
    t.VideosTask = tasks.NewVideosTask(t.AnsqContext)
  }
  return t.VideosTask
}

func (t *TemplatesTask) Photos() *tasks.PhotosTask {
  if t.PhotosTask == nil {
    t.PhotosTask = tasks.NewPhotosTask(t.AnsqContext)
  }
  return t.PhotosTask
}
