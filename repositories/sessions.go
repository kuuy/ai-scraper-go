package repositories

import (
  "bytes"
  "context"
  "crypto/md5"
  "crypto/rsa"
  "crypto/x509"
  "encoding/base64"
  "encoding/hex"
  "encoding/json"
  "encoding/pem"
  "errors"
  "fmt"
  "io"
  "net"
  "net/http"
  "strings"
  "time"
  "unicode"

  "github.com/nats-io/nats.go"
  "github.com/rs/xid"
  "gorm.io/gorm"

  "fantasi.local/ai-scraper/common"
  "fantasi.local/ai-scraper/models"
)

type SessionsRepository struct {
  Db   *gorm.DB
  Ctx  context.Context
  Nats *nats.Conn
}

func (r *SessionsRepository) Find(id string) (entity *models.Session, err error) {
  err = r.Db.First(&entity, "id=?", id).Error
  return
}

func (r *SessionsRepository) Get(userID int64) (entity *models.Session, err error) {
  err = r.Db.Where("user_id", userID).Take(&entity).Error
  return
}

func (r *SessionsRepository) Apply(
  userID int64,
  token string,
) (session *models.Session, err error) {
  result := r.Db.Where("user_id", userID).Take(&session)
  if errors.Is(result.Error, gorm.ErrRecordNotFound) {
    session = &models.Session{
      ID:     xid.New().String(),
      UserID: userID,
      Node:   common.GetEnvInt("SCRAPER_STORAGE_NODE"),
      Agent:  common.GetEnvString("SCRAPER_AGENT"),
      Token:  token,
      Data:   common.JSONMap(&SessionData{}),
      Status: 1,
    }
    err = r.Db.Create(&session).Error
  } else {
    if session.Status != 1 && session.Status != 2 {
      r.Db.Model(&session).Update("status", 1)
    }
  }
  return
}

func (r *SessionsRepository) Flush(session *models.Session) (err error) {
  var sessionData *SessionData
  buf, _ := session.Data.MarshalJSON()
  json.Unmarshal(buf, &sessionData)

  params := map[string]interface{}{}
  params["merchantAcct"] = sessionData.MerchantAccount
  params["mac"] = sessionData.Uuid
  params["os"] = 1
  params["tips"] = ""
  params["inviteCode"] = ""
  params["agentCode"] = ""

  hash := md5.Sum([]byte(fmt.Sprintf("%s%s1", sessionData.MerchantAccount, sessionData.Uuid)))
  params["tips"] = hex.EncodeToString(hash[:])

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

  var spkiPem = fmt.Sprintf(`-----BEGIN PUBLIC KEY-----
%s
-----END PUBLIC KEY-----`, common.GetEnvString("AI_RSA_PUBLIC_KEY"))
  block, _ := pem.Decode([]byte(spkiPem))
  if block == nil {
    err = errors.New("public key error")
    return
  }
  pub, err := x509.ParsePKIXPublicKey(block.Bytes)
  if err != nil {
    return
  }

  ciphertext, err := common.EncryptWithPublicKey(buf, pub.(*rsa.PublicKey))
  if err != nil {
    return
  }

  payload, _ := json.Marshal(map[string]string{
    "encrypt": base64.StdEncoding.EncodeToString(ciphertext),
  })

  url := "https://dghkhjgg65432.vip/front/cluser/c/user/mac/login"
  req, _ := http.NewRequest("POST", url, bytes.NewBuffer(payload))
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
      r.Update(session, "status", 0)
    }
    if resp.StatusCode == 429 {
      r.Update(session, "unblocked_at", timestamp+900000000)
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
  var response *ApiResponse
  err = json.Unmarshal([]byte(out), &response)
  if err != nil {
    return
  }
  if response.Code != 0 {
    err = errors.New(response.Message)
    return
  }

  if _, ok := response.Data["token"]; ok {
    r.Update(session, "token", response.Data["token"].(string))
  }

  return
}

func (r *SessionsRepository) Current() (session *models.Session) {
  r.Db.Where("node = ? AND status = 1", common.GetEnvInt("SCRAPER_STORAGE_NODE")).Order("timestamp ASC").Take(&session)
  return
}

func (r *SessionsRepository) Update(session *models.Session, column string, value interface{}) (err error) {
  r.Db.Model(&session).Update(column, value)
  return nil
}

func (r *SessionsRepository) Updates(session *models.Session, values map[string]interface{}) (err error) {
  r.Db.Model(&session).Updates(values)
  return nil
}
