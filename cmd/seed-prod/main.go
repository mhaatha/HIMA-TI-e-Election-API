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

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/config"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/database"
	"github.com/mhaatha/HIMA-TI-e-Election/internal/helper"
)

func main() {
	force := flag.Bool("force", false, "create a new admin even if an admin account already exists")
	flag.Parse()

	name := strings.TrimSpace(os.Getenv("SEED_ADMIN_NAME"))
	phone := strings.TrimSpace(os.Getenv("SEED_ADMIN_PHONE"))

	if name == "" {
		slog.Error("SEED_ADMIN_NAME is required")
		os.Exit(1)
	}

	if err := validatePhone(phone); err != nil {
		slog.Error("invalid phone number", "error", err)
		os.Exit(1)
	}

	password := os.Getenv("SEED_ADMIN_PASSWORD")
	if password == "" {
		slog.Error("SEED_ADMIN_PASSWORD is required")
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

	pool, err := database.ConnectDB(cfg)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var adminCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM users WHERE role = 'admin'").Scan(&adminCount); err != nil {
		slog.Error("failed to check existing admin accounts", "error", err)
		os.Exit(1)
	}

	if adminCount > 0 && !*force {
		slog.Error("an admin account already exists, use -force to create another one")
		os.Exit(1)
	}

	var adminId int
	err = pool.QueryRow(ctx, `
	INSERT INTO users (full_name, password, role, phone_number)
	VALUES ($1, $2, 'admin', $3)
	RETURNING id
	`, name, hashedPassword, phone).Scan(&adminId)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			slog.Error("phone number is already used by another user", "phone", phone)
			os.Exit(1)
		}

		slog.Error("failed to create admin account", "error", err)
		os.Exit(1)
	}

	fmt.Println("Admin account created successfully")
	fmt.Printf("  ID      : %d\n", adminId)
	fmt.Printf("  Name    : %s\n", name)
	fmt.Printf("  Phone   : %s\n", phone)
	fmt.Println("  Password: (hidden)")
	fmt.Println("Change the password after the first login via PATCH /api/v1/users/{id}.")
}

func validatePhone(phone string) error {
	if phone == "" {
		return errors.New("phone number is required, set SEED_ADMIN_PHONE")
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
