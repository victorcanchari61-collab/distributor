package sesion

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"encoding/binary"
	"hash"
)

// Las contraseñas usan el formato de PasswordHasher de ASP.NET Identity, así las claves ya guardadas siguen
// sirviendo y las que se guarden desde Go sirven en .NET. Versión 3: PBKDF2 con SHA-512 y 100 000 vueltas.
const (
	iteraciones = 100_000
	largoSal    = 16
	largoClave  = 32
)

// Cifrar devuelve el hash de la contraseña listo para guardar en Usuarios.PasswordHash.
func Cifrar(clave string) (string, error) {
	sal := make([]byte, largoSal)
	if _, err := rand.Read(sal); err != nil {
		return "", err
	}
	derivada, err := pbkdf2.Key(sha512.New, clave, sal, iteraciones, largoClave)
	if err != nil {
		return "", err
	}
	salida := make([]byte, 13, 13+largoSal+largoClave)
	salida[0] = 0x01
	binary.BigEndian.PutUint32(salida[1:], 2) // HMACSHA512
	binary.BigEndian.PutUint32(salida[5:], iteraciones)
	binary.BigEndian.PutUint32(salida[9:], largoSal)
	salida = append(append(salida, sal...), derivada...)
	return base64.StdEncoding.EncodeToString(salida), nil
}

// Coincide comprueba una contraseña contra un hash de Identity (versión 2 o 3).
func Coincide(guardado, clave string) bool {
	datos, err := base64.StdEncoding.DecodeString(guardado)
	if err != nil || len(datos) == 0 {
		return false
	}
	switch datos[0] {
	case 0x00:
		// Versión 2: PBKDF2-SHA1, 1000 vueltas, 16 bytes de sal y 32 de clave.
		if len(datos) != 1+16+32 {
			return false
		}
		return igual(sha1.New, clave, datos[1:17], 1000, datos[17:])
	case 0x01:
		if len(datos) < 13 {
			return false
		}
		prf := binary.BigEndian.Uint32(datos[1:])
		vueltas := int(binary.BigEndian.Uint32(datos[5:]))
		largo := int(binary.BigEndian.Uint32(datos[9:]))
		if largo < 16 || 13+largo >= len(datos) {
			return false
		}
		funciones := map[uint32]func() hash.Hash{0: sha1.New, 1: sha256.New, 2: sha512.New}
		h, ok := funciones[prf]
		if !ok {
			return false
		}
		return igual(h, clave, datos[13:13+largo], vueltas, datos[13+largo:])
	}
	return false
}

func igual(h func() hash.Hash, clave string, sal []byte, vueltas int, esperado []byte) bool {
	derivada, err := pbkdf2.Key(h, clave, sal, vueltas, len(esperado))
	return err == nil && subtle.ConstantTimeCompare(derivada, esperado) == 1
}
