using System;
using Microsoft.EntityFrameworkCore.Metadata;
using Microsoft.EntityFrameworkCore.Migrations;

#nullable disable

namespace Backend.Migrations
{
    /// <inheritdoc />
    public partial class DeudasDelSistemaAnterior : Migration
    {
        /// <inheritdoc />
        protected override void Up(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.CreateTable(
                name: "DeudasAnteriores",
                columns: table => new
                {
                    Id = table.Column<int>(type: "int", nullable: false)
                        .Annotation("MySql:ValueGenerationStrategy", MySqlValueGenerationStrategy.IdentityColumn),
                    Tipo = table.Column<string>(type: "varchar(10)", maxLength: 10, nullable: false)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    OrigenId = table.Column<int>(type: "int", nullable: false),
                    Documento = table.Column<string>(type: "varchar(40)", maxLength: 40, nullable: false)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    Nombre = table.Column<string>(type: "varchar(200)", maxLength: 200, nullable: false)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    Fecha = table.Column<DateTime>(type: "datetime(6)", nullable: false),
                    Vencimiento = table.Column<DateTime>(type: "datetime(6)", nullable: true),
                    Total = table.Column<decimal>(type: "decimal(18,2)", precision: 18, scale: 2, nullable: false),
                    Pagado = table.Column<decimal>(type: "decimal(18,2)", precision: 18, scale: 2, nullable: false),
                    FechaImportacion = table.Column<DateTime>(type: "datetime(6)", nullable: false),
                    ImportadoPorId = table.Column<int>(type: "int", nullable: true)
                },
                constraints: table =>
                {
                    table.PrimaryKey("PK_DeudasAnteriores", x => x.Id);
                })
                .Annotation("MySql:CharSet", "utf8mb4");

            migrationBuilder.CreateTable(
                name: "DeudaAnteriorDetalle",
                columns: table => new
                {
                    Id = table.Column<int>(type: "int", nullable: false)
                        .Annotation("MySql:ValueGenerationStrategy", MySqlValueGenerationStrategy.IdentityColumn),
                    DeudaAnteriorId = table.Column<int>(type: "int", nullable: false),
                    Producto = table.Column<string>(type: "varchar(250)", maxLength: 250, nullable: false)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    Unidad = table.Column<string>(type: "varchar(60)", maxLength: 60, nullable: true)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    Cantidad = table.Column<decimal>(type: "decimal(18,4)", precision: 18, scale: 4, nullable: false),
                    Precio = table.Column<decimal>(type: "decimal(18,4)", precision: 18, scale: 4, nullable: false),
                    Subtotal = table.Column<decimal>(type: "decimal(18,2)", precision: 18, scale: 2, nullable: false)
                },
                constraints: table =>
                {
                    table.PrimaryKey("PK_DeudaAnteriorDetalle", x => x.Id);
                    table.ForeignKey(
                        name: "FK_DeudaAnteriorDetalle_DeudasAnteriores_DeudaAnteriorId",
                        column: x => x.DeudaAnteriorId,
                        principalTable: "DeudasAnteriores",
                        principalColumn: "Id",
                        onDelete: ReferentialAction.Cascade);
                })
                .Annotation("MySql:CharSet", "utf8mb4");

            migrationBuilder.CreateTable(
                name: "DeudaAnteriorPagos",
                columns: table => new
                {
                    Id = table.Column<int>(type: "int", nullable: false)
                        .Annotation("MySql:ValueGenerationStrategy", MySqlValueGenerationStrategy.IdentityColumn),
                    DeudaAnteriorId = table.Column<int>(type: "int", nullable: false),
                    Fecha = table.Column<DateTime>(type: "datetime(6)", nullable: false),
                    Monto = table.Column<decimal>(type: "decimal(18,2)", precision: 18, scale: 2, nullable: false),
                    Metodo = table.Column<string>(type: "varchar(100)", maxLength: 100, nullable: false)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    DelSistemaAnterior = table.Column<bool>(type: "tinyint(1)", nullable: false),
                    MetodoPagoId = table.Column<int>(type: "int", nullable: true),
                    MovimientoCuentaId = table.Column<int>(type: "int", nullable: true),
                    DesdeBoveda = table.Column<bool>(type: "tinyint(1)", nullable: false),
                    Nota = table.Column<string>(type: "varchar(250)", maxLength: 250, nullable: true)
                        .Annotation("MySql:CharSet", "utf8mb4"),
                    UsuarioId = table.Column<int>(type: "int", nullable: true),
                    Anulado = table.Column<bool>(type: "tinyint(1)", nullable: false)
                },
                constraints: table =>
                {
                    table.PrimaryKey("PK_DeudaAnteriorPagos", x => x.Id);
                    table.ForeignKey(
                        name: "FK_DeudaAnteriorPagos_DeudasAnteriores_DeudaAnteriorId",
                        column: x => x.DeudaAnteriorId,
                        principalTable: "DeudasAnteriores",
                        principalColumn: "Id",
                        onDelete: ReferentialAction.Cascade);
                    table.ForeignKey(
                        name: "FK_DeudaAnteriorPagos_MetodosPago_MetodoPagoId",
                        column: x => x.MetodoPagoId,
                        principalTable: "MetodosPago",
                        principalColumn: "Id",
                        onDelete: ReferentialAction.Restrict);
                    table.ForeignKey(
                        name: "FK_DeudaAnteriorPagos_Usuarios_UsuarioId",
                        column: x => x.UsuarioId,
                        principalTable: "Usuarios",
                        principalColumn: "Id",
                        onDelete: ReferentialAction.SetNull);
                })
                .Annotation("MySql:CharSet", "utf8mb4");

            migrationBuilder.CreateIndex(
                name: "IX_DeudaAnteriorDetalle_DeudaAnteriorId",
                table: "DeudaAnteriorDetalle",
                column: "DeudaAnteriorId");

            migrationBuilder.CreateIndex(
                name: "IX_DeudaAnteriorPagos_DeudaAnteriorId",
                table: "DeudaAnteriorPagos",
                column: "DeudaAnteriorId");

            migrationBuilder.CreateIndex(
                name: "IX_DeudaAnteriorPagos_MetodoPagoId",
                table: "DeudaAnteriorPagos",
                column: "MetodoPagoId");

            migrationBuilder.CreateIndex(
                name: "IX_DeudaAnteriorPagos_UsuarioId",
                table: "DeudaAnteriorPagos",
                column: "UsuarioId");

            migrationBuilder.CreateIndex(
                name: "IX_DeudasAnteriores_Tipo_Fecha",
                table: "DeudasAnteriores",
                columns: new[] { "Tipo", "Fecha" });

            migrationBuilder.CreateIndex(
                name: "IX_DeudasAnteriores_Tipo_OrigenId",
                table: "DeudasAnteriores",
                columns: new[] { "Tipo", "OrigenId" },
                unique: true);

            // Es la cartera completa (de todos los clientes, solo con su nombre): la ve quien ya maneja Cuentas por
            // pagar, que es la oficina (Tesorería), y no cada vendedor. Importar y anular quedan para el administrador
            // o para quien se le dé en Accesos.
            migrationBuilder.Sql(@"
                INSERT IGNORE INTO RolPermisos (RolId, Submodulo, Accion)
                SELECT DISTINCT rp.RolId, 'finanzas.deudasanteriores', rp.Accion
                FROM RolPermisos rp
                WHERE rp.Submodulo = 'finanzas.pagar' AND rp.Accion IN ('ver', 'cobrar');");
        }

        /// <inheritdoc />
        protected override void Down(MigrationBuilder migrationBuilder)
        {
            migrationBuilder.Sql("DELETE FROM RolPermisos WHERE Submodulo = 'finanzas.deudasanteriores';");

            migrationBuilder.DropTable(
                name: "DeudaAnteriorDetalle");

            migrationBuilder.DropTable(
                name: "DeudaAnteriorPagos");

            migrationBuilder.DropTable(
                name: "DeudasAnteriores");
        }
    }
}
