package media

import (
  "bufio"
  "crypto/sha1"
  "encoding/hex"
  "errors"
  "fmt"
  "hash/crc32"
  "io"
  "log"
  "math/rand"
  "os"
  "os/exec"
  "strings"
  "syscall"
  "time"

  "github.com/h2non/filetype"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  models "fantasi.local/ai-scraper/models/media"
)

type VideosRepository struct {
  Db *gorm.DB
}

func (r *VideosRepository) Download(url string, urlSha1 string) (err error) {
  tmppath := fmt.Sprintf(
    "%s/.cache/%d/%d",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    rand.Intn(50),
    rand.Intn(50),
  )
  err = os.MkdirAll(
    tmppath,
    os.ModePerm,
  )
  if err != nil {
    return
  }

  tmpfile := fmt.Sprintf(
    "%s/%s.download",
    tmppath,
    xid.New().String(),
  )
  dst, err := os.Create(tmpfile)
  if err != nil {
    return
  }
  os.Remove(tmpfile)
  defer dst.Close()

  var args []string
  args = append(args, fmt.Sprintf("%s%s", common.GetEnvString("AI_CDN_LINE"), url))
  args = append(args, "-o")
  args = append(args, tmpfile)
  log.Println("args", args)
  cmd := exec.Command("/usr/local/bin/yt-dlp", args...)
  stdout, err := cmd.StdoutPipe()
  cmd.Stderr = cmd.Stdout
  if err != nil {
    os.Remove(tmpfile)
    return
  }
  if err = cmd.Start(); err != nil {
    os.Remove(tmpfile)
    return
  }

  status := 0

  scanner := bufio.NewScanner(stdout)
  for scanner.Scan() {
    content := scanner.Text()
    if strings.Contains(content, "[FixupM3u8]") {
      status = 1
    }
    log.Println(content)
  }

  if status == 0 {
    err = errors.New("video download failed")
    return
  }

  file, err := os.Open(tmpfile)
  if err != nil {
    return
  }
  defer os.Remove(tmpfile)
  defer file.Close()

  hash := sha1.New()
  _, err = io.Copy(hash, file)
  if err != nil {
    return
  }

  log.Println("file downloaded")

  head := make([]byte, 261)
  if _, err = file.ReadAt(head, 0); err != nil {
    return
  }

  kind, _ := filetype.Video(head)
  if kind == filetype.Unknown {
    err = errors.New("unknow filetype")
    return
  }

  info, err := file.Stat()
  if err != nil {
    return
  }

  filehash := hex.EncodeToString(hash.Sum(nil))
  crc32q := crc32.MakeTable(0xD5828281)
  i := crc32.Checksum([]byte(filehash), crc32q)
  localpath := fmt.Sprintf(
    "%s/videos/%d/%d",
    common.GetEnvString("SCRAPER_STORAGE_PATH"),
    i/233%50,
    i/89%50,
  )
  err = os.MkdirAll(localpath, os.ModePerm)
  if err != nil {
    return
  }
  localfile := fmt.Sprintf(
    "%s/%s.mp4",
    localpath,
    filehash,
  )

  if r.IsCorrupted(tmpfile) {
    status = 4
  }

  var video *models.Video
  if err := r.Db.Where("url_sha1=? AND url=?", urlSha1, url).Take(&video).Error; errors.Is(err, gorm.ErrRecordNotFound) {
    video = &models.Video{
      ID:        xid.New().String(),
      Url:       url,
      UrlSha1:   urlSha1,
      Mime:      kind.MIME.Value,
      Size:      info.Size(),
      Node:      common.GetEnvInt("SCRAPER_STORAGE_NODE"),
      Filehash:  filehash,
      Extension: kind.Extension,
      Timestamp: time.Now().UnixMilli(),
      Status:    status,
    }
    var syncedVideo *models.Video
    if err := r.Db.Where("filehash=? AND is_synced=?", filehash, true).Take(&syncedVideo).Error; err == nil {
      video.CloudUrl = syncedVideo.CloudUrl
      video.IsSynced = true
    }
    r.Db.Create(&video)
  }

  if status == 1 {
    os.Rename(tmpfile, localfile)
  }

  return
}

func (r *VideosRepository) IsCorrupted(path string) bool {
  var args []string
  args = append(args, "-v")
  args = append(args, "error")
  args = append(args, "-i")
  args = append(args, path)
  cmd := exec.Command("/usr/bin/ffmpeg", args...)
  stdout, err := cmd.StdoutPipe()
  cmd.Stderr = cmd.Stdout
  if err != nil {
    log.Println("error occurred", err.Error())
    return false
  }
  if err = cmd.Start(); err != nil {
    log.Println("error occurred", err.Error())
    return false
  }
  pid := cmd.Process.Pid
  defer func() {
    syscall.Kill(pid, syscall.SIGKILL)
  }()
  scanner := bufio.NewScanner(stdout)
  for scanner.Scan() {
    content := scanner.Text()
    if strings.Contains(content, "Invalid NAL unit size") {
      return true
    }
  }
  return false
}
