package common

import (
  "crypto/rand"
  "crypto/rsa"
)

func EncryptWithPublicKey(message []byte, pub *rsa.PublicKey) (ciphertext []byte, err error) {
  ciphertext = make([]byte, 0, len(message))
  for i := 0; i < len(message); i += 117 {
    var partial []byte
    if i+117 < len(message) {
      partial, err = rsa.EncryptPKCS1v15(rand.Reader, pub, message[i:i+117])
      if err != nil {
        return
      }
    } else {
      partial, err = rsa.EncryptPKCS1v15(rand.Reader, pub, message[i:])
      if err != nil {
        return
      }
    }
    ciphertext = append(ciphertext, partial...)
  }
  return
}
