package tasks

import (
  "log"
  "time"

  "github.com/hibiken/asynq"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/config"
  "fantasi.local/ai-scraper/queue/asynq/jobs"
)

type SessionsTask struct {
  Job         *jobs.Sessions
  AnsqContext *common.AnsqClientContext
}

func NewSessionsTask(ansqContext *common.AnsqClientContext) *SessionsTask {
  return &SessionsTask{
    AnsqContext: ansqContext,
  }
}

func (t *SessionsTask) Flush() (err error) {
  log.Println("tasks sessions flush")
  if job, err := t.Job.Flush(); err == nil {
    t.AnsqContext.Conn.Enqueue(
      job,
      asynq.Queue(config.ASYNQ_QUEUE_SESSIONS),
      asynq.MaxRetry(0),
      asynq.Timeout(5*time.Minute),
    )
  }
  return
}
