package repository

import (
	"context"
	"fmt"
	"math"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/model"
)

type Repo struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repo {
	return &Repo{pool: pool}
}

// ---- Ciudadano ----

func (r *Repo) CreateCiudadano(ctx context.Context, c *model.Ciudadano) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO ciudadano (ayuntamiento_id, nombre, apellidos, email, password_hash, role, telefono, direccion)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`, c.AyuntamientoID, c.Nombre, c.Apellidos, c.Email, c.PasswordHash, c.Role, c.Telefono, c.Direccion).
		Scan(&c.ID, &c.CreatedAt, &c.UpdatedAt)
}

func (r *Repo) GetCiudadanoByEmail(ctx context.Context, email string) (*model.Ciudadano, error) {
	c := &model.Ciudadano{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, ayuntamiento_id, nombre, apellidos, email, password_hash, role,
		       COALESCE(telefono,''), COALESCE(direccion,''), COALESCE(fecha_nacimiento::text,''),
		       created_at, updated_at
		FROM ciudadano WHERE email = $1
	`, email).Scan(&c.ID, &c.AyuntamientoID, &c.Nombre, &c.Apellidos, &c.Email,
		&c.PasswordHash, &c.Role, &c.Telefono, &c.Direccion, &c.FechaNacimiento,
		&c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repo) GetCiudadanoByID(ctx context.Context, id int64) (*model.Ciudadano, error) {
	c := &model.Ciudadano{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, ayuntamiento_id, nombre, apellidos, email, password_hash, role,
		       COALESCE(telefono,''), COALESCE(direccion,''), COALESCE(fecha_nacimiento::text,''),
		       created_at, updated_at
		FROM ciudadano WHERE id = $1
	`, id).Scan(&c.ID, &c.AyuntamientoID, &c.Nombre, &c.Apellidos, &c.Email,
		&c.PasswordHash, &c.Role, &c.Telefono, &c.Direccion, &c.FechaNacimiento,
		&c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *Repo) ListCiudadanos(ctx context.Context, aytoID int64, page, size int) ([]model.Ciudadano, int64, error) {
	offset := page * size
	var total int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano WHERE ayuntamiento_id = $1`, aytoID).Scan(&total)

	rows, err := r.pool.Query(ctx, `
		SELECT id, ayuntamiento_id, nombre, apellidos, email, '', role,
		       COALESCE(telefono,''), COALESCE(direccion,''), COALESCE(fecha_nacimiento::text,''),
		       created_at, updated_at
		FROM ciudadano WHERE ayuntamiento_id = $1
		ORDER BY created_at DESC LIMIT $2 OFFSET $3
	`, aytoID, size, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var cs []model.Ciudadano
	for rows.Next() {
		var c model.Ciudadano
		if err := rows.Scan(&c.ID, &c.AyuntamientoID, &c.Nombre, &c.Apellidos, &c.Email,
			&c.PasswordHash, &c.Role, &c.Telefono, &c.Direccion, &c.FechaNacimiento,
			&c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, 0, err
		}
		cs = append(cs, c)
	}
	return cs, total, nil
}

// ---- Ayuntamiento ----

func (r *Repo) ListAyuntamientos(ctx context.Context) ([]model.Ayuntamiento, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, nombre, cif, COALESCE(email,''), COALESCE(telefono,''), COALESCE(direccion,''), activo, created_at, updated_at
		FROM ayuntamiento WHERE activo = TRUE ORDER BY nombre
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var as []model.Ayuntamiento
	for rows.Next() {
		var a model.Ayuntamiento
		if err := rows.Scan(&a.ID, &a.Nombre, &a.CIF, &a.Email, &a.Telefono, &a.Direccion, &a.Activo, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		as = append(as, a)
	}
	return as, nil
}

func (r *Repo) GetAyuntamientoByID(ctx context.Context, id int64) (*model.Ayuntamiento, error) {
	a := &model.Ayuntamiento{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, nombre, cif, COALESCE(email,''), COALESCE(telefono,''), COALESCE(direccion,''), activo, created_at, updated_at
		FROM ayuntamiento WHERE id = $1
	`, id).Scan(&a.ID, &a.Nombre, &a.CIF, &a.Email, &a.Telefono, &a.Direccion, &a.Activo, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

// ---- Peticion ----

func (r *Repo) CreatePeticion(ctx context.Context, p *model.Peticion) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO peticion (ayuntamiento_id, ciudadano_id, titulo, descripcion_raw, categoria, subcategoria, metadatos)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, votos_positivos, votos_negativos, COALESCE(descripcion_procesada,''), estado, created_at, updated_at
	`, p.AyuntamientoID, p.CiudadanoID, p.Titulo, p.DescripcionRaw, p.Categoria, p.Subcategoria, p.Metadatos).
		Scan(&p.ID, &p.VotosPositivos, &p.VotosNegativos, &p.DescripcionProcesada, &p.Estado, &p.CreatedAt, &p.UpdatedAt)
}

func (r *Repo) GetPeticionByID(ctx context.Context, id int64) (*model.Peticion, error) {
	p := &model.Peticion{}
	err := r.pool.QueryRow(ctx, `
		SELECT p.id, p.ayuntamiento_id, p.ciudadano_id, p.titulo, p.descripcion_raw,
		       COALESCE(p.descripcion_procesada,''), p.categoria, COALESCE(p.subcategoria,''),
		       COALESCE(p.metadatos,'[]'), p.estado, COALESCE(p.status_reason,''),
		       p.votos_positivos, p.votos_negativos,
		       COALESCE(p.latitud,0), COALESCE(p.longitud,0),
		       COALESCE(c.nombre,''), COALESCE(c.apellidos,''),
		       p.created_at, p.updated_at
		FROM peticion p
		LEFT JOIN ciudadano c ON c.id = p.ciudadano_id
		WHERE p.id = $1
	`, id).Scan(&p.ID, &p.AyuntamientoID, &p.CiudadanoID, &p.Titulo, &p.DescripcionRaw,
		&p.DescripcionProcesada, &p.Categoria, &p.Subcategoria, &p.Metadatos,
		&p.Estado, &p.StatusReason, &p.VotosPositivos, &p.VotosNegativos,
		&p.Latitud, &p.Longitud, &p.CiudadanoNombre, &p.CiudadanoApellidos,
		&p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repo) ListPeticiones(ctx context.Context, q model.PetitionListQuery) ([]model.Peticion, int64, error) {
	where := []string{"p.ayuntamiento_id = $1"}
	args := []interface{}{q.AyuntamientoID}
	argIdx := 2

	if q.Categoria != "" {
		where = append(where, fmt.Sprintf("p.categoria = $%d", argIdx))
		args = append(args, q.Categoria)
		argIdx++
	}
	if q.Estado != "" {
		where = append(where, fmt.Sprintf("p.estado = $%d", argIdx))
		args = append(args, q.Estado)
		argIdx++
	}
	if q.CiudadanoID > 0 {
		where = append(where, fmt.Sprintf("p.ciudadano_id = $%d", argIdx))
		args = append(args, q.CiudadanoID)
		argIdx++
	}
	if q.Search != "" {
		where = append(where, fmt.Sprintf("(LOWER(p.titulo) LIKE LOWER($%d) OR LOWER(p.descripcion_raw) LIKE LOWER($%d))", argIdx, argIdx))
		args = append(args, "%"+q.Search+"%")
		argIdx++
	}

	orderBy := "p.created_at DESC"
	if q.SortBy == "votos" {
		orderBy = "(p.votos_positivos - p.votos_negativos) DESC"
	} else if q.SortBy == "antiguas" {
		orderBy = "p.created_at ASC"
	}

	if q.Page < 0 {
		q.Page = 0
	}
	if q.Size <= 0 || q.Size > 100 {
		q.Size = 20
	}
	offset := q.Page * q.Size

	whereClause := strings.Join(where, " AND ")

	var total int64
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM peticion p WHERE %s", whereClause)
	if err := r.pool.QueryRow(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf(`
		SELECT p.id, p.ayuntamiento_id, p.ciudadano_id, p.titulo, p.descripcion_raw,
		       COALESCE(p.descripcion_procesada,''), p.categoria, COALESCE(p.subcategoria,''),
		       COALESCE(p.metadatos,'[]'), p.estado, COALESCE(p.status_reason,''),
		       p.votos_positivos, p.votos_negativos,
		       COALESCE(p.latitud,0), COALESCE(p.longitud,0),
		       COALESCE(c.nombre,''), COALESCE(c.apellidos,''),
		       p.created_at, p.updated_at
		FROM peticion p
		LEFT JOIN ciudadano c ON c.id = p.ciudadano_id
		WHERE %s
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderBy, argIdx, argIdx+1)

	args = append(args, q.Size, offset)

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var ps []model.Peticion
	for rows.Next() {
		var p model.Peticion
		if err := rows.Scan(&p.ID, &p.AyuntamientoID, &p.CiudadanoID, &p.Titulo, &p.DescripcionRaw,
			&p.DescripcionProcesada, &p.Categoria, &p.Subcategoria, &p.Metadatos,
			&p.Estado, &p.StatusReason, &p.VotosPositivos, &p.VotosNegativos,
			&p.Latitud, &p.Longitud, &p.CiudadanoNombre, &p.CiudadanoApellidos,
			&p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, 0, err
		}
		ps = append(ps, p)
	}
	return ps, total, nil
}

func (r *Repo) UpdatePeticionEstado(ctx context.Context, id int64, estado, reason string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE peticion SET estado = $1, status_reason = COALESCE($2, status_reason), updated_at = NOW()
		WHERE id = $3
	`, estado, reason, id)
	return err
}

func (r *Repo) UpdatePeticionProcesada(ctx context.Context, id int64, procesada string) error {
	_, err := r.pool.Exec(ctx, `UPDATE peticion SET descripcion_procesada = $1, updated_at = NOW() WHERE id = $2`, procesada, id)
	return err
}

func (r *Repo) GetStats(ctx context.Context, aytoID int64) (*model.StatsResponse, error) {
	stats := &model.StatsResponse{}

	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM peticion WHERE ayuntamiento_id = $1`, aytoID).Scan(&stats.TotalPeticiones)

	rows, err := r.pool.Query(ctx, `
		SELECT COALESCE(categoria,'otros') as cat, COUNT(*) as cnt,
		       COALESCE(SUM(votos_positivos),0) as vp, COALESCE(SUM(votos_negativos),0) as vn
		FROM peticion WHERE ayuntamiento_id = $1
		GROUP BY cat ORDER BY cnt DESC
	`, aytoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var cs model.CategoriaStats
		if err := rows.Scan(&cs.Categoria, &cs.Cantidad, &cs.VotosPositivos, &cs.VotosNegativos); err != nil {
			return nil, err
		}
		stats.PorCategoria = append(stats.PorCategoria, cs)
	}
	if stats.PorCategoria == nil {
		stats.PorCategoria = []model.CategoriaStats{}
	}

	rows2, err := r.pool.Query(ctx, `
		SELECT COALESCE(estado,'PENDIENTE'), COUNT(*) FROM peticion
		WHERE ayuntamiento_id = $1 GROUP BY estado ORDER BY estado
	`, aytoID)
	if err != nil {
		return nil, err
	}
	defer rows2.Close()
	for rows2.Next() {
		var es model.EstadoStats
		if err := rows2.Scan(&es.Estado, &es.Cantidad); err != nil {
			return nil, err
		}
		stats.PorEstado = append(stats.PorEstado, es)
	}
	if stats.PorEstado == nil {
		stats.PorEstado = []model.EstadoStats{}
	}

	return stats, nil
}

// ---- Voto ----

func (r *Repo) UpsertVoto(ctx context.Context, peticionID, ciudadanoID int64, tipo string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO voto (peticion_id, ciudadano_id, tipo) VALUES ($1, $2, $3)
		ON CONFLICT (peticion_id, ciudadano_id) DO UPDATE SET tipo = $3, created_at = NOW()
	`, peticionID, ciudadanoID, tipo)
	return err
}

func (r *Repo) GetVoto(ctx context.Context, peticionID, ciudadanoID int64) (*model.Voto, error) {
	v := &model.Voto{}
	err := r.pool.QueryRow(ctx, `SELECT id, peticion_id, ciudadano_id, tipo, created_at FROM voto WHERE peticion_id = $1 AND ciudadano_id = $2`,
		peticionID, ciudadanoID).
		Scan(&v.ID, &v.PeticionID, &v.CiudadanoID, &v.Tipo, &v.CreatedAt)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (r *Repo) RecalcularVotos(ctx context.Context, peticionID int64) (up, down int, err error) {
	err = r.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(CASE WHEN tipo='UP' THEN 1 ELSE 0 END),0),
		       COALESCE(SUM(CASE WHEN tipo='DOWN' THEN 1 ELSE 0 END),0)
		FROM voto WHERE peticion_id = $1
	`, peticionID).Scan(&up, &down)
	if err != nil {
		return 0, 0, err
	}
	_, err = r.pool.Exec(ctx, `UPDATE peticion SET votos_positivos = $1, votos_negativos = $2, updated_at = NOW() WHERE id = $3`,
		up, down, peticionID)
	return up, down, err
}

// ---- Comentario ----

func (r *Repo) CreateComentario(ctx context.Context, peticionID, ciudadanoID int64, texto string) (*model.Comentario, error) {
	c := &model.Comentario{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO comentario (peticion_id, ciudadano_id, texto) VALUES ($1, $2, $3)
		RETURNING id, peticion_id, ciudadano_id, texto, created_at
	`, peticionID, ciudadanoID, texto).
		Scan(&c.ID, &c.PeticionID, &c.CiudadanoID, &c.Texto, &c.CreatedAt)
	return c, err
}

func (r *Repo) ListComentarios(ctx context.Context, peticionID int64) ([]model.Comentario, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT cm.id, cm.peticion_id, cm.ciudadano_id, cm.texto, cm.created_at,
		       COALESCE(c.nombre||' '||c.apellidos, 'Usuario') as nombre
		FROM comentario cm
		LEFT JOIN ciudadano c ON c.id = cm.ciudadano_id
		WHERE cm.peticion_id = $1
		ORDER BY cm.created_at ASC
	`, peticionID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cs []model.Comentario
	for rows.Next() {
		var c model.Comentario
		if err := rows.Scan(&c.ID, &c.PeticionID, &c.CiudadanoID, &c.Texto, &c.CreatedAt, &c.CiudadanoNombre); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, nil
}

// ---- ActivityLog ----

func (r *Repo) LogActivity(ctx context.Context, aytoID, ciudadanoID int64, accion, detalle string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO activity_log (ayuntamiento_id, ciudadano_id, accion, detalle)
		VALUES ($1, $2, $3, $4)
	`, aytoID, ciudadanoID, accion, detalle)
	return err
}

func (r *Repo) ListActivityLog(ctx context.Context, aytoID int64, limit int) ([]model.ActivityLog, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, ayuntamiento_id, ciudadano_id, accion, COALESCE(detalle,''), created_at
		FROM activity_log WHERE ayuntamiento_id = $1
		ORDER BY created_at DESC LIMIT $2
	`, aytoID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []model.ActivityLog
	for rows.Next() {
		var l model.ActivityLog
		if err := rows.Scan(&l.ID, &l.AyuntamientoID, &l.CiudadanoID, &l.Accion, &l.Detalle, &l.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, l)
	}
	return logs, nil
}

// ---- Admin ----

func (r *Repo) GetAdminDashboard(ctx context.Context, aytoID int64) (*model.AdminDashboard, error) {
	d := &model.AdminDashboard{}

	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano WHERE ayuntamiento_id = $1`, aytoID).Scan(&d.TotalCiudadanos)
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM peticion WHERE ayuntamiento_id = $1`, aytoID).Scan(&d.TotalPeticiones)

	estRows, err := r.pool.Query(ctx, `SELECT estado, COUNT(*) FROM peticion WHERE ayuntamiento_id = $1 GROUP BY estado`, aytoID)
	if err == nil {
		defer estRows.Close()
		for estRows.Next() {
			var es model.EstadoStats
			estRows.Scan(&es.Estado, &es.Cantidad)
			d.PeticionesPorEstado = append(d.PeticionesPorEstado, es)
		}
	}
	if d.PeticionesPorEstado == nil {
		d.PeticionesPorEstado = []model.EstadoStats{}
	}

	catRows, err := r.pool.Query(ctx, `SELECT COALESCE(categoria,'otros'), COUNT(*) FROM peticion WHERE ayuntamiento_id = $1 GROUP BY categoria ORDER BY COUNT(*) DESC`, aytoID)
	if err == nil {
		defer catRows.Close()
		for catRows.Next() {
			var cs model.CategoriaStats
			catRows.Scan(&cs.Categoria, &cs.Cantidad)
			d.PeticionesPorCategoria = append(d.PeticionesPorCategoria, cs)
		}
	}
	if d.PeticionesPorCategoria == nil {
		d.PeticionesPorCategoria = []model.CategoriaStats{}
	}

	topRows, err := r.pool.Query(ctx, `
		SELECT p.id, p.ayuntamiento_id, p.ciudadano_id, p.titulo, p.descripcion_raw, '', p.categoria,
		       '', '[]', p.estado, '', p.votos_positivos, p.votos_negativos, 0, 0,
		       COALESCE(c.nombre,''), COALESCE(c.apellidos,''), p.created_at, p.updated_at
		FROM peticion p LEFT JOIN ciudadano c ON c.id = p.ciudadano_id
		WHERE p.ayuntamiento_id = $1
		ORDER BY (p.votos_positivos - p.votos_negativos) DESC LIMIT 5
	`, aytoID)
	if err == nil {
		defer topRows.Close()
		for topRows.Next() {
			var p model.Peticion
			topRows.Scan(&p.ID, &p.AyuntamientoID, &p.CiudadanoID, &p.Titulo, &p.DescripcionRaw,
				&p.DescripcionProcesada, &p.Categoria, &p.Subcategoria, &p.Metadatos,
				&p.Estado, &p.StatusReason, &p.VotosPositivos, &p.VotosNegativos,
				&p.Latitud, &p.Longitud, &p.CiudadanoNombre, &p.CiudadanoApellidos,
				&p.CreatedAt, &p.UpdatedAt)
			d.TopVotadas = append(d.TopVotadas, p)
		}
	}
	if d.TopVotadas == nil {
		d.TopVotadas = []model.Peticion{}
	}

	return d, nil
}

// ---- Presupuesto ----

func (r *Repo) GetPresupuesto(ctx context.Context, aytoID int64, anio int) (*model.Presupuesto, []model.AsignacionPresupuesto, error) {
	pr := &model.Presupuesto{}
	err := r.pool.QueryRow(ctx, `SELECT id, ayuntamiento_id, anio, total, created_at FROM presupuesto WHERE ayuntamiento_id = $1 AND anio = $2`,
		aytoID, anio).Scan(&pr.ID, &pr.AyuntamientoID, &pr.Anio, &pr.Total, &pr.CreatedAt)
	if err != nil {
		return nil, nil, err
	}

	rows, err := r.pool.Query(ctx, `SELECT id, presupuesto_id, categoria, monto, COALESCE(descripcion,'') FROM asignacion_presupuesto WHERE presupuesto_id = $1`, pr.ID)
	if err != nil {
		return pr, nil, err
	}
	defer rows.Close()

	var asigs []model.AsignacionPresupuesto
	for rows.Next() {
		var a model.AsignacionPresupuesto
		rows.Scan(&a.ID, &a.PresupuestoID, &a.Categoria, &a.Monto, &a.Descripcion)
		asigs = append(asigs, a)
	}
	return pr, asigs, nil
}

// ---- ImprovementLog ----

func (r *Repo) CreateImprovementLog(ctx context.Context, log *model.ImprovementLog) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO improvement_log (ayuntamiento_id, titulo, texto) VALUES ($1, $2, $3)
		RETURNING id, created_at
	`, log.AyuntamientoID, log.Titulo, log.Texto).Scan(&log.ID, &log.CreatedAt)
}

func (r *Repo) ListImprovementLog(ctx context.Context, aytoID int64) ([]model.ImprovementLog, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, ayuntamiento_id, titulo, COALESCE(texto,''), created_at
		FROM improvement_log WHERE ayuntamiento_id = $1 ORDER BY created_at DESC`, aytoID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var logs []model.ImprovementLog
	for rows.Next() {
		var l model.ImprovementLog
		rows.Scan(&l.ID, &l.AyuntamientoID, &l.Titulo, &l.Texto, &l.CreatedAt)
		logs = append(logs, l)
	}
	return logs, nil
}

// ---- Provincia ----

func (r *Repo) ListProvincias(ctx context.Context) ([]model.Provincia, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, nombre, created_at FROM provincia ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ps []model.Provincia
	for rows.Next() {
		var p model.Provincia
		if err := rows.Scan(&p.ID, &p.Nombre, &p.CreatedAt); err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	return ps, nil
}

// ---- Municipio ----

func (r *Repo) SearchMunicipios(ctx context.Context, query, provinciaID string) ([]model.Municipio, error) {
	var where string
	var args []interface{}
	argIdx := 1

	if query != "" {
		where = fmt.Sprintf("m.nombre ILIKE $%d", argIdx)
		args = append(args, "%"+query+"%")
		argIdx++
	}
	if provinciaID != "" {
		if where != "" {
			where += " AND "
		}
		where = fmt.Sprintf("m.provincia_id = $%d", argIdx)
		args = append(args, provinciaID)
		argIdx++
	}

	sql := `SELECT m.id, m.provincia_id, m.nombre, m.created_at FROM municipio m`
	if where != "" {
		sql += " WHERE " + where
	}
	sql += " ORDER BY m.nombre LIMIT 50"

	rows, err := r.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ms []model.Municipio
	for rows.Next() {
		var m model.Municipio
		if err := rows.Scan(&m.ID, &m.ProvinciaID, &m.Nombre, &m.CreatedAt); err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, nil
}

func (r *Repo) GetProvinciaByID(ctx context.Context, id string) (*model.Provincia, error) {
	p := &model.Provincia{}
	err := r.pool.QueryRow(ctx, `SELECT id, nombre, created_at FROM provincia WHERE id = $1`, id).
		Scan(&p.ID, &p.Nombre, &p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *Repo) ListMunicipiosByProvincia(ctx context.Context, provinciaID string) ([]model.Municipio, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, provincia_id, nombre, created_at FROM municipio WHERE provincia_id = $1 ORDER BY nombre`, provinciaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ms []model.Municipio
	for rows.Next() {
		var m model.Municipio
		if err := rows.Scan(&m.ID, &m.ProvinciaID, &m.Nombre, &m.CreatedAt); err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, nil
}

// ---- Super Admin ----

func (r *Repo) ListAllAyuntamientos(ctx context.Context) ([]model.Ayuntamiento, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, nombre, cif, COALESCE(email,''), COALESCE(telefono,''), COALESCE(direccion,''), activo, created_at, updated_at FROM ayuntamiento ORDER BY nombre`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var as []model.Ayuntamiento
	for rows.Next() {
		var a model.Ayuntamiento
		if err := rows.Scan(&a.ID, &a.Nombre, &a.CIF, &a.Email, &a.Telefono, &a.Direccion, &a.Activo, &a.CreatedAt, &a.UpdatedAt); err != nil {
			return nil, err
		}
		as = append(as, a)
	}
	return as, nil
}

func (r *Repo) CreateAyuntamiento(ctx context.Context, a *model.Ayuntamiento) error {
	return r.pool.QueryRow(ctx, `
		INSERT INTO ayuntamiento (nombre, cif, email, telefono, direccion) VALUES ($1, $2, $3, $4, $5)
		RETURNING id, activo, created_at, updated_at
	`, a.Nombre, a.CIF, a.Email, a.Telefono, a.Direccion).Scan(&a.ID, &a.Activo, &a.CreatedAt, &a.UpdatedAt)
}

func (r *Repo) UpdateAyuntamiento(ctx context.Context, a *model.Ayuntamiento) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE ayuntamiento SET nombre=COALESCE(NULLIF($1,''),nombre), cif=COALESCE(NULLIF($2,''),cif),
		       email=COALESCE(NULLIF($3,''),email), telefono=$4, activo=COALESCE($5,activo), updated_at=NOW()
		WHERE id=$6
	`, a.Nombre, a.CIF, a.Email, a.Telefono, a.Activo, a.ID)
	return err
}

func (r *Repo) CountAdmins(ctx context.Context, aytoID int64) (int, error) {
	var c int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano WHERE ayuntamiento_id=$1 AND role='admin'`, aytoID).Scan(&c)
	return c, err
}

func (r *Repo) CountCiudadanos(ctx context.Context, aytoID int64) (int, error) {
	var c int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano WHERE ayuntamiento_id=$1 AND role='ciudadano'`, aytoID).Scan(&c)
	return c, err
}

func (r *Repo) AllCiudadanos(ctx context.Context) ([]model.Ciudadano, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, ayuntamiento_id, nombre, apellidos, email, '', role, COALESCE(telefono,''), COALESCE(direccion,''), COALESCE(fecha_nacimiento::text,''), created_at, updated_at FROM ciudadano ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cs []model.Ciudadano
	for rows.Next() {
		var c model.Ciudadano
		if err := rows.Scan(&c.ID, &c.AyuntamientoID, &c.Nombre, &c.Apellidos, &c.Email, &c.PasswordHash, &c.Role, &c.Telefono, &c.Direccion, &c.FechaNacimiento, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, nil
}

func (r *Repo) UpdateUserRole(ctx context.Context, userID int64, role string) error {
	_, err := r.pool.Exec(ctx, `UPDATE ciudadano SET role=$1, updated_at=NOW() WHERE id=$2`, role, userID)
	return err
}

func (r *Repo) DeleteCiudadano(ctx context.Context, id int64) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM ciudadano WHERE id=$1`, id)
	return err
}

func (r *Repo) GlobalStats(ctx context.Context) (map[string]int64, error) {
	stats := make(map[string]int64)
	var totalAyuntamientos int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ayuntamiento`).Scan(&totalAyuntamientos)
	stats["total_ayuntamientos"] = totalAyuntamientos
	var activos int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ayuntamiento WHERE activo=true`).Scan(&activos)
	stats["ayuntamientos_activos"] = activos
	stats["ayuntamientos_inactivos"] = totalAyuntamientos - activos
	var totalCiudadanos int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano`).Scan(&totalCiudadanos)
	stats["total_ciudadanos"] = totalCiudadanos
	var totalAdmins int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano WHERE role='admin'`).Scan(&totalAdmins)
	stats["total_admins"] = totalAdmins
	var totalSuper int64
	r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM ciudadano WHERE role='super_admin'`).Scan(&totalSuper)
	stats["total_super_admins"] = totalSuper
	return stats, nil
}

// ---- Health ----
func (r *Repo) Ping(ctx context.Context) error {
	return r.pool.QueryRow(ctx, `SELECT 1`).Scan(nil)
}

// Helper
func intPtr(i int) *int {
	return &i
}

func (r *Repo) PageResponse(items interface{}, total int64, page, size int) *model.PageResponse {
	totalPages := int(math.Ceil(float64(total) / float64(size)))
	return &model.PageResponse{
		Content:       items,
		TotalPages:    totalPages,
		TotalElements: total,
		Last:          page >= totalPages-1,
		Page:          page,
		Size:          size,
	}
}
