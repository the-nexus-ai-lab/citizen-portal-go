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
