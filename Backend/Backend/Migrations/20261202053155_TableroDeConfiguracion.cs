using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace Backend.Migrations
{
    /// <summary>
    /// Solo datos: el "Resumen" de Configuración. Cada rol que ya ve Usuarios pasa a ver su tablero; dentro, lo de
    /// permisos y auditoría sigue pidiendo Accesos y Auditoría.
    /// </summary>
    public partial class TableroDeConfiguracion : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql(@"
                INSERT IGNORE INTO RolPermisos (RolId, Submodulo, Accion)
                SELECT DISTINCT rp.RolId, 'dashboard.config', 'ver'
                FROM RolPermisos rp
                WHERE rp.Submodulo = 'config.usuarios' AND rp.Accion = 'ver';");
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql("DELETE FROM RolPermisos WHERE Submodulo = 'dashboard.config';");
        }
    }
}
