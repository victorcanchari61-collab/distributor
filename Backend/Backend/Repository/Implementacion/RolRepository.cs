using Backend.Data;
using Backend.Models;
using Backend.Repository.Interfaces;
using Microsoft.EntityFrameworkCore;

namespace Backend.Repository.Implementacion;

public class RolRepository : Repository<Rol>, IRolRepository
{
    public RolRepository(AppDbContext context) : base(context)
    {
    }

    public async Task<IEnumerable<Rol>> GetAllConDetalleAsync()
    {
        // Sin Include de usuarios: se cargaban enteros solo para contarlos.
        return await DbSet
            .Include(r => r.Permisos)
            .OrderByDescending(r => r.DelSistema)
            .ThenBy(r => r.Nombre)
            .ToListAsync();
    }

    public async Task<Rol?> GetConPermisosAsync(int id)
    {
        return await DbSet.Include(r => r.Permisos).FirstOrDefaultAsync(r => r.Id == id);
    }

    public async Task<bool> ExistsByNombreAsync(string nombre, int? excludeId = null)
    {
        return await DbSet.AnyAsync(r => r.Nombre == nombre && r.Id != excludeId);
    }

    public async Task<int> ContarUsuariosAsync(int rolId)
    {
        // Los que lo tienen como principal y los que lo tienen ademas de otro.
        return await Context.Usuarios.CountAsync(u => u.RolId == rolId || u.RolesAdicionales.Any(r => r.RolId == rolId));
    }

    public async Task ReemplazarPermisosAsync(int rolId, IEnumerable<RolPermiso> permisos)
    {
        await using var transaction = await Context.Database.BeginTransactionAsync();

        var actuales = await Context.RolPermisos.Where(p => p.RolId == rolId).ToListAsync();
        Context.RolPermisos.RemoveRange(actuales);

        // El horario de lo que se queda marcado no se pierde al guardar la matriz: se pasa a la fila nueva.
        var horarios = actuales
            .Where(a => a.HoraDesde != null || a.HoraHasta != null)
            .ToDictionary(a => (a.Submodulo, a.Accion), a => (a.HoraDesde, a.HoraHasta));
        permisos = permisos.ToList();
        foreach (var p in permisos)
        {
            if (horarios.TryGetValue((p.Submodulo, p.Accion), out var h)) (p.HoraDesde, p.HoraHasta) = h;
        }

        // Que exista la fila ES el permiso: la ausencia significa "sin acceso",
        // asi la tabla no se llena de filas en cero.
        await Context.RolPermisos.AddRangeAsync(permisos);

        await Context.SaveChangesAsync();
        await transaction.CommitAsync();
    }

    public async Task DeleteAsync(Rol rol)
    {
        DbSet.Remove(rol);
        await Context.SaveChangesAsync();
    }

    public async Task<Dictionary<int, int>> ContarUsuariosPorRolAsync() =>
        await Context.Usuarios
            .GroupBy(u => u.RolId)
            .Select(g => new { RolId = g.Key, Cantidad = g.Count() })
            .ToDictionaryAsync(x => x.RolId, x => x.Cantidad);
}
