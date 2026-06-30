package model

import "time"

// ---- Ayuntamiento (Municipality) ----
type Ayuntamiento struct {
	ID        int64     `json:"id" db:"id"`
	Nombre    string    `json:"nombre" db:"nombre"`
	CIF       string    `json:"cif" db:"cif"`
	Email     string    `json:"email,omitempty" db:"email"`
	Telefono  string    `json:"telefono,omitempty" db:"telefono"`
	Direccion string    `json:"direccion,omitempty" db:"direccion"`
	Activo    bool      `json:"activo" db:"activo"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt time.Time `json:"updatedAt" db:"updated_at"`
}

// ---- Ciudadano (Citizen) ----
type Ciudadano struct {
	ID              int64     `json:"id" db:"id"`
	AyuntamientoID  int64     `json:"ayuntamientoId" db:"ayuntamiento_id"`
	Nombre          string    `json:"nombre" db:"nombre"`
	Apellidos       string    `json:"apellidos" db:"apellidos"`
	Email           string    `json:"email" db:"email"`
	PasswordHash    string    `json:"-" db:"password_hash"`
	Role            string    `json:"role" db:"role"`
	Telefono        string    `json:"telefono,omitempty" db:"telefono"`
	Direccion       string    `json:"direccion,omitempty" db:"direccion"`
	FechaNacimiento string    `json:"fechaNacimiento,omitempty" db:"fecha_nacimiento"`
	CreatedAt       time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt       time.Time `json:"updatedAt" db:"updated_at"`
}

// ---- Peticion (Petition) ----
type Peticion struct {
	ID                  int64     `json:"id" db:"id"`
	AyuntamientoID      int64     `json:"ayuntamientoId" db:"ayuntamiento_id"`
	CiudadanoID         int64     `json:"ciudadanoId" db:"ciudadano_id"`
	Titulo              string    `json:"titulo" db:"titulo"`
	DescripcionRaw      string    `json:"descripcionRaw" db:"descripcion_raw"`
	DescripcionProcesada string   `json:"descripcionProcesada,omitempty" db:"descripcion_procesada"`
	Categoria           string    `json:"categoria" db:"categoria"`
	Subcategoria        string    `json:"subcategoria,omitempty" db:"subcategoria"`
	Metadatos           string    `json:"metadatos,omitempty" db:"metadatos"`
	Estado              string    `json:"estado" db:"estado"`
	StatusReason        string    `json:"statusReason,omitempty" db:"status_reason"`
	VotosPositivos      int       `json:"votosPositivos" db:"votos_positivos"`
	VotosNegativos      int       `json:"votosNegativos" db:"votos_negativos"`
	Latitud             float64   `json:"latitud,omitempty" db:"latitud"`
	Longitud            float64   `json:"longitud,omitempty" db:"longitud"`
	CiudadanoNombre     string    `json:"ciudadanoNombre,omitempty" db:"-"`
	CiudadanoApellidos  string    `json:"ciudadanoApellidos,omitempty" db:"-"`
	CreatedAt           time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt           time.Time `json:"updatedAt" db:"updated_at"`
}

// ---- Voto (Vote) ----
type Voto struct {
	ID          int64     `json:"id" db:"id"`
	PeticionID  int64     `json:"peticionId" db:"peticion_id"`
	CiudadanoID int64     `json:"ciudadanoId" db:"ciudadano_id"`
	Tipo        string    `json:"tipo" db:"tipo"` // UP / DOWN
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// ---- Comentario (Comment) ----
type Comentario struct {
	ID          int64     `json:"id" db:"id"`
	PeticionID  int64     `json:"peticionId" db:"peticion_id"`
	CiudadanoID int64     `json:"ciudadanoId" db:"ciudadano_id"`
	Texto       string    `json:"texto" db:"texto"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	CiudadanoNombre string `json:"ciudadanoNombre,omitempty" db:"-"`
}

// ---- Encuesta (Survey) ----
type Encuesta struct {
	ID             int64     `json:"id" db:"id"`
	AyuntamientoID int64     `json:"ayuntamientoId" db:"ayuntamiento_id"`
	Titulo         string    `json:"titulo" db:"titulo"`
	Descripcion    string    `json:"descripcion,omitempty" db:"descripcion"`
	FechaInicio    string    `json:"fechaInicio" db:"fecha_inicio"`
	FechaFin       string    `json:"fechaFin" db:"fecha_fin"`
	Activa         bool      `json:"activa" db:"activa"`
	CreatedAt      time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt      time.Time `json:"updatedAt" db:"updated_at"`
	Preguntas      []Pregunta `json:"preguntas,omitempty" db:"-"`
}

type Pregunta struct {
	ID        int64  `json:"id" db:"id"`
	EncuestaID int64 `json:"encuestaId" db:"encuesta_id"`
	Texto     string `json:"texto" db:"texto"`
	Tipo      string `json:"tipo" db:"tipo"`
	Orden     int    `json:"orden" db:"orden"`
	Opciones  string `json:"opciones,omitempty" db:"opciones"`
}

type Respuesta struct {
	ID           int64  `json:"id" db:"id"`
	PreguntaID   int64  `json:"preguntaId" db:"pregunta_id"`
	CiudadanoID  int64  `json:"ciudadanoId" db:"ciudadano_id"`
	ValorTexto   string `json:"valorTexto,omitempty" db:"valor_texto"`
	ValorNumerico *int  `json:"valorNumerico,omitempty" db:"valor_numerico"`
	ValorBooleano *bool `json:"valorBooleano,omitempty" db:"valor_booleano"`
	RespuestaJSON string `json:"respuestaJson,omitempty" db:"respuesta_json"`
}

// ---- Provincia (Spanish Province) ----
type Provincia struct {
	ID        string    `json:"id" db:"id"`
	Nombre    string    `json:"nombre" db:"nombre"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

// ---- Municipio (Spanish Municipality) ----
type Municipio struct {
	ID          string    `json:"id" db:"id"`
	ProvinciaID string    `json:"provinciaId" db:"provincia_id"`
	Nombre      string    `json:"nombre" db:"nombre"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// ---- Presupuesto (Budget) ----
type Presupuesto struct {
	ID             int64     `json:"id" db:"id"`
	AyuntamientoID int64     `json:"ayuntamientoId" db:"ayuntamiento_id"`
	Anio           int       `json:"anio" db:"anio"`
	Total          float64   `json:"total" db:"total"`
	CreatedAt      time.Time `json:"createdAt" db:"created_at"`
}

type AsignacionPresupuesto struct {
	ID           int64     `json:"id" db:"id"`
	PresupuestoID int64    `json:"presupuestoId" db:"presupuesto_id"`
	Categoria    string    `json:"categoria" db:"categoria"`
	Monto        float64   `json:"monto" db:"monto"`
	Descripcion  string    `json:"descripcion,omitempty" db:"descripcion"`
}

// ---- ActivityLog ----
type ActivityLog struct {
	ID          int64     `json:"id" db:"id"`
	AyuntamientoID int64  `json:"ayuntamientoId" db:"ayuntamiento_id"`
	CiudadanoID int64     `json:"ciudadanoId" db:"ciudadano_id"`
	Accion      string    `json:"accion" db:"accion"`
	Detalle     string    `json:"detalle,omitempty" db:"detalle"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// ---- AppSetting ----
type AppSetting struct {
	ID    int64  `json:"id" db:"id"`
	Clave string `json:"clave" db:"clave"`
	Valor string `json:"valor" db:"valor"`
}

// ---- ImprovementLog ----
type ImprovementLog struct {
	ID        int64     `json:"id" db:"id"`
	AyuntamientoID int64 `json:"ayuntamientoId" db:"ayuntamiento_id"`
	Titulo    string    `json:"titulo" db:"titulo"`
	Texto     string    `json:"texto" db:"texto"`
	CreatedAt time.Time `json:"createdAt" db:"created_at"`
}

// ---- Request / Response DTOs ----

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type RegisterRequest struct {
	AyuntamientoID int64  `json:"ayuntamientoId" validate:"required"`
	Nombre         string `json:"nombre" validate:"required"`
	Apellidos      string `json:"apellidos" validate:"required"`
	Email          string `json:"email" validate:"required,email"`
	Password       string `json:"password" validate:"required,min=6"`
	Telefono       string `json:"telefono,omitempty"`
}

type AuthResponse struct {
	Token    string    `json:"token"`
	Ciudadano Ciudadano `json:"ciudadano"`
}

type CreatePeticionRequest struct {
	AyuntamientoID int64  `json:"ayuntamientoId" validate:"required"`
	Titulo         string `json:"titulo" validate:"required,min=10,max=200"`
	DescripcionRaw string `json:"descripcionRaw" validate:"required,min=20"`
	Categoria      string `json:"categoria,omitempty"`
}

type VotoRequest struct {
	Tipo string `json:"tipo" validate:"required,oneof=UP DOWN"`
}

type CommentRequest struct {
	Texto string `json:"texto" validate:"required,min=1"`
}

type PetitionListQuery struct {
	AyuntamientoID int64  `json:"ayuntamientoId"`
	Categoria      string `json:"categoria,omitempty"`
	Estado         string `json:"estado,omitempty"`
	CiudadanoID    int64  `json:"ciudadanoId,omitempty"`
	Search         string `json:"search,omitempty"`
	SortBy         string `json:"sortBy,omitempty"`
	Page           int    `json:"page,omitempty"`
	Size           int    `json:"size,omitempty"`
}

type PageResponse struct {
	Content      interface{} `json:"content"`
	TotalPages   int         `json:"totalPages"`
	TotalElements int64       `json:"totalElements"`
	Last         bool        `json:"last"`
	Page         int         `json:"page"`
	Size         int         `json:"size"`
}

type StatsResponse struct {
	TotalPeticiones int              `json:"total_peticiones"`
	PorCategoria    []CategoriaStats `json:"por_categoria"`
	PorEstado       []EstadoStats    `json:"por_estado"`
}

type CategoriaStats struct {
	Categoria      string `json:"categoria"`
	Cantidad       int    `json:"cantidad"`
	VotosPositivos int    `json:"votos_positivos"`
	VotosNegativos int    `json:"votos_negativos"`
}

type EstadoStats struct {
	Estado   string `json:"estado"`
	Cantidad int    `json:"cantidad"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

// Chat types
type ChatRequest struct {
	PeticionID int64  `json:"peticionId"`
	Mensaje    string `json:"mensaje" validate:"required"`
}

type ChatResponse struct {
	Respuesta string `json:"respuesta"`
}

// Admin types
type AdminDashboard struct {
	TotalCiudadanos  int                    `json:"totalCiudadanos"`
	TotalPeticiones  int                    `json:"totalPeticiones"`
	PeticionesPorEstado []EstadoStats       `json:"peticionesPorEstado"`
	PeticionesPorCategoria []CategoriaStats `json:"peticionesPorCategoria"`
	TopVotadas       []Peticion             `json:"topVotadas"`
	Tendencia        []Peticion             `json:"tendencia"`
	ActividadReciente []ActivityLog         `json:"actividadReciente"`
}
