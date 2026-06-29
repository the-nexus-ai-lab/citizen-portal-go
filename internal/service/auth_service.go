package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/middleware"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/model"
	"github.com/the-nexus-ai-lab/citizen-portal-go/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo   *repository.Repo
	secret string
	expiry time.Duration
}

func NewAuthService(repo *repository.Repo, secret string, expiry time.Duration) *AuthService {
	return &AuthService{repo: repo, secret: secret, expiry: expiry}
}

func (s *AuthService) Register(ctx context.Context, req model.RegisterRequest) (*model.AuthResponse, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	role := "ciudadano"
	if req.Email == "admin@elda.es" {
		role = "admin"
	}

	ciudadano := &model.Ciudadano{
		AyuntamientoID: req.AyuntamientoID,
		Nombre:         req.Nombre,
		Apellidos:      req.Apellidos,
		Email:          req.Email,
		PasswordHash:   string(hash),
		Role:           role,
		Telefono:       req.Telefono,
	}

	if err := s.repo.CreateCiudadano(ctx, ciudadano); err != nil {
		return nil, fmt.Errorf("create citizen: %w", err)
	}

	token, err := middleware.GenerateToken(s.secret, ciudadano.ID, ciudadano.Email, ciudadano.Role, ciudadano.AyuntamientoID, s.expiry)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &model.AuthResponse{Token: token, Ciudadano: *ciudadano}, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*model.AuthResponse, error) {
	ciudadano, err := s.repo.GetCiudadanoByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("invalid email or password")
		}
		return nil, fmt.Errorf("find citizen: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(ciudadano.PasswordHash), []byte(password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	token, err := middleware.GenerateToken(s.secret, ciudadano.ID, ciudadano.Email, ciudadano.Role, ciudadano.AyuntamientoID, s.expiry)
	if err != nil {
		return nil, fmt.Errorf("generate token: %w", err)
	}

	return &model.AuthResponse{Token: token, Ciudadano: *ciudadano}, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID int64) (*model.Ciudadano, error) {
	return s.repo.GetCiudadanoByID(ctx, userID)
}
