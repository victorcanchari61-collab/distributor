package productos

import (
	"go.laravel.com/web"

	"app/servicios"
	"app/support/errores"
	"app/support/net"
)

func StorePresentacion(r *web.Request) *web.Response {
	var d servicios.PresentacionDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	p, err := servicios.AgregarPresentacion(r, id(r, "id"), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

func UpdatePresentacion(r *web.Request) *web.Response {
	var d servicios.PresentacionDatos
	if err := r.BindInto(&d); err != nil {
		return web.Fail(err)
	}
	p, err := servicios.EditarPresentacion(r, id(r, "presentacionId"), d)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

func DestroyPresentacion(r *web.Request) *web.Response {
	if err := servicios.EliminarPresentacion(r, id(r, "presentacionId")); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// Convertir deja comprobar la conversión sin registrar nada: 2 sacos de 50 → 100 kg.
func Convertir(r *web.Request) *web.Response {
	cantidad := net.DeEntero(1)
	if texto := r.URL.Query().Get("cantidad"); texto != "" {
		if err := cantidad.UnmarshalJSON([]byte(texto)); err != nil {
			return web.Fail(errores.Validar("The value '" + texto + "' is not valid."))
		}
	}
	presentacionID := id(r, "presentacionId")
	enBase, err := servicios.AUnidadBase(r, presentacionID, cantidad)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(struct {
		PresentacionID int64 `json:"presentacionId"`
		Cantidad       any   `json:"cantidad"`
		UnidadBase     any   `json:"unidadBase"`
	}{presentacionID, cantidad, enBase})
}
