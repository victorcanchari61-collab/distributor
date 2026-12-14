package sunat

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"errors"
)

// Firma XMLDSig "enveloped" como la de Greenter (xmldsig 5.0, sobre xmlseclibs): C14N 1.0 inclusiva, SHA-1 y
// RSA-SHA1, Reference URI="" y la firma dentro del ext:ExtensionContent vacío. RSA PKCS#1 v1.5 es determinista,
// así que con el mismo certificado el XML sale idéntico al de api-factu.

const (
	algC14N         = "http://www.w3.org/TR/2001/REC-xml-c14n-20010315"
	algRSASHA1      = "http://www.w3.org/2000/09/xmldsig#rsa-sha1"
	algSHA1         = "http://www.w3.org/2000/09/xmldsig#sha1"
	algEnveloped    = "http://www.w3.org/2000/09/xmldsig#enveloped-signature"
	idFirmaGreenter = "GreenterSign"
)

// firmar inserta la firma en el documento y devuelve el XML final y el DigestValue.
func firmar(raiz *nodo, f *firmante) (string, string, error) {
	contenido := raiz.buscar("ext:ExtensionContent")
	if contenido == nil || len(contenido.hijos) > 0 {
		return "", "", errors.New("el documento no tiene dónde poner la firma")
	}
	resumen := sha1.Sum([]byte(c14n(raiz, nil)))
	digest := base64.StdEncoding.EncodeToString(resumen[:])

	signedInfo := el("ds:SignedInfo",
		tx("ds:CanonicalizationMethod", "", "Algorithm", algC14N),
		tx("ds:SignatureMethod", "", "Algorithm", algRSASHA1),
		el("ds:Reference",
			el("ds:Transforms", tx("ds:Transform", "", "Algorithm", algEnveloped)),
			tx("ds:DigestMethod", "", "Algorithm", algSHA1),
			tx("ds:DigestValue", digest)))
	signedInfo.buscar("ds:Reference").attrs = []atributo{{"URI", ""}}

	resumenInfo := sha1.Sum([]byte(c14n(signedInfo, raiz.ns)))
	valor, err := rsa.SignPKCS1v15(rand.Reader, f.clave, crypto.SHA1, resumenInfo[:])
	if err != nil {
		return "", "", err
	}

	x509Data := el("ds:X509Data")
	for _, der := range f.cadena {
		x509Data.agregar(tx("ds:X509Certificate", base64.StdEncoding.EncodeToString(der)))
	}
	firma := el("ds:Signature",
		signedInfo,
		tx("ds:SignatureValue", base64.StdEncoding.EncodeToString(valor)),
		el("ds:KeyInfo", x509Data))
	firma.attrs = []atributo{{"Id", idFirmaGreenter}}
	contenido.hijos = []*nodo{firma}

	return documentoLibxml(raiz), digest, nil
}
