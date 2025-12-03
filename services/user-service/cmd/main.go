package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strconv"

	"github.com/harri88/property-backend-monorepo/services/user-service/internal/domain"
	"github.com/harri88/property-backend-monorepo/services/user-service/internal/service"

	"github.com/harri88/property-backend-monorepo/services/user-service/internal/repository"

	"github.com/go-redis/redis/v8"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// --- 1. Infrastructure Initialization ---

	// Postgres DB Init
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=5432 sslmode=disable",
		os.Getenv("DB_HOST"), os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_NAME"))
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database: " + err.Error())
	}
	db.AutoMigrate(&domain.User{})

	// Redis Init
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_HOST"), // E.g., redis:6379 from docker-compose
	})
	// Ping Redis to ensure connection
	if _, err := rdb.Ping(context.Background()).Result(); err != nil {
		fmt.Println("Warning: Could not connect to Redis, falling back to database only.")
	}

	// --- 2. Repository & Service Layer Setup (Dependency Injection) ---

	// Base Repository (Postgres)
	pgRepo := &repository.PostgresRepository{DB: db}

	// Decorator Pattern: Use Cached Repository if Redis is available
	var userRepo repository.UserRepository = pgRepo
	if rdb != nil {
		userRepo = &repository.CachedUserRepository{Impl: pgRepo, Redis: rdb}
		fmt.Println("Using CachedUserRepository (Redis enabled).")
	} else {
		fmt.Println("Using plain PostgresRepository (No Redis cache).")
	}

	// Services (CQRS Separation)
	queryService := &service.UserQueryService{Repo: userRepo}
	commandService := &service.UserCommandService{Repo: userRepo}

	// --- 3. Echo Server Setup ---
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// --- 4. Handlers (Interface Layer) ---

	// POST /users - Create User (Command)
	e.POST("/users", func(c echo.Context) error {
		name := c.FormValue("name")
		if name == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"result": "false", "errors": "name is required"})
		}

		user, err := commandService.CreateUser(c.Request().Context(), name)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"result": "false", "errors": "Database error"})
		}
		return c.JSON(http.StatusCreated, map[string]interface{}{"result": true, "user": user})
	})

	// GET /users/:id - Get Specific User (Query)
	e.GET("/users/:id", func(c echo.Context) error {
		id, err := strconv.ParseInt(c.Param("id"), 10, 64)
		if err != nil {
			return c.JSON(http.StatusBadRequest, map[string]string{"result": "false", "errors": "invalid user ID"})
		}

		user, err := queryService.GetUser(c.Request().Context(), id)
		if err != nil {
			return c.JSON(http.StatusNotFound, map[string]string{"result": "false", "errors": "user not found"})
		}
		return c.JSON(http.StatusOK, map[string]interface{}{"result": true, "user": user})
	})

	// GET /users - Get All Users (Query)
	e.GET("/users", func(c echo.Context) error {
		limit, _ := strconv.Atoi(c.QueryParam("page_size"))
		if limit == 0 {
			limit = 10
		}
		page, _ := strconv.Atoi(c.QueryParam("page_num"))
		if page == 0 {
			page = 1
		}
		offset := (page - 1) * limit

		users, err := queryService.GetAllUsers(c.Request().Context(), limit, offset)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"result": "false", "errors": "Database error"})
		}
		return c.JSON(http.StatusOK, map[string]interface{}{"result": true, "users": users})
	})

	e.Logger.Fatal(e.Start(":8080"))
}
