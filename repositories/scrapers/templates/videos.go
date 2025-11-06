package templates

import (
  "bytes"
  "encoding/base64"
  "encoding/json"
  "errors"
  "fmt"
  "io"
  "log"
  "net"
  "net/http"
  "strconv"
  "strings"
  "time"
  "unicode"

  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/models"
  "fantasi.local/ai-scraper/repositories"
  templatesRepositories "fantasi.local/ai-scraper/repositories/templates"
)

type VideosRepository struct {
  Db                   *gorm.DB
  SessionsRepository   *repositories.SessionsRepository
  CategoriesRepository *repositories.CategoriesRepository
  VideosRepository     *templatesRepositories.VideosRepository
}

func (r *VideosRepository) Process(session *models.Session, code int64) (err error) {
  category, err := r.CategoriesRepository.Get(code)
  if err != nil {
    return
  }

  var sessionData *repositories.SessionData
  buf, _ := session.Data.MarshalJSON()
  json.Unmarshal(buf, &sessionData)

  params := map[string]interface{}{}
  params["aiType"] = 2
  params["categoryName"] = category.Name
  params["merchantAcct"] = sessionData.MerchantAccount
  params["pageNo"] = 1
  params["pageSize"] = 99
  params["sortRule"] = 8

  tr := &http.Transport{
    DisableKeepAlives: true,
  }
  tr.DialContext = (&net.Dialer{}).DialContext

  httpClient := &http.Client{
    Transport: tr,
    Timeout:   time.Duration(15) * time.Second,
  }

  timestamp := time.Now().UnixMicro()
  if session.UnblockedAt > timestamp {
    err = errors.New("waiting for scrapper unblock")
    return
  }

  headers := map[string]string{
    "Content-Type": "application/json;charset=UTF-8",
    "User-Agent":   session.Agent,
    "token":        session.Token,
    "macct":        sessionData.MerchantAccount,
    "os":           "2",
    "ver":          "1.1",
  }

  buf, _ = json.Marshal(params)
  log.Println("buf", string(buf))

  url := "https://dghkhjgg65432.vip/front/activity/face/getFaceConfPageList"
  req, _ := http.NewRequest("POST", url, bytes.NewBuffer(buf))
  for key, val := range headers {
    req.Header.Set(key, val)
  }
  resp, err := httpClient.Do(req)
  if err != nil {
    return
  }
  defer resp.Body.Close()

  if resp.StatusCode != http.StatusOK {
    if resp.StatusCode == 401 {
      r.SessionsRepository.Update(session, "status", 0)
    }
    if resp.StatusCode == 429 {
      r.SessionsRepository.Update(session, "unblocked_at", timestamp+900000000)
    }
    err = errors.New(
      fmt.Sprintf(
        "request error: user_id[%d] status[%s] code[%d] cookie[%v]",
        session.UserID,
        resp.Status,
        resp.StatusCode,
        common.GetEnvString("cookie"),
      ),
    )
    return
  }

  body, _ := io.ReadAll(resp.Body)

  encrypted, err := base64.StdEncoding.DecodeString(strings.Trim(string(body), `"`))
  if err != nil {
    return
  }
  content, err := common.Decrypt(encrypted, []byte(common.GetEnvString("AI_SECRET_KEY")))
  if err != nil {
    return
  }
  out := strings.Map(func(r rune) rune {
    if unicode.IsPrint(r) {
      return r
    }
    return -1
  }, string(content))
  var response *PagenateResponse
  err = json.Unmarshal([]byte(out), &response)
  if err != nil {
    return
  }
  if response.Code != 0 {
    err = errors.New(response.Message)
    return
  }
  for _, template := range response.Data.List {
    if _, ok := template["confCode"]; ok {
      templateCode, _ := strconv.ParseInt(template["confCode"].(string), 10, 64)
      templateName := template["templateName"].(string)
      videoUrl := template["aiVideoUrl"].(string)
      coverUrl := template["aiCover"].(string)
      price, _ := strconv.ParseFloat(fmt.Sprintf("%v", template["aiVideoPrice"]), 64)
      usedCount, _ := strconv.Atoi(fmt.Sprintf("%v", template["aiCount"]))
      fakeCount, _ := strconv.Atoi(fmt.Sprintf("%v", template["fakeCount"]))
      hot, _ := strconv.ParseFloat(fmt.Sprintf("%v", template["aiHot"]), 64)
      score, _ := strconv.ParseFloat(fmt.Sprintf("%v", template["aiSort"]), 64)
      createTime, _ := time.Parse("2006-01-02 15:04:05", template["createTime"].(string))
      timestamp = createTime.UnixMicro()
      _, err := r.VideosRepository.Get(templateCode)
      if errors.Is(err, gorm.ErrRecordNotFound) {
        r.VideosRepository.Create(
          templateCode,
          templateName,
          category.ID,
          videoUrl,
          coverUrl,
          price,
          fakeCount,
          usedCount,
          hot,
          score,
          timestamp,
        )
      }
      log.Println("code", templateCode, templateName)
    }
  }

  return
}
