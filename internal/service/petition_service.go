package service

import (
	"context"
	"fmt"

	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/model"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/repository"
)

type PetitionService struct {
	repo *repository.Repo
}

func NewPetitionService(repo *repository.Repo) *PetitionService {
	return &PetitionService{repo: repo}
}

func (s *PetitionService) Create(ctx context.Context, p *model.Peticion) (*model.Peticion, error) {
	p.Estado = "PENDIENTE"
	if err := s.repo.CreatePeticion(ctx, p); err != nil {
		return nil, fmt.Errorf("create petition: %w", err)
	}
	return s.repo.GetPeticionByID(ctx, p.ID)
}

func (s *PetitionService) GetByID(ctx context.Context, id int64) (*model.Peticion, error) {
	return s.repo.GetPeticionByID(ctx, id)
}

func (s *PetitionService) List(ctx context.Context, q model.PetitionListQuery) (*model.PageResponse, error) {
	if q.Size <= 0 || q.Size > 100 {
		q.Size = 20
	}
	items, total, err := s.repo.ListPeticiones(ctx, q)
	if err != nil {
		return nil, err
	}
	return s.repo.PageResponse(items, total, q.Page, q.Size), nil
}

func (s *PetitionService) Vote(ctx context.Context, peticionID, ciudadanoID int64, tipo string) (*model.Peticion, error) {
	existing, err := s.repo.GetVoto(ctx, peticionID, ciudadanoID)
	if err == nil && existing != nil {
		if existing.Tipo == tipo {
			// Same vote: remove it
			return nil, fmt.Errorf("already voted")
		}
	}

	if err := s.repo.UpsertVoto(ctx, peticionID, ciudadanoID, tipo); err != nil {
		return nil, fmt.Errorf("save vote: %w", err)
	}

	if _, _, err := s.repo.RecalcularVotos(ctx, peticionID); err != nil {
		return nil, fmt.Errorf("recalculate: %w", err)
	}

	return s.repo.GetPeticionByID(ctx, peticionID)
}

func (s *PetitionService) GetStats(ctx context.Context, aytoID int64) (*model.StatsResponse, error) {
	return s.repo.GetStats(ctx, aytoID)
}

func (s *PetitionService) UpdateStatus(ctx context.Context, id int64, estado, reason string) (*model.Peticion, error) {
	if err := s.repo.UpdatePeticionEstado(ctx, id, estado, reason); err != nil {
		return nil, err
	}
	return s.repo.GetPeticionByID(ctx, id)
}

// Comments
func (s *PetitionService) CreateComment(ctx context.Context, peticionID, ciudadanoID int64, texto string) (*model.Comentario, error) {
	return s.repo.CreateComentario(ctx, peticionID, ciudadanoID, texto)
}

func (s *PetitionService) ListComments(ctx context.Context, peticionID int64) ([]model.Comentario, error) {
	return s.repo.ListComentarios(ctx, peticionID)
}

// Ayuntamientos
func (s *PetitionService) ListAyuntamientos(ctx context.Context) ([]model.Ayuntamiento, error) {
	return s.repo.ListAyuntamientos(ctx)
}

func (s *PetitionService) GetAyuntamiento(ctx context.Context, id int64) (*model.Ayuntamiento, error) {
	return s.repo.GetAyuntamientoByID(ctx, id)
}

// Activity
func (s *PetitionService) LogActivity(ctx context.Context, aytoID, ciudadanoID int64, accion, detalle string) {
	s.repo.LogActivity(ctx, aytoID, ciudadanoID, accion, detalle)
}

// Admin
func (s *PetitionService) AdminDashboard(ctx context.Context, aytoID int64) (*model.AdminDashboard, error) {
	return s.repo.GetAdminDashboard(ctx, aytoID)
}

func (s *PetitionService) ListCitizens(ctx context.Context, aytoID int64, page, size int) (interface{}, int64, error) {
	return s.repo.ListCiudadanos(ctx, aytoID, page, size)
}

// ---- Municipios ----

func (s *PetitionService) ListProvincias(ctx context.Context) ([]model.Provincia, error) {
	return s.repo.ListProvincias(ctx)
}

func (s *PetitionService) SearchMunicipios(ctx context.Context, q, provinciaID string) ([]model.Municipio, error) {
	return s.repo.SearchMunicipios(ctx, q, provinciaID)
}

func (s *PetitionService) GetProvinciaByID(ctx context.Context, id string) (*model.Provincia, error) {
	return s.repo.GetProvinciaByID(ctx, id)
}

func (s *PetitionService) ListMunicipiosByProvincia(ctx context.Context, provinciaID string) ([]model.Municipio, error) {
	return s.repo.ListMunicipiosByProvincia(ctx, provinciaID)
}

// ---- Super Admin ----

func (s *PetitionService) GlobalStats(ctx context.Context) (map[string]int64, error) {
	return s.repo.GlobalStats(ctx)
}

func (s *PetitionService) ListAllAyuntamientos(ctx context.Context) ([]map[string]interface{}, error) {
	aytos, err := s.repo.ListAllAyuntamientos(ctx)
	if err != nil {
		return nil, err
	}
	var result []map[string]interface{}
	for _, a := range aytos {
		admins, _ := s.repo.CountAdmins(ctx, a.ID)
		ciudadanos, _ := s.repo.CountCiudadanos(ctx, a.ID)
		result = append(result, map[string]interface{}{
			"id":         a.ID,
			"nombre":     a.Nombre,
			"cif":        a.CIF,
			"activo":     a.Activo,
			"email":      a.Email,
			"telefono":   a.Telefono,
			"admins":     admins,
			"ciudadanos": ciudadanos,
		})
	}
	return result, nil
}

func (s *PetitionService) CreateAyuntamiento(ctx context.Context, nombre, cif, email, telefono string) (*model.Ayuntamiento, error) {
	a := &model.Ayuntamiento{Nombre: nombre, CIF: cif, Email: email, Telefono: telefono}
	if err := s.repo.CreateAyuntamiento(ctx, a); err != nil {
		return nil, err
	}
	return s.repo.GetAyuntamientoByID(ctx, a.ID)
}

func (s *PetitionService) UpdateAyuntamiento(ctx context.Context, id int64, nombre *string, activo *bool, email, telefono *string) (*model.Ayuntamiento, error) {
	a, err := s.repo.GetAyuntamientoByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if nombre != nil {
		a.Nombre = *nombre
	}
	if activo != nil {
		a.Activo = *activo
	}
	if email != nil {
		a.Email = *email
	}
	if telefono != nil {
		a.Telefono = *telefono
	}
	if err := s.repo.UpdateAyuntamiento(ctx, a); err != nil {
		return nil, err
	}
	return s.repo.GetAyuntamientoByID(ctx, id)
}

func (s *PetitionService) ListAllUsers(ctx context.Context) ([]model.Ciudadano, error) {
	return s.repo.AllCiudadanos(ctx)
}

func (s *PetitionService) ListUsersByAyuntamiento(ctx context.Context, aytoID int64) ([]model.Ciudadano, error) {
	users, _, err := s.repo.ListCiudadanos(ctx, aytoID, 0, 1000)
	return users, err
}

func (s *PetitionService) AssignRole(ctx context.Context, userID int64, role string) (*model.Ciudadano, error) {
	if err := s.repo.UpdateUserRole(ctx, userID, role); err != nil {
		return nil, err
	}
	return s.repo.GetCiudadanoByID(ctx, userID)
}

func (s *PetitionService) DeleteUser(ctx context.Context, userID int64) error {
	return s.repo.DeleteCiudadano(ctx, userID)
}
