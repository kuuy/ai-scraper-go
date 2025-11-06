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

type PhotosTask struct {
  Job                  *jobs.Photos
  AnsqContext          *common.AnsqClientContext
  CategoriesRepository *repositories.CategoriesRepository
}

func NewPhotosTask(ansqContext *common.AnsqClientContext) *PhotosTask {
  return &PhotosTask{
    AnsqContext: ansqContext,
    CategoriesRepository: &repositories.CategoriesRepository{
      Db: ansqContext.Db,
    },
  }
}

func (t *PhotosTask) Flush() (err error) {
  log.Println("tasks scrapers templates photos flush")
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
