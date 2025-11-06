package templates

import (
  "context"
  "encoding/json"
  "fmt"
  "log"
  "time"

  "github.com/hibiken/asynq"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/config"
  "fantasi.local/ai-scraper/repositories"
  scrapersRepositories "fantasi.local/ai-scraper/repositories/scrapers/templates"
  templateRepositories "fantasi.local/ai-scraper/repositories/templates"
)

type Photos struct {
  AnsqContext        *common.AnsqServerContext
  Repository         *scrapersRepositories.PhotosRepository
  SessionsRepository *repositories.SessionsRepository
}

func NewPhotos(ansqContext *common.AnsqServerContext) *Photos {
  h := &Photos{
    AnsqContext: ansqContext,
  }
  h.Repository = &scrapersRepositories.PhotosRepository{
    Db: h.AnsqContext.Db,
  }
  h.SessionsRepository = &repositories.SessionsRepository{
    Db: h.AnsqContext.Db,
  }
  h.Repository.CategoriesRepository = &repositories.CategoriesRepository{
    Db: h.AnsqContext.Db,
  }
  h.Repository.SessionsRepository = h.SessionsRepository
  h.Repository.PhotosRepository = &templateRepositories.PhotosRepository{
    Db: h.AnsqContext.Db,
  }
  return h
}

func (h *Photos) Flush(ctx context.Context, t *asynq.Task) error {
  var payload FlushPayload
  json.Unmarshal(t.Payload(), &payload)

  mutex := common.NewMutex(
    h.AnsqContext.Rdb,
    h.AnsqContext.Ctx,
    fmt.Sprintf(config.LOCKS_TASKS_SCRAPERS_TEMPLATES_PHOTOS_FLUSH, payload.CategoryCode),
  )
  if !mutex.Lock(30 * time.Second) {
    return nil
  }
  defer mutex.Unlock()

  session := h.SessionsRepository.Current()
  if session == nil {
    log.Println("current session is empty")
    return nil
  }
  h.Repository.Process(session, payload.CategoryCode)
  return nil
}

func (h *Photos) Register() error {
  h.AnsqContext.Mux.HandleFunc(config.ASYNQ_JOBS_SCRAPERS_TEMPLATES_PHOTOS_FLUSH, h.Flush)
  return nil
}
