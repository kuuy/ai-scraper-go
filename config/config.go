package config

const (
  REDIS_KEY_SCRAPER                                 = "ai:scraper"
  REDIS_KEY_CLOUDS_SYNCING_MEDIA_PHOTOS             = "ai:scraper:clouds:syncing:media:photos"
  REDIS_KEY_CLOUDS_SYNCING_MEDIA_VIDEOS             = "ai:scraper:clouds:syncing:media:videos"
  CLOUDS_SYNCING_MEDIA_PHOTOS_LIMIT                 = 200
  CLOUDS_SYNCING_MEDIA_VIDEOS_LIMIT                 = 200
  ASYNQ_QUEUE_SESSIONS                              = "ai:sessions"
  ASYNQ_QUEUE_SCRAPERS_TEMPLATES                    = "ai:scrapers:templates"
  ASYNQ_JOBS_SESSIONS_FLUSH                         = "ai:sessions:flush"
  ASYNQ_JOBS_SCRAPERS_TEMPLATES_PHOTOS_FLUSH        = "ai:scrapers:templates:photos:flush"
  ASYNQ_JOBS_SCRAPERS_TEMPLATES_VIDEOS_FLUSH        = "ai:scrapers:templates:videos:flush"
  LOCKS_TASKS_CLOUDS_MEDIA_PHOTOS_SYNC              = "locks:ai:tasks:clouds:media:photos:sync:%v"
  LOCKS_TASKS_CLOUDS_MEDIA_VIDEOS_SYNC              = "locks:ai:tasks:clouds:media:videos:sync:%v"
  LOCKS_TASKS_CLOUDS_MEDIA_VIDEOS_FIX               = "locks:ai:tasks:clouds:media:videos:fix:%v"
  LOCKS_TASKS_CLOUDS_MEDIA_PHOTOS_NOTIFY            = "locks:ai:tasks:clouds:media:photos:notify:%v"
  LOCKS_TASKS_CLOUDS_MEDIA_VIDEOS_NOTIFY            = "locks:ai:tasks:clouds:media:videos:notify:%v"
  LOCKS_TASKS_TEMPLATES_PHOTOS_FLUSH                = "locks:twitter:tasks:templates:photos:flush:%v"
  LOCKS_TASKS_TEMPLATES_VIDEOS_FLUSH                = "locks:twitter:tasks:templates:videos:flush:%v"
  LOCKS_TASKS_SCRAPERS_TEMPLATES_PHOTOS_FLUSH       = "locks:ai:tasks:scrapers:templates:photos:flush:%v"
  LOCKS_TASKS_SCRAPERS_TEMPLATES_VIDEOS_FLUSH       = "locks:ai:tasks:scrapers:templates:videos:flush:%v"
  LOCKS_TASKS_SCRAPERS_MEDIA_TEMPLATES_PHOTOS_FLUSH = "locks:ai:tasks:scrapers:media:templates:photos:flush:%v"
  LOCKS_TASKS_SCRAPERS_MEDIA_TEMPLATES_VIDEOS_FLUSH = "locks:ai:tasks:scrapers:media:templates:videos:flush:%v"
)
