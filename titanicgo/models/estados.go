package models

// Estados y formas de pago que se guardan como texto (las clases estáticas de Models/*.cs en .NET).
const (
	NotaVentaConfirmada = "CONFIRMADA"
	NotaVentaAnulada    = "ANULADA"

	PagoContado = "CONTADO"
	PagoCredito = "CREDITO"

	RecojoPendiente  = "PENDIENTE"
	RecojoVerificado = "VERIFICADO"
	RecojoAnulado    = "ANULADO"
)
