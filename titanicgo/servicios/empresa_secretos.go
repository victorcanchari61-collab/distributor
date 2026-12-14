package servicios

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"os"
	"strings"
)

// El certificado digital de la empresa lleva la clave privada con la que se firma: en la base va cifrado con
// AES-256-GCM (ProtectorSecretos de .NET, mismo formato "v1:" + base64(nonce|etiqueta|cifrado)), así lo que
// subió .NET se sigue leyendo. La llave sale de FACTURACION_CLAVE_CIFRADO o, si no está, de JWT_KEY: si cambia,
// hay que volver a subir el certificado.

const (
	secretoPrefijo  = "v1:"
	secretoNonce    = 12
	secretoEtiqueta = 16
)

func secretoLlave() []byte {
	semilla := strings.TrimSpace(os.Getenv("FACTURACION_CLAVE_CIFRADO"))
	if semilla == "" {
		semilla = os.Getenv("JWT_KEY")
	}
	if strings.TrimSpace(semilla) == "" {
		return nil
	}
	llave := sha256.Sum256([]byte("certificados|" + semilla))
	return llave[:]
}

func secretoAead() (cipher.AEAD, bool) {
	llave := secretoLlave()
	if llave == nil {
		return nil, false
	}
	bloque, err := aes.NewCipher(llave)
	if err != nil {
		return nil, false
	}
	aead, err := cipher.NewGCM(bloque)
	return aead, err == nil
}

func protegerSecreto(texto string) (string, error) {
	aead, ok := secretoAead()
	if !ok {
		return "", errSinLlaveCifrado
	}
	nonce := make([]byte, secretoNonce)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	sellado := aead.Seal(nil, nonce, []byte(texto), nil) // cifrado|etiqueta
	cifrado, etiqueta := sellado[:len(sellado)-secretoEtiqueta], sellado[len(sellado)-secretoEtiqueta:]
	todo := make([]byte, 0, len(sellado)+secretoNonce)
	todo = append(append(append(todo, nonce...), etiqueta...), cifrado...)
	return secretoPrefijo + base64.StdEncoding.EncodeToString(todo), nil
}

// desprotegerSecreto devuelve el texto original, o false si no se puede leer (otra llave, dato alterado).
func desprotegerSecreto(protegido string) (string, bool) {
	if !strings.HasPrefix(protegido, secretoPrefijo) {
		return "", false
	}
	aead, ok := secretoAead()
	if !ok {
		return "", false
	}
	todo, err := base64.StdEncoding.DecodeString(protegido[len(secretoPrefijo):])
	if err != nil || len(todo) < secretoNonce+secretoEtiqueta {
		return "", false
	}
	nonce, etiqueta, cifrado := todo[:secretoNonce], todo[secretoNonce:secretoNonce+secretoEtiqueta], todo[secretoNonce+secretoEtiqueta:]
	datos, err := aead.Open(nil, nonce, append(append([]byte{}, cifrado...), etiqueta...), nil)
	if err != nil {
		return "", false
	}
	return string(datos), true
}
