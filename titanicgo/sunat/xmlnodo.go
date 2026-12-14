package sunat

import (
	"sort"
	"strings"
)

// nodo es un árbol XML mínimo con dos salidas: la de libxml (DOMDocument::saveXML, que es lo que entrega Greenter)
// y la canónica C14N 1.0 inclusiva, que es la que se firma.
type nodo struct {
	nombre string // nombre calificado; vacío en un nodo de texto
	ns     []atributo
	attrs  []atributo
	hijos  []*nodo
	texto  string
	cdata  bool
}

type atributo struct{ nombre, valor string }

func el(nombre string, hijos ...*nodo) *nodo {
	n := &nodo{nombre: nombre}
	for _, h := range hijos {
		if h != nil {
			n.hijos = append(n.hijos, h)
		}
	}
	return n
}

// tx es un elemento con texto; sin texto queda vacío (<x/>), como cuando Twig imprime un null.
func tx(nombre, texto string, attrs ...string) *nodo {
	n := &nodo{nombre: nombre}
	for i := 0; i+1 < len(attrs); i += 2 {
		n.attrs = append(n.attrs, atributo{attrs[i], attrs[i+1]})
	}
	if texto != "" {
		n.hijos = []*nodo{{texto: texto}}
	}
	return n
}

func cd(nombre, texto string) *nodo {
	return &nodo{nombre: nombre, hijos: []*nodo{{texto: texto, cdata: true}}}
}

// si devuelve el nodo solo si la condición se cumple (el resto de constructores ignora los nil).
func si(cond bool, n func() *nodo) *nodo {
	if cond {
		return n()
	}
	return nil
}

func (n *nodo) agregar(hijos ...*nodo) {
	for _, h := range hijos {
		if h != nil {
			n.hijos = append(n.hijos, h)
		}
	}
}

func (n *nodo) buscar(nombre string) *nodo {
	for _, h := range n.hijos {
		if h.nombre == nombre {
			return h
		}
		if r := h.buscar(nombre); r != nil {
			return r
		}
	}
	return nil
}

// documentoLibxml serializa como DOMDocument::saveXML con la declaración que trae la plantilla de Greenter.
func documentoLibxml(raiz *nodo) string {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="utf-8"?>` + "\n")
	escribirLibxml(&b, raiz)
	b.WriteString("\n")
	return b.String()
}

func escribirLibxml(b *strings.Builder, n *nodo) {
	if n.nombre == "" {
		if n.cdata {
			b.WriteString("<![CDATA[" + strings.ReplaceAll(n.texto, "]]>", "]]]]><![CDATA[>") + "]]>")
		} else {
			b.WriteString(escaparTextoLibxml(n.texto))
		}
		return
	}
	b.WriteString("<" + n.nombre)
	for _, a := range n.ns {
		b.WriteString(" " + nombreNs(a.nombre) + `="` + escaparAtributoLibxml(a.valor) + `"`)
	}
	for _, a := range n.attrs {
		b.WriteString(" " + a.nombre + `="` + escaparAtributoLibxml(a.valor) + `"`)
	}
	if len(n.hijos) == 0 {
		b.WriteString("/>")
		return
	}
	b.WriteString(">")
	for _, h := range n.hijos {
		escribirLibxml(b, h)
	}
	b.WriteString("</" + n.nombre + ">")
}

func nombreNs(prefijo string) string {
	if prefijo == "" {
		return "xmlns"
	}
	return "xmlns:" + prefijo
}

var (
	escTextoLibxml    = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#13;")
	escAtributoLibxml = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "\n", "&#10;", "\r", "&#13;", "\t", "&#9;")
	escTextoC14N      = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\r", "&#xD;")
	escAtributoC14N   = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;", "\t", "&#x9;", "\n", "&#xA;", "\r", "&#xD;")
)

func escaparTextoLibxml(s string) string    { return escTextoLibxml.Replace(s) }
func escaparAtributoLibxml(s string) string { return escAtributoLibxml.Replace(s) }

// c14n canonicaliza n (C14N 1.0 inclusiva, sin comentarios). heredados son los namespaces declarados en los
// ancestros: en la canonicalización de un subárbol (el SignedInfo) se escriben todos en el elemento raíz.
func c14n(n *nodo, heredados []atributo) string {
	var b strings.Builder
	escribirC14N(&b, n, heredados, map[string]string{})
	return b.String()
}

func escribirC14N(b *strings.Builder, n *nodo, pendientes []atributo, escritos map[string]string) {
	if n.nombre == "" {
		b.WriteString(escTextoC14N.Replace(n.texto))
		return
	}
	enAmbito := map[string]string{}
	for _, a := range pendientes {
		enAmbito[a.nombre] = a.valor
	}
	for _, a := range n.ns {
		enAmbito[a.nombre] = a.valor
	}
	var decl []atributo
	for p, v := range enAmbito {
		if ant, ok := escritos[p]; ok && ant == v {
			continue
		}
		if p == "" && v == "" {
			if _, ok := escritos[""]; !ok {
				continue
			}
		}
		decl = append(decl, atributo{p, v})
	}
	sort.Slice(decl, func(i, j int) bool { return decl[i].nombre < decl[j].nombre })
	attrs := append([]atributo(nil), n.attrs...)
	sort.Slice(attrs, func(i, j int) bool { return attrs[i].nombre < attrs[j].nombre })

	b.WriteString("<" + n.nombre)
	for _, a := range decl {
		b.WriteString(" " + nombreNs(a.nombre) + `="` + escAtributoC14N.Replace(a.valor) + `"`)
	}
	for _, a := range attrs {
		b.WriteString(" " + a.nombre + `="` + escAtributoC14N.Replace(a.valor) + `"`)
	}
	b.WriteString(">")
	hijosEscritos := escritos
	if len(decl) > 0 {
		hijosEscritos = make(map[string]string, len(escritos)+len(decl))
		for k, v := range escritos {
			hijosEscritos[k] = v
		}
		for _, a := range decl {
			hijosEscritos[a.nombre] = a.valor
		}
	}
	for _, h := range n.hijos {
		escribirC14N(b, h, nil, hijosEscritos)
	}
	b.WriteString("</" + n.nombre + ">")
}
