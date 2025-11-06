package templates

import (
  "log"
  "time"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/config"
  "github.com/hibiken/asynq"

  jobs "fantasi.local/ai-scraper/queue/asynq/jobs/scrapers/templates"
  "fantasi.local/ai-scraper/repositories"
)

type VideosTask struct {
  Job                  *jobs.Videos
  AnsqContext          *common.AnsqClientContext
  CategoriesRepository *repositories.CategoriesRepository
}

func NewVideosTask(ansqContext *common.AnsqClientContext) *VideosTask {
  return &VideosTask{
    AnsqContext: ansqContext,
    CategoriesRepository: &repositories.CategoriesRepository{
      Db: ansqContext.Db,
    },
  }
}

func (t *VideosTask) Flush() (err error) {
  log.Println("tasks scrapers templates videos flush")
  categories, err := t.CategoriesRepository.Gets(1)
  if err != nil {
    return
  }
  for _, category := range categories {
    if job, err := t.Job.Flush(category.Code); err == nil {
      t.AnsqContext.Conn.Enqueue(
        job,
        asynq.Queue(config.ASYNQ_QUEUE_SCRAPERS_TEMPLATES),
        asynq.MaxRetry(0),
        asynq.Timeout(5*time.Minute),
      )
    }
  }
  return
}
