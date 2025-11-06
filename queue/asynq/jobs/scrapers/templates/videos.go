package users

import (
  "encoding/json"
  "fantasi.local/ai-scraper/config"
  "github.com/hibiken/asynq"
)

type Videos struct{}

func (h *Videos) Flush(categoryCode int64) (*asynq.Task, error) {
  payload, err := json.Marshal(FlushPayload{categoryCode})
  if err != nil {
    return nil, err
  }
  return asynq.NewTask(config.ASYNQ_JOBS_SCRAPERS_TEMPLATES_VIDEOS_FLUSH, payload), nil
}
