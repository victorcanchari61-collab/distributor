using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace Backend.Migrations
{
    /// <summary>
    /// Solo datos: los tableros ("Resumen") nuevos de Maestros, DMS, CRM y RR. HH. Cada rol que ya ve el módulo pasa a
    /// ver su tablero, para que nadie tenga que entrar a Accesos a encenderlo. Dentro del tablero, cada bloque sigue
    /// pidiendo el permiso de su propio módulo.
    /// </summary>
    public partial class TablerosDeModulos : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql(@"
                INSERT IGNORE INTO RolPermisos (RolId, Submodulo, Accion)
                SELECT DISTINCT rp.RolId,
                       CASE
                           WHEN rp.Submodulo LIKE 'maestros.%' THEN 'dashboard.maestros'
                           WHEN rp.Submodulo LIKE 'dms.%' THEN 'dashboard.visitas'
                           WHEN rp.Submodulo LIKE 'crm.%' THEN 'dashboard.crm'
                           ELSE 'dashboard.rrhh'
                       END,
                       'ver'
                FROM RolPermisos rp
                WHERE rp.Accion = 'ver'
                  AND rp.Submodulo IN ('maestros.clientes', 'dms.visitas', 'crm.seguimiento', 'crm.caida', 'rrhh.empleados');");
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql(@"
                DELETE FROM RolPermisos
                WHERE Submodulo IN ('dashboard.maestros', 'dashboard.visitas', 'dashboard.crm', 'dashboard.rrhh');");
        }
    }
}
