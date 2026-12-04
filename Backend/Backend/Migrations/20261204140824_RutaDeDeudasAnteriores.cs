using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace Backend.Migrations
{
    /// <inheritdoc />
    public partial class RutaDeDeudasAnteriores : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.AddColumn<int>(
                name: "RutaId",
                table: "DeudasAnteriores",
                type: "int",
                nullable: true);

            migrationBuilder.CreateIndex(
                name: "IX_DeudasAnteriores_RutaId",
                table: "DeudasAnteriores",
                column: "RutaId");

            migrationBuilder.AddForeignKey(
                name: "FK_DeudasAnteriores_Rutas_RutaId",
                table: "DeudasAnteriores",
                column: "RutaId",
                principalTable: "Rutas",
                principalColumn: "Id",
                onDelete: ReferentialAction.SetNull);

            // Los vendedores (quien ve los pedidos solo de sus rutas) ven y cobran las deudas anteriores de sus rutas:
            // mismo "Qué ve" que en Pedidos. La oficina sigue viendo todas.
            migrationBuilder.Sql(@"
                INSERT IGNORE INTO RolPermisos (RolId, Submodulo, Accion)
                SELECT a.RolId, 'finanzas.deudasanteriores', x.Accion
                FROM RolAlcances a
                CROSS JOIN (SELECT 'ver' AS Accion UNION ALL SELECT 'cobrar') x
                WHERE a.Submodulo = 'fact.pedidos' AND a.Alcance = 'misclientes';");
            migrationBuilder.Sql(@"
                INSERT INTO RolAlcances (RolId, Submodulo, Alcance)
                SELECT a.RolId, 'finanzas.deudasanteriores', 'misclientes'
                FROM RolAlcances a
                WHERE a.Submodulo = 'fact.pedidos' AND a.Alcance = 'misclientes'
                  AND NOT EXISTS (SELECT 1 FROM RolAlcances b
                                  WHERE b.RolId = a.RolId AND b.Submodulo = 'finanzas.deudasanteriores');");
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql("DELETE FROM RolAlcances WHERE Submodulo = 'finanzas.deudasanteriores';");
            migrationBuilder.Sql(@"
                DELETE rp FROM RolPermisos rp
                JOIN RolAlcances a ON a.RolId = rp.RolId AND a.Submodulo = 'fact.pedidos' AND a.Alcance = 'misclientes'
                WHERE rp.Submodulo = 'finanzas.deudasanteriores';");

            migrationBuilder.DropForeignKey(
                name: "FK_DeudasAnteriores_Rutas_RutaId",
                table: "DeudasAnteriores");

            migrationBuilder.DropIndex(
                name: "IX_DeudasAnteriores_RutaId",
                table: "DeudasAnteriores");

            migrationBuilder.DropColumn(
                name: "RutaId",
                table: "DeudasAnteriores");
        }
    }
}
