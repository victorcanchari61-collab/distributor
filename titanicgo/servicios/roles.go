package servicios

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/permisos"
	"app/support/errores"
	"app/support/net"
	"app/tiemporeal"
)

// Roles (RolService en .NET):
//
//   - El nombre no se repite.
//   - Los roles del sistema (Administrador, Vendedor, Almacenero) no se eliminan, pero sí se pueden
//     desactivar, salvo Administrador: sin él activo nadie podría volver a configurar el sistema.
//   - Un rol con usuarios asignados no se elimina; primero hay que moverlos.
//   - Guardar permisos reemplaza la matriz completa del rol.

// rolAdministradorID es el Id sembrado del rol Administrador.
const rolAdministradorID = 1

type RolDatos struct {
	Nombre      string  `json:"nombre"`
	Descripcion *string `json:"descripcion"`
	Activo      bool    `json:"activo"`
}

func (d RolDatos) validar() error {
	return errores.Validar(
		catalogoNoVacio("Nombre", d.Nombre),
		catalogoMaximo("Nombre", d.Nombre, 60),
		catalogoMaximoNulo("Descripcion", d.Descripcion, 250),
	)
}

type PermisoItem struct {
	Submodulo string `json:"submodulo"`
	Accion    string `json:"accion"`
}

type RolPermisosDatos struct {
	Permisos []PermisoItem `json:"permisos"`
}

type RolPermisoRespuesta struct {
	Submodulo string `json:"submodulo"`
	Accion    string `json:"accion"`
}

type RolRespuesta struct {
	ID            int64                 `json:"id"`
	Nombre        string                `json:"nombre"`
	Descripcion   *string               `json:"descripcion"`
	Activo        bool                  `json:"activo"`
	DelSistema    bool                  `json:"delSistema"`
	Protegido     bool                  `json:"protegido"`
	FechaCreacion net.Fecha             `json:"fechaCreacion"`
	Usuarios      int64                 `json:"usuarios"`
	Permisos      []RolPermisoRespuesta `json:"permisos"`
}

// Roles lista los del sistema primero. El conteo es solo de quienes lo tienen como principal, igual que la
// lista de .NET; el de un rol suelto cuenta también a quienes lo tienen además de otro.
func Roles(ctx context.Context) ([]RolRespuesta, error) {
	roles, err := db.Select[models.Rol](ctx, "select * from Roles order by DelSistema desc, Nombre")
	if err != nil {
		return nil, err
	}
	permisosRol, err := db.Select[models.RolPermiso](ctx, "select * from RolPermisos order by RolId, Submodulo, Accion")
	if err != nil {
		return nil, err
	}
	type conteo struct {
		RolID    int64 `db:"RolId"`
		Cantidad int64 `db:"Cantidad"`
	}
	conteos, err := db.Select[conteo](ctx, "select RolId, count(*) as Cantidad from Usuarios group by RolId")
	if err != nil {
		return nil, err
	}
	usuarios := map[int64]int64{}
	for _, c := range conteos {
		usuarios[c.RolID] = c.Cantidad
	}
	porRol := map[int64][]models.RolPermiso{}
	for _, p := range permisosRol {
		porRol[p.RolId] = append(porRol[p.RolId], p)
	}
	lista := make([]RolRespuesta, len(roles))
	for i, r := range roles {
		lista[i] = rolRespuesta(r, porRol[r.ID], usuarios[r.ID])
	}
	return lista, nil
}

func Rol(ctx context.Context, id int64) (RolRespuesta, error) {
	r, err := rolOError(ctx, id)
	if err != nil {
		return RolRespuesta{}, err
	}
	return rolCompleto(ctx, r)
}

func CrearRol(ctx context.Context, d RolDatos) (RolRespuesta, error) {
	if err := d.validar(); err != nil {
		return RolRespuesta{}, err
	}
	if err := rolNombreLibre(ctx, d.Nombre, 0); err != nil {
		return RolRespuesta{}, err
	}
	r := models.Rol{Nombre: d.Nombre, Descripcion: d.Descripcion, Activo: true, FechaCreacion: net.Ahora()}
	if err := model.Create(ctx, &r); err != nil {
		return RolRespuesta{}, err
	}
	resp := rolRespuesta(r, nil, 0)
	tiemporeal.Avisar("roles", "creado", resp)
	return resp, nil
}

func EditarRol(ctx context.Context, id int64, d RolDatos) (RolRespuesta, error) {
	if err := d.validar(); err != nil {
		return RolRespuesta{}, err
	}
	r, err := rolOError(ctx, id)
	if err != nil {
		return RolRespuesta{}, err
	}
	if err := rolNombreLibre(ctx, d.Nombre, id); err != nil {
		return RolRespuesta{}, err
	}
	if r.ID == rolAdministradorID && !d.Activo {
		return RolRespuesta{}, errores.Invalido(
			"El rol Administrador no se puede desactivar: sin él nadie podría configurar el sistema")
	}
	r.Nombre, r.Descripcion, r.Activo = d.Nombre, d.Descripcion, d.Activo
	if err := model.Save(ctx, &r); err != nil {
		return RolRespuesta{}, err
	}
	resp, err := rolCompleto(ctx, r)
	if err != nil {
		return RolRespuesta{}, err
	}
	tiemporeal.Avisar("roles", "actualizado", resp)
	return resp, nil
}

// GuardarPermisosRol reemplaza la matriz del rol. Solo entra lo que el catálogo reconoce, y cualquier acción
// implica poder ver: sin Ver la pantalla no se abre y el permiso quedaría inalcanzable. El horario de lo que
// sigue marcado pasa a la fila nueva.
func GuardarPermisosRol(ctx context.Context, id int64, d RolPermisosDatos) (RolRespuesta, error) {
	if _, err := rolOError(ctx, id); err != nil {
		return RolRespuesta{}, err
	}

	type par struct{ submodulo, accion string }
	var pedidos []par
	vistos := map[par]bool{}
	agregar := func(p par) {
		if !vistos[p] {
			vistos[p] = true
			pedidos = append(pedidos, p)
		}
	}
	for _, p := range d.Permisos {
		if permisos.EsValido(p.Submodulo, p.Accion) {
			agregar(par{p.Submodulo, p.Accion})
		}
	}
	for _, p := range append([]par(nil), pedidos...) {
		agregar(par{p.submodulo, permisos.Ver})
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		actuales, err := db.Select[models.RolPermiso](ctx, "select * from RolPermisos where RolId = ?", id)
		if err != nil {
			return err
		}
		horarios := map[par][2]*net.Hora{}
		for i := range actuales {
			a := actuales[i]
			if a.HoraDesde != nil || a.HoraHasta != nil {
				horarios[par{a.Submodulo, a.Accion}] = [2]*net.Hora{a.HoraDesde, a.HoraHasta}
			}
			if err := model.Delete(ctx, &actuales[i]); err != nil {
				return err
			}
		}
		for _, p := range pedidos {
			fila := models.RolPermiso{RolId: id, Submodulo: p.submodulo, Accion: p.accion}
			if h, ok := horarios[p]; ok {
				fila.HoraDesde, fila.HoraHasta = h[0], h[1]
			}
			if err := model.Create(ctx, &fila); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return RolRespuesta{}, err
	}

	// Sin esto el cambio no se notaría hasta que venciera la caché.
	permisos.OlvidarRol(id)

	r, err := rolOError(ctx, id)
	if err != nil {
		return RolRespuesta{}, err
	}
	usuarios, err := rolContarUsuarios(ctx, id)
	if err != nil {
		return RolRespuesta{}, err
	}
	// Los permisos salen en el orden en que se guardaron, como los devuelve .NET recién guardados.
	filas := make([]models.RolPermiso, len(pedidos))
	for i, p := range pedidos {
		filas[i] = models.RolPermiso{Submodulo: p.submodulo, Accion: p.accion}
	}
	resp := rolRespuesta(r, filas, usuarios)
	tiemporeal.Avisar("roles", "permisos", resp)
	// Las sesiones abiertas escuchan "permisos" para rehacer su menú.
	tiemporeal.Avisar("permisos", "rol", struct {
		RolID int64 `json:"rolId"`
	}{id})
	return resp, nil
}

func EliminarRol(ctx context.Context, id int64) error {
	r, err := rolOError(ctx, id)
	if err != nil {
		return err
	}
	if r.DelSistema {
		return errores.Conflicto("Los roles del sistema no se pueden eliminar")
	}
	usuarios, err := rolContarUsuarios(ctx, id)
	if err != nil {
		return err
	}
	if usuarios > 0 {
		return errores.Conflicto(
			"El rol tiene %d usuario(s) asignado(s). Cámbialos de rol antes de eliminarlo", usuarios)
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		filas, err := db.Select[models.RolPermiso](ctx, "select * from RolPermisos where RolId = ?", id)
		if err != nil {
			return err
		}
		for i := range filas {
			if err := model.Delete(ctx, &filas[i]); err != nil {
				return err
			}
		}
		return model.Delete(ctx, &r)
	})
	if err != nil {
		return err
	}
	permisos.OlvidarRol(id)
	tiemporeal.Avisar("roles", "eliminado", struct {
		ID int64 `json:"id"`
	}{id})
	return nil
}

func rolOError(ctx context.Context, id int64) (models.Rol, error) {
	lista, err := db.Select[models.Rol](ctx, "select * from Roles where Id = ?", id)
	if err != nil {
		return models.Rol{}, err
	}
	if len(lista) == 0 {
		return models.Rol{}, errores.NoEncontrado("Rol no encontrado")
	}
	return lista[0], nil
}

func rolCompleto(ctx context.Context, r models.Rol) (RolRespuesta, error) {
	filas, err := db.Select[models.RolPermiso](ctx, "select * from RolPermisos where RolId = ? order by Submodulo, Accion", r.ID)
	if err != nil {
		return RolRespuesta{}, err
	}
	usuarios, err := rolContarUsuarios(ctx, r.ID)
	if err != nil {
		return RolRespuesta{}, err
	}
	return rolRespuesta(r, filas, usuarios), nil
}

// rolContarUsuarios son los que lo tienen como principal y los que lo tienen además de otro.
func rolContarUsuarios(ctx context.Context, id int64) (int64, error) {
	return db.SelectOne[int64](ctx, `select count(*) from Usuarios u where u.RolId = ?
		or exists (select 1 from UsuarioRoles ur where ur.UsuarioId = u.Id and ur.RolId = ?)`, id, id)
}

func rolNombreLibre(ctx context.Context, nombre string, excepto int64) error {
	n, err := db.SelectOne[int](ctx, "select count(*) from Roles where Nombre = ? and Id <> ?", nombre, excepto)
	if err != nil {
		return err
	}
	if n > 0 {
		return errores.Conflicto("Ya existe un rol con ese nombre")
	}
	return nil
}

func rolRespuesta(r models.Rol, filas []models.RolPermiso, usuarios int64) RolRespuesta {
	lista := make([]RolPermisoRespuesta, len(filas))
	for i, p := range filas {
		lista[i] = RolPermisoRespuesta{Submodulo: p.Submodulo, Accion: p.Accion}
	}
	return RolRespuesta{ID: r.ID, Nombre: r.Nombre, Descripcion: r.Descripcion, Activo: r.Activo,
		DelSistema: r.DelSistema, Protegido: r.ID == rolAdministradorID, FechaCreacion: r.FechaCreacion,
		Usuarios: usuarios, Permisos: lista}
}
