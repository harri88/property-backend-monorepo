package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/harri88/property-backend-monorepo/services/user-service/internal/domain"

	"github.com/go-redis/redis/v8"
	"gorm.io/gorm"
)

// UserRepository defines the contract for accessing User data.
// This interface allows us to swap DB implementations (e.g., CockroachDB for Postgres) without changing the service logic.
type UserRepository interface {
	Create(ctx context.Context, name string) (*domain.User, error)
	FindByID(ctx context.Context, id int64) (*domain.User, error)
	FindAll(ctx context.Context, limit, offset int) ([]domain.User, error)
}

// PostgresRepository implements the UserRepository interface using GORM and PostgreSQL.
type PostgresRepository struct {
	DB *gorm.DB
}

// Create implements the command logic for user creation.
func (r *PostgresRepository) Create(ctx context.Context, name string) (*domain.User, error) {
	now := time.Now().UnixMicro()
	user := &domain.User{
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	}
	// Use DB transaction (GORM's Create method handles this usually)
	result := r.DB.WithContext(ctx).Create(user)
	return user, result.Error
}

// FindByID implements the query logic to retrieve a user by ID (read-through cache).
// This logic demonstrates the caching strategy.
func (r *PostgresRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	var user domain.User
	result := r.DB.WithContext(ctx).First(&user, id)
	return &user, result.Error
}

// FindAll implements the query logic to retrieve all users.
func (r *PostgresRepository) FindAll(ctx context.Context, limit, offset int) ([]domain.User, error) {
	var users []domain.User
	result := r.DB.WithContext(ctx).Limit(limit).Offset(offset).Order("created_at desc").Find(&users)
	return users, result.Error
}

// --- Caching Strategy using Decorator Pattern ---

const CacheTTL = time.Minute * 5

// CachedUserRepository wraps the PostgresRepository to add Redis caching logic.
// This is an example of the Decorator pattern, keeping the PostgresRepository simple.
type CachedUserRepository struct {
	Impl  UserRepository // The underlying implementation (Postgres)
	Redis *redis.Client
}

func (c *CachedUserRepository) cacheKey(id int64) string {
	return fmt.Sprintf("user:%d", id)
}

// Create - Write-through cache (Invalidate on write)
func (c *CachedUserRepository) Create(ctx context.Context, name string) (*domain.User, error) {
	user, err := c.Impl.Create(ctx, name)
	if err == nil {
		// As a best practice, you might invalidate an index cache here,
		// but for a single user entity, we just ensure it's not in cache
		// if a complex write (like update) occurs. For a simple create,
		// we generally don't cache the result immediately.
	}
	return user, err
}

// FindByID - Read-through cache
func (c *CachedUserRepository) FindByID(ctx context.Context, id int64) (*domain.User, error) {
	key := c.cacheKey(id)

	// 1. Check Cache
	cached, err := c.Redis.Get(ctx, key).Result()
	if err == nil {
		var user domain.User
		if json.Unmarshal([]byte(cached), &user) == nil {
			// Cache Hit!
			return &user, nil
		}
	}

	// 2. Cache Miss: Go to underlying repository (Postgres)
	user, err := c.Impl.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// 3. Populate Cache (Write-back)
	userJSON, _ := json.Marshal(user)
	c.Redis.Set(ctx, key, userJSON, CacheTTL)

	return user, nil
}

// FindAll skips caching for simplicity, as list caching is often complex (e.g., dealing with pagination changes).
func (c *CachedUserRepository) FindAll(ctx context.Context, limit, offset int) ([]domain.User, error) {
	return c.Impl.FindAll(ctx, limit, offset)
}
