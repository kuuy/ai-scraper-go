package common

import (
  "crypto/aes"
)

func Decrypt(encrypted, key []byte) (decrypted []byte, err error) {
  cipher, err := aes.NewCipher(key)
  if err != nil {
    return
  }
  decrypted = make([]byte, len(encrypted))
  for bs, be := 0, cipher.BlockSize(); bs < len(encrypted); bs, be = bs+cipher.BlockSize(), be+cipher.BlockSize() {
    cipher.Decrypt(decrypted[bs:be], encrypted[bs:be])
  }
  return
}
