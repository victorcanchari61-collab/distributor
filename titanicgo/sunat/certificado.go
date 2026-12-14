package sunat

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
	"time"
)

const tamanoMaximoCertificado = 512 * 1024

// Certificado es lo que se sabe de un .pem: de quién es, hasta cuándo vale y qué no cuadra con el RUC.
type Certificado struct {
	Mensaje      string
	Rucs         []string
	Titular      string
	VigenteDesde time.Time
	VigenteHasta time.Time
	Vencido      bool
	HuellaSHA256 string
	Advertencias []string
}

// firmante es la clave privada y la cadena de certificados de un .pem, lista para firmar.
type firmante struct {
	clave  *rsa.PrivateKey
	propio *x509.Certificate
	cadena [][]byte // DER de cada certificado del archivo, en el orden en que vienen
}

// normalizarCertificado acepta el .pem en texto o en base64.
func normalizarCertificado(certificado string) (string, error) {
	contenido := strings.TrimSpace(certificado)
	if strings.Contains(contenido, "-----BEGIN") {
		return contenido + "\n", nil
	}
	pemBytes, err := base64.StdEncoding.DecodeString(contenido)
	if err != nil || !strings.Contains(string(pemBytes), "-----BEGIN") {
		return "", errors.New("El certificado no es válido: envíelo como texto .pem o en base64.")
	}
	return strings.TrimSpace(string(pemBytes)) + "\n", nil
}

func leerFirmante(certificado string) (*firmante, error) {
	texto, err := normalizarCertificado(certificado)
	if err != nil {
		return nil, err
	}
	if len(texto) > tamanoMaximoCertificado {
		return nil, errors.New("El certificado no debe superar los 512 KB.")
	}
	f := &firmante{}
	var claveCruda crypto.PrivateKey
	resto := []byte(texto)
	for {
		var bloque *pem.Block
		bloque, resto = pem.Decode(resto)
		if bloque == nil {
			break
		}
		switch bloque.Type {
		case "CERTIFICATE":
			f.cadena = append(f.cadena, bloque.Bytes)
		case "PRIVATE KEY":
			if claveCruda == nil {
				claveCruda, _ = x509.ParsePKCS8PrivateKey(bloque.Bytes)
			}
		case "RSA PRIVATE KEY":
			if claveCruda == nil {
				if k, err := x509.ParsePKCS1PrivateKey(bloque.Bytes); err == nil {
					claveCruda = k
				}
			}
		}
	}
	if claveCruda == nil {
		return nil, errors.New("El archivo no contiene una clave privada legible. Debe ser un .pem sin contraseña " +
			"(si tiene un .pfx/.p12, conviértalo con: openssl pkcs12 -in cert.pfx -out cert.pem -nodes).")
	}
	clave, ok := claveCruda.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("La clave privada debe ser RSA: SUNAT firma con RSA-SHA1.")
	}
	f.clave = clave
	if len(f.cadena) == 0 {
		return nil, errors.New("El archivo solo trae la clave privada: falta el certificado.")
	}
	for _, der := range f.cadena {
		c, err := x509.ParseCertificate(der)
		if err != nil {
			continue
		}
		if pub, ok := c.PublicKey.(*rsa.PublicKey); ok && pub.Equal(&clave.PublicKey) {
			f.propio = c
			break
		}
	}
	if f.propio == nil {
		return nil, errors.New("La clave privada no corresponde a ninguno de los certificados del archivo.")
	}
	return f, nil
}

// ValidarCertificado revisa un .pem (texto o base64, clave privada sin contraseña + certificado) sin guardarlo.
// ruc puede ir vacío; si viene, se advierte cuando el certificado es de otro RUC. Devuelve error si el archivo no
// sirve para firmar; el mensaje ya viene listo para el usuario.
func ValidarCertificado(ruc, pem string) (Certificado, error) {
	if strings.TrimSpace(pem) == "" {
		return Certificado{}, errors.New("Certificado no válido: No se recibió el certificado.")
	}
	f, err := leerFirmante(pem)
	if err != nil {
		return Certificado{}, fmt.Errorf("Certificado no válido: %s", err.Error())
	}
	return describirCertificado(ruc, f.propio, time.Now()), nil
}

func describirCertificado(ruc string, c *x509.Certificate, ahora time.Time) Certificado {
	huella := sha256.Sum256(c.Raw)
	r := Certificado{
		Rucs:         rucsDelSujeto(c),
		Titular:      valorSujeto(c, "2.5.4.10"),
		VigenteDesde: c.NotBefore.In(zonaLima),
		VigenteHasta: c.NotAfter.In(zonaLima),
		Vencido:      c.NotAfter.Before(ahora),
		HuellaSHA256: hex.EncodeToString(huella[:]),
	}
	if r.Titular == "" {
		r.Titular = valorSujeto(c, "2.5.4.3")
	}
	if ruc != "" && len(r.Rucs) > 0 && !contiene(r.Rucs, ruc) {
		r.Advertencias = append(r.Advertencias, "El certificado pertenece al RUC "+strings.Join(r.Rucs, ", ")+
			" y no al RUC "+ruc+". SUNAT rechazará los comprobantes salvo que ese RUC esté autorizado a firmar por usted.")
	}
	if r.Vencido {
		r.Advertencias = append(r.Advertencias, "El certificado venció el "+r.VigenteHasta.Format("2006-01-02")+".")
	}
	r.Mensaje = "Certificado válido."
	for _, a := range r.Advertencias {
		r.Mensaje += " Advertencia: " + a
	}
	return r
}

func valorSujeto(c *x509.Certificate, oid string) string {
	var valores []string
	for _, n := range c.Subject.Names {
		if n.Type.String() == oid {
			valores = append(valores, fmt.Sprint(n.Value))
		}
	}
	return strings.Join(valores, ", ")
}

// rucsDelSujeto busca RUCs (11 dígitos que empiezan en 10, 15, 16, 17 o 20, sin más dígitos alrededor) en cualquier
// campo del sujeto: cada entidad certificadora los pone en uno distinto (OU, CN, serialNumber, "NTRPE-…").
func rucsDelSujeto(c *x509.Certificate) []string {
	var textos []string
	for _, n := range c.Subject.Names {
		textos = append(textos, fmt.Sprint(n.Value))
	}
	texto := strings.Join(textos, " ")
	var rucs []string
	for i := 0; i < len(texto); {
		if texto[i] < '0' || texto[i] > '9' {
			i++
			continue
		}
		j := i
		for j < len(texto) && texto[j] >= '0' && texto[j] <= '9' {
			j++
		}
		if run := texto[i:j]; len(run) == 11 && strings.Contains("|10|15|16|17|20|", "|"+run[:2]+"|") && !contiene(rucs, run) {
			rucs = append(rucs, run)
		}
		i = j
	}
	return rucs
}

func contiene(lista []string, s string) bool {
	for _, x := range lista {
		if x == s {
			return true
		}
	}
	return false
}
