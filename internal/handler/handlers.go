package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/middleware"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/model"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/service"
)

type Handler struct {
	auth  *service.AuthService
	p     *service.PetitionService
	ai    *service.AiService
}

func New(auth *service.AuthService, p *service.PetitionService, ai *service.AiService) *Handler {
	return &Handler{auth: auth, p: p, ai: ai}
}

// ─── helpers ───

func jsonErr(w http.ResponseWriter, status int, msg string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(model.ErrorResponse{Error: msg})
}

func jsonOK(w http.ResponseWriter, v interface{}) {
	json.NewEncoder(w).Encode(v)
}

func userID(r *http.Request) int64 {
	id, _ := r.Context().Value(middleware.UserIDKey).(int64)
	return id
}

func userRole(r *http.Request) string {
	r2, _ := r.Context().Value(middleware.UserRoleKey).(string)
	return r2
}

func userAyto(r *http.Request) int64 {
	a, _ := r.Context().Value(middleware.UserAytoKey).(int64)
	return a
}

func parseQueryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func parseQueryInt64(r *http.Request, key string, def int64) int64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return def
	}
	return n
}

// ─── 1. Health ───

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	jsonOK(w, map[string]string{
		"status":    "UP",
		"service":   "citizen-portal-go",
		"timestamp": r.Context().Value("ts").(string),
	})
}

// ─── 2. Auth ───

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.Email == "" || req.Password == "" {
		jsonErr(w, http.StatusBadRequest, "email and password required")
		return
	}
	if len(req.Password) < 6 {
		jsonErr(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}

	resp, err := h.auth.Register(r.Context(), req)
	if err != nil {
		jsonErr(w, http.StatusConflict, err.Error())
		return
	}
	jsonOK(w, resp)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		jsonErr(w, http.StatusUnauthorized, err.Error())
		return
	}
	jsonOK(w, resp)
}

func (h *Handler) Profile(w http.ResponseWriter, r *http.Request) {
	uid := userID(r)
	if uid == 0 {
		jsonErr(w, http.StatusUnauthorized, "auth required")
		return
	}
	c, err := h.auth.GetProfile(r.Context(), uid)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "user not found")
		return
	}
	jsonOK(w, c)
}

// ─── 3. Ayuntamientos ───

func (h *Handler) ListAyuntamientos(w http.ResponseWriter, r *http.Request) {
	list, err := h.p.ListAyuntamientos(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "error loading municipalities")
		return
	}
	if list == nil {
		list = []model.Ayuntamiento{}
	}
	jsonOK(w, list)
}

// ─── 4. Peticiones ───

func (h *Handler) CreatePeticion(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePeticionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	p := &model.Peticion{
		AyuntamientoID:  req.AyuntamientoID,
		CiudadanoID:     userID(r),
		Titulo:          truncate(req.Titulo, 200),
		DescripcionRaw:  req.DescripcionRaw,
		Categoria:       req.Categoria,
	}

	if p.CiudadanoID == 0 {
		p.CiudadanoID = 1 // fallback for unauthed
	}

	// AI process
	result := h.ai.Improve(req.DescripcionRaw, "creation_"+strconv.FormatInt(p.CiudadanoID, 10))
	p.DescripcionProcesada = result.ProcessedText
	if p.Categoria == "" {
		p.Categoria = result.Category
	}
	if len(result.Metadata) > 0 {
		b, _ := json.Marshal(result.Metadata)
		p.Metadatos = string(b)
	}
	if p.Titulo == "" {
		p.Titulo = truncate(result.ProcessedText, 200)
	}

	created, err := h.p.Create(r.Context(), p)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, created)
}

func (h *Handler) GetPeticion(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	p, err := h.p.GetByID(r.Context(), id)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "petition not found")
		return
	}
	jsonOK(w, p)
}

func (h *Handler) ListPeticiones(w http.ResponseWriter, r *http.Request) {
	q := model.PetitionListQuery{
		AyuntamientoID: parseQueryInt64(r, "ayuntamientoId", 0),
		Categoria:      r.URL.Query().Get("categoria"),
		Estado:         r.URL.Query().Get("estado"),
		Search:         r.URL.Query().Get("search"),
		SortBy:         r.URL.Query().Get("sortBy"),
		Page:           parseQueryInt(r, "page", 0),
		Size:           parseQueryInt(r, "size", 20),
	}

	resp, err := h.p.List(r.Context(), q)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, resp)
}

func (h *Handler) VotePeticion(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var req model.VotoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request body")
		return
	}

	citizenID := userID(r)
	if citizenID == 0 {
		citizenID = 1
	}

	p, err := h.p.Vote(r.Context(), id, citizenID, req.Tipo)
	if err != nil {
		jsonErr(w, http.StatusConflict, err.Error())
		return
	}
	jsonOK(w, p)
}

func (h *Handler) StatsPeticiones(w http.ResponseWriter, r *http.Request) {
	aytoID := parseQueryInt64(r, "ayuntamientoId", 0)
	if aytoID == 0 {
		jsonErr(w, http.StatusBadRequest, "ayuntamientoId required")
		return
	}
	stats, err := h.p.GetStats(r.Context(), aytoID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, stats)
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var body struct {
		Estado string `json:"estado"`
		Reason string `json:"reason"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}

	p, err := h.p.UpdateStatus(r.Context(), id, body.Estado, body.Reason)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	h.p.LogActivity(r.Context(), p.AyuntamientoID, userID(r), "STATUS_CHANGE",
		"Cambio de estado: "+body.Estado)

	jsonOK(w, p)
}

// ─── 5. Comments ───

func (h *Handler) CreateComment(w http.ResponseWriter, r *http.Request) {
	pid, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var req model.CommentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}

	citizenID := userID(r)
	if citizenID == 0 {
		citizenID = 1
	}

	comment, err := h.p.CreateComment(r.Context(), pid, citizenID, req.Texto)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, comment)
}

func (h *Handler) ListComments(w http.ResponseWriter, r *http.Request) {
	pid, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	comments, err := h.p.ListComments(r.Context(), pid)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if comments == nil {
		comments = []model.Comentario{}
	}
	jsonOK(w, comments)
}

// ─── 6. Improve ───

func (h *Handler) Improve(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Descripcion string `json:"descripcion"`
		SessionID   string `json:"sessionId"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	if req.SessionID == "" {
		req.SessionID = "default"
	}

	result := h.ai.Improve(req.Descripcion, req.SessionID)
	if result.ProcessedText == "" && result.Remaining == 0 {
		jsonErr(w, http.StatusTooManyRequests, "rate limit exceeded")
		return
	}
	jsonOK(w, result)
}

func (h *Handler) ImproveRemaining(w http.ResponseWriter, r *http.Request) {
	sid := r.URL.Query().Get("sessionId")
	if sid == "" {
		sid = "default"
	}
	jsonOK(w, map[string]interface{}{
		"sessionId": sid,
		"remaining": h.ai.GetRemaining(sid),
	})
}

// ─── 7. Admin ───

func (h *Handler) AdminDashboard(w http.ResponseWriter, r *http.Request) {
	aytoID := parseQueryInt64(r, "ayuntamientoId", userAyto(r))
	if aytoID == 0 {
		// First load from URL
		aytoID = 1
	}
	dash, err := h.p.AdminDashboard(r.Context(), aytoID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, dash)
}

func (h *Handler) AdminPetitions(w http.ResponseWriter, r *http.Request) {
	aytoID := parseQueryInt64(r, "ayuntamientoId", userAyto(r))
	if aytoID == 0 {
		aytoID = 1
	}

	q := model.PetitionListQuery{
		AyuntamientoID: aytoID,
		Categoria:      r.URL.Query().Get("categoria"),
		Estado:         r.URL.Query().Get("status"),
		Search:         r.URL.Query().Get("search"),
		Page:           parseQueryInt(r, "page", 0),
		Size:           parseQueryInt(r, "size", 50),
	}

	resp, err := h.p.List(r.Context(), q)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, resp)
}

func (h *Handler) AdminCitizens(w http.ResponseWriter, r *http.Request) {
	aytoID := parseQueryInt64(r, "ayuntamientoId", userAyto(r))
	if aytoID == 0 {
		aytoID = 1
	}
	page := parseQueryInt(r, "page", 0)
	size := parseQueryInt(r, "size", 50)

	citizens, total, err := h.p.ListCitizens(r.Context(), aytoID, page, size)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}

	jsonOK(w, map[string]interface{}{
		"citizens": citizens,
		"total":    total,
		"page":     page,
		"size":     size,
	})
}

// ─── 8. Chat ───

type ChatSession struct {
	Messages []ChatMessage
}

type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

var chatSessions = make(map[string]*ChatSession)

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	var req model.ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}

	session, ok := chatSessions[req.Mensaje]
	if !ok {
		session = &ChatSession{}
		chatSessions[req.Mensaje] = session
	}

	session.Messages = append(session.Messages, ChatMessage{Role: "user", Content: req.Mensaje})

	// Simple heuristic reply system
	reply := generateReply(req.Mensaje)
	session.Messages = append(session.Messages, ChatMessage{Role: "assistant", Content: reply})

	// Keep last 10 messages
	if len(session.Messages) > 10 {
		session.Messages = session.Messages[len(session.Messages)-10:]
	}

	jsonOK(w, model.ChatResponse{
		Respuesta: reply,
	})
}

func generateReply(msg string) string {
	msg = strings.ToLower(msg)

	if strings.Contains(msg, "propuesta") || strings.Contains(msg, "peticion") || strings.Contains(msg, "crear") {
		return "Para crear una propuesta, pulsa el botón + de la pantalla principal. Describe tu idea y el sistema la procesará automáticamente."
	}
	if strings.Contains(msg, "vot") {
		return "Puedes votar las propuestas usando los botones 👍 y 👎 que aparecen en cada tarjeta. Solo un voto por propuesta."
	}
	if strings.Contains(msg, "categoria") || strings.Contains(msg, "categoría") {
		return "Las propuestas se clasifican en categorías como infraestructuras, seguridad, transporte, medio ambiente, etc."
	}
	if strings.Contains(msg, "estado") {
		return "Cada propuesta tiene un estado: Pendiente, Revisado, En Progreso, Implementado o Rechazado. Los administradores actualizan los estados."
	}
	if strings.Contains(msg, "ayuntamiento") || strings.Contains(msg, "municipio") {
		return "Puedes cambiar de municipio pulsando sobre el nombre de la ciudad en la parte superior de la pantalla."
	}
	if strings.Contains(msg, "hola") || strings.Contains(msg, "buenas") || strings.Contains(msg, "hey") {
		return "¡Hola! Soy el asistente del Portal Ciudadano. Puedo ayudarte con información sobre propuestas, votación y uso de la plataforma. ¿En qué te ayudo?"
	}

	return "Gracias por tu mensaje. Si necesitas ayuda con las propuestas, los filtros o la votación, puedo orientarte. Pregúntame lo que necesites."
}

// ─── 9. Budget ───

func (h *Handler) GetBudget(w http.ResponseWriter, r *http.Request) {
	// Simplified budget response
	jsonOK(w, map[string]interface{}{
		"presupuestoTotal":  0,
		"presupuestoAsignado": 0,
		"disponible":       0,
		"asignaciones":     []interface{}{},
		"year":             2026,
	})
}

// ─── 10. Preview ───

func (h *Handler) PreviewPeticion(w http.ResponseWriter, r *http.Request) {
	var req model.CreatePeticionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}

	result := h.ai.Improve(req.DescripcionRaw, "preview_"+strconv.FormatInt(userID(r), 10))

	jsonOK(w, map[string]interface{}{
		"processedText": result.ProcessedText,
		"category":      result.Category,
		"metadata":      result.Metadata,
		"confidence":    result.Confidence,
		"modelUsed":     result.ModelUsed,
	})
}

// ─── 11. Municipios ───

func (h *Handler) ListProvincias(w http.ResponseWriter, r *http.Request) {
	list, err := h.p.ListProvincias(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "error loading provinces")
		return
	}
	if list == nil {
		list = []model.Provincia{}
	}
	jsonOK(w, list)
}

func (h *Handler) SearchMunicipios(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	provinciaID := r.URL.Query().Get("provinciaId")
	list, err := h.p.SearchMunicipios(r.Context(), q, provinciaID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "error searching municipalities")
		return
	}
	if list == nil {
		list = []model.Municipio{}
	}
	jsonOK(w, list)
}

func (h *Handler) GetProvinciaConMunicipios(w http.ResponseWriter, r *http.Request) {
	provinciaID := chi.URLParam(r, "provinciaId")
	prov, err := h.p.GetProvinciaByID(r.Context(), provinciaID)
	if err != nil {
		jsonErr(w, http.StatusNotFound, "province not found")
		return
	}
	municipios, err := h.p.ListMunicipiosByProvincia(r.Context(), provinciaID)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, "error loading municipalities")
		return
	}
	jsonOK(w, map[string]interface{}{
		"provincia":  map[string]string{"id": prov.ID, "nombre": prov.Nombre},
		"municipios": municipios,
	})
}

// ─── 12. Super Admin ───

func (h *Handler) SuperAdminDashboard(w http.ResponseWriter, r *http.Request) {
	stats, err := h.p.GlobalStats(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, stats)
}

func (h *Handler) SuperAdminListAyuntamientos(w http.ResponseWriter, r *http.Request) {
	list, err := h.p.ListAllAyuntamientos(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if list == nil {
		list = []map[string]interface{}{}
	}
	jsonOK(w, list)
}

func (h *Handler) SuperAdminCreateAyuntamiento(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Nombre   string `json:"nombre"`
		CIF      string `json:"cif"`
		Email    string `json:"email,omitempty"`
		Telefono string `json:"telefono,omitempty"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Nombre == "" || body.CIF == "" {
		jsonErr(w, http.StatusBadRequest, "nombre and cif required")
		return
	}
	a, err := h.p.CreateAyuntamiento(r.Context(), body.Nombre, body.CIF, body.Email, body.Telefono)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	jsonOK(w, a)
}

func (h *Handler) SuperAdminUpdateAyuntamiento(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Nombre   *string `json:"nombre"`
		Activo   *bool   `json:"activo"`
		Email    *string `json:"email"`
		Telefono *string `json:"telefono"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid request")
		return
	}
	a, err := h.p.UpdateAyuntamiento(r.Context(), id, body.Nombre, body.Activo, body.Email, body.Telefono)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, a)
}

func (h *Handler) SuperAdminListAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.p.ListAllUsers(r.Context())
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if users == nil {
		users = []model.Ciudadano{}
	}
	jsonOK(w, users)
}

func (h *Handler) SuperAdminListUsersByAyto(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid id")
		return
	}
	users, err := h.p.ListUsersByAyuntamiento(r.Context(), id)
	if err != nil {
		jsonErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	if users == nil {
		users = []model.Ciudadano{}
	}
	jsonOK(w, users)
}

func (h *Handler) SuperAdminAssignRole(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user id")
		return
	}
	var body struct {
		Rol string `json:"rol"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Rol == "" {
		jsonErr(w, http.StatusBadRequest, "rol required")
		return
	}
	validRoles := map[string]bool{"CITIZEN": true, "ADMIN": true, "SUPER_ADMIN": true, "ciudadano": true, "admin": true, "super_admin": true}
	if !validRoles[body.Rol] {
		jsonErr(w, http.StatusBadRequest, "invalid role")
		return
	}
	user, err := h.p.AssignRole(r.Context(), id, body.Rol)
	if err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	jsonOK(w, map[string]interface{}{
		"id":     user.ID,
		"rol":    user.Role,
		"nombre": user.Nombre,
		"email":  user.Email,
	})
}

func (h *Handler) SuperAdminDeleteUser(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil {
		jsonErr(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if err := h.p.DeleteUser(r.Context(), id); err != nil {
		jsonErr(w, http.StatusNotFound, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ─── utility ───

func truncate(s string, max int) string {
	if len(s) > max {
		return s[:max]
	}
	return s
}
