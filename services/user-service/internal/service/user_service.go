package service

import (
	"context"

	"github.com/harri88/property-backend-monorepo/services/user-service/internal/repository"

	"github.com/harri88/property-backend-monorepo/services/user-service/internal/domain"
)

// The Service layer depends on the Repository Interface, not the concrete implementation (DIP).
// This interface separation is the core of CQRS in this structure.

// UserCommandService handles all WRITE operations (Commands).
type UserCommandService struct {
	Repo repository.UserRepository
}

// CreateUser handles the business flow for creating a user.
func (s *UserCommandService) CreateUser(ctx context.Context, name string) (*domain.User, error) {
	// Add domain-specific validation or event publishing here if needed.
	return s.Repo.Create(ctx, name)
}

// UserQueryService handles all READ operations (Queries).
type UserQueryService struct {
	Repo repository.UserRepository
}

// GetUser handles the business flow for querying a user by ID.
func (s *UserQueryService) GetUser(ctx context.Context, id int64) (*domain.User, error) {
	return s.Repo.FindByID(ctx, id)
}

// GetAllUsers handles the business flow for querying all users.
func (s *UserQueryService) GetAllUsers(ctx context.Context, limit, offset int) ([]domain.User, error) {
	return s.Repo.FindAll(ctx, limit, offset)
}
