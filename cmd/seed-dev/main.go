package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/config"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/database"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/helper"
)

const (
	defaultAdminName  = "Admin"
	defaultAdminPhone = "082260889815"
)

type devAdmin struct {
	ID    int
	Name  string
	Phone string
}

func main() {
	if os.Getenv("APP_ENV") == "production" {
		slog.Error("seed-dev is for local development only and must not run with APP_ENV=production")
		os.Exit(1)
	}

	name := flag.String("name", envOrDefault("SEED_DEV_ADMIN_NAME", defaultAdminName), "dev admin full name (only used when the account is created)")
	phone := flag.String("phone", envOrDefault("SEED_DEV_ADMIN_PHONE", defaultAdminPhone), "dev admin phone number (digits only)")
	flag.Parse()

	adminName := strings.TrimSpace(*name)

	if err := validateAdmin(adminName, *phone); err != nil {
		slog.Error("invalid admin data", "error", err)
		os.Exit(1)
	}

	password, err := helper.GeneratePassword(helper.DefaultPasswordLength)
	if err != nil {
		slog.Error("failed to generate password", "error", err)
		os.Exit(1)
	}

	hashedPassword, err := helper.HashPassword(password)
	if err != nil {
		slog.Error("failed to hash password", "error", err)
		os.Exit(1)
	}

	cfg, err := config.NewConfig()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	if cfg.AppEnv == "production" {
		slog.Error("seed-dev is for local development only and must not run in production")
		os.Exit(1)
	}

	pool, err := database.ConnectDB(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	admin, created, err := upsertDevAdmin(ctx, pool, adminName, *phone, hashedPassword)
	if err != nil {
		slog.Error("failed to seed dev admin", "error", err)
		os.Exit(1)
	}

	if created {
		fmt.Println("Dev admin account created successfully")
	} else {
		fmt.Println("Dev admin password reset successfully (name is left unchanged)")
	}

	fmt.Printf("  ID       : %d\n", admin.ID)
	fmt.Printf("  Name     : %s\n", admin.Name)
	fmt.Printf("  Phone    : %s\n", admin.Phone)
	fmt.Printf("  Database : %s\n", cfg.PostgresDB)
	fmt.Printf("  Password : %s\n", password)
	fmt.Println("Store this password now, it will not be shown again.")
	fmt.Println("This account is for local development only. Change the password after the first login via PATCH /api/v1/users/{id}.")
}

// upsertDevAdmin creates the dev admin when the phone number is unused, or
// resets the password when the phone number already belongs to an admin.
func upsertDevAdmin(ctx context.Context, pool *pgxpool.Pool, name, phone, hashedPassword string) (devAdmin, bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return devAdmin{}, false, err
	}
	defer tx.Rollback(ctx)

	admin := devAdmin{Phone: phone}
	var role string

	err = tx.QueryRow(ctx, `
	SELECT id, full_name, role
	FROM users
	WHERE phone_number = $1
	`, phone).Scan(&admin.ID, &admin.Name, &role)

	switch {
	case err == nil:
		if role != "admin" {
			return devAdmin{}, false, fmt.Errorf("phone number %s is already used by a %s account", phone, role)
		}

		_, err = tx.Exec(ctx, `
		UPDATE users
		SET password = $1, updated_at = CURRENT_TIMESTAMP
		WHERE id = $2
		`, hashedPassword, admin.ID)
		if err != nil {
			return devAdmin{}, false, err
		}
	case errors.Is(err, pgx.ErrNoRows):
		admin.Name = name

		err = tx.QueryRow(ctx, `
		INSERT INTO users (full_name, password, role, phone_number)
		VALUES ($1, $2, 'admin', $3)
		RETURNING id
		`, name, hashedPassword, phone).Scan(&admin.ID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return devAdmin{}, false, fmt.Errorf("phone number %s is already used by another account", phone)
			}

			return devAdmin{}, false, err
		}

		if err := tx.Commit(ctx); err != nil {
			return devAdmin{}, false, err
		}

		return admin, true, nil
	default:
		return devAdmin{}, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return devAdmin{}, false, err
	}

	return admin, false, nil
}

func envOrDefault(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}

	return fallback
}

func validateAdmin(name, phone string) error {
	if name == "" {
		return errors.New("admin name is required")
	}

	if len(name) > 100 {
		return fmt.Errorf("admin name must be at most 100 characters, got %d", len(name))
	}

	if len(phone) < 8 || len(phone) > 14 {
		return fmt.Errorf("phone number must be 8-14 digits, got %d", len(phone))
	}

	for _, r := range phone {
		if r < '0' || r > '9' {
			return errors.New("phone number must contain digits only")
		}
	}

	return nil
}
