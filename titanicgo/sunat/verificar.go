package sunat

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"io"
	"strings"
)

// VerificarFirma comprueba la firma enveloped de un XML firmado (por este paquete o por Greenter): que el
// documento no haya cambiado (DigestValue) y que la firma corresponda al certificado que trae.
func VerificarFirma(documento string) error {
	raiz, err := leerArbol(documento)
	if err != nil {
		return err
	}
	padre, firma, ancestros := buscarFirma(raiz, nil)
	if firma == nil {
		return errors.New("el XML no está firmado")
	}
	signedInfo := hijo(firma, "SignedInfo")
	if signedInfo == nil {
		return errors.New("la firma no tiene SignedInfo")
	}
	digest := textoDe(buscarLocal(signedInfo, "DigestValue"))
	valor, err := base64.StdEncoding.DecodeString(textoDe(hijo(firma, "SignatureValue")))
	if err != nil {
		return errors.New("SignatureValue no es base64")
	}
	certDER, err := base64.StdEncoding.DecodeString(textoDe(buscarLocal(firma, "X509Certificate")))
	if err != nil {
		return errors.New("X509Certificate no es base64")
	}
	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return err
	}
	pub, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return errors.New("el certificado no es RSA")
	}

	var heredados []atributo
	for _, a := range append(ancestros, firma) {
		heredados = append(heredados, a.ns...)
	}
	resumenInfo := sha1.Sum([]byte(c14n(signedInfo, heredados)))
	if err := rsa.VerifyPKCS1v15(pub, crypto.SHA1, resumenInfo[:], valor); err != nil {
		return errors.New("la firma no corresponde al certificado")
	}

	sinFirma := padre.hijos
	padre.hijos = nil
	for _, h := range sinFirma {
		if h != firma {
			padre.hijos = append(padre.hijos, h)
		}
	}
	resumen := sha1.Sum([]byte(c14n(raiz, nil)))
	padre.hijos = sinFirma
	if base64.StdEncoding.EncodeToString(resumen[:]) != digest {
		return errors.New("el documento cambió después de firmarse (DigestValue no coincide)")
	}
	return nil
}

func leerArbol(documento string) (*nodo, error) {
	dec := xml.NewDecoder(strings.NewReader(documento))
	var pila []*nodo
	var raiz *nodo
	for {
		tok, err := dec.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			n := &nodo{nombre: nombreCalificado(t.Name)}
			for _, a := range t.Attr {
				switch {
				case a.Name.Space == "xmlns":
					n.ns = append(n.ns, atributo{a.Name.Local, a.Value})
				case a.Name.Space == "" && a.Name.Local == "xmlns":
					n.ns = append(n.ns, atributo{"", a.Value})
				default:
					n.attrs = append(n.attrs, atributo{nombreCalificado(a.Name), a.Value})
				}
			}
			if len(pila) == 0 {
				raiz = n
			} else {
				p := pila[len(pila)-1]
				p.hijos = append(p.hijos, n)
			}
			pila = append(pila, n)
		case xml.EndElement:
			pila = pila[:len(pila)-1]
		case xml.CharData:
			if len(pila) > 0 {
				p := pila[len(pila)-1]
				p.hijos = append(p.hijos, &nodo{texto: string(t)})
			}
		}
	}
	if raiz == nil {
		return nil, errors.New("XML vacío")
	}
	return raiz, nil
}

func nombreCalificado(n xml.Name) string {
	if n.Space == "" {
		return n.Local
	}
	return n.Space + ":" + n.Local
}

func local(nombre string) string {
	if i := strings.IndexByte(nombre, ':'); i >= 0 {
		return nombre[i+1:]
	}
	return nombre
}

func buscarFirma(n *nodo, ancestros []*nodo) (padre, firma *nodo, cadena []*nodo) {
	for _, h := range n.hijos {
		if local(h.nombre) == "Signature" && h.buscarLocal("SignedInfo") != nil {
			return n, h, append(ancestros, n)
		}
		if p, f, c := buscarFirma(h, append(ancestros, n)); f != nil {
			return p, f, c
		}
	}
	return nil, nil, nil
}

func hijo(n *nodo, nombreLocal string) *nodo {
	for _, h := range n.hijos {
		if h.nombre != "" && local(h.nombre) == nombreLocal {
			return h
		}
	}
	return nil
}

func buscarLocal(n *nodo, nombreLocal string) *nodo { return n.buscarLocal(nombreLocal) }

func (n *nodo) buscarLocal(nombreLocal string) *nodo {
	for _, h := range n.hijos {
		if h.nombre != "" && local(h.nombre) == nombreLocal {
			return h
		}
		if r := h.buscarLocal(nombreLocal); r != nil {
			return r
		}
	}
	return nil
}

func textoDe(n *nodo) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	for _, h := range n.hijos {
		if h.nombre == "" {
			b.WriteString(h.texto)
		}
	}
	return strings.TrimSpace(b.String())
}
