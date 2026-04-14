package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/jackc/pgx/stdlib"
	"github.com/joho/godotenv"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

func main() {
	fmt.Println("=== Bocilmayo Seeder ===")
	fmt.Println("Pilih mode seed:")
	fmt.Println("1. Seed superadmin user saja")
	fmt.Println("2. Seed permissions & roles saja")
	fmt.Println("3. Seed SEMUA (permissions, roles, superadmin)")
	fmt.Print("Masukkan pilihan [1/2/3]: ")

	var choice int
	_, err := fmt.Scanln(&choice)
	if err != nil || (choice < 1 || choice > 3) {
		fmt.Println("Pilihan tidak valid. Keluar.")
		return
	}

	if choice == 2 {
		seedPermRoleOnly()
		return
	}

	if choice == 1 {
		seedSuperadminOnly()
		return
	}

	// choice == 3
	seedAll()
}

func seedPermRoleOnly() {
	ctx, db, cancel := openDBWithEnv()
	defer cancel()
	defer db.Close()
	if err := seedPermissionsAndRoles(ctx, db); err != nil {
		log.Fatalf("failed to seed permissions and roles: %v", err)
	}
	fmt.Println("Seed permissions & roles selesai.")
}

func seedSuperadminOnly() {
	username, password, phone, countryCode := promptSuperadmin()
	_, db, cancel := openDBWithEnv()
	defer cancel()
	defer db.Close()
	models := data.NewModels(db)
	user := &data.User{
		Username:    username,
		PhoneNumber: phone,
		CountryCode: countryCode,
		Image:       "",
		Verified:    true,
	}
	if err := user.SetPassword(password); err != nil {
		log.Fatalf("failed to hash password: %v", err)
	}
	if err := models.Users.InsertOne(user); err != nil {
		log.Fatalf("failed to insert superadmin user: %v", err)
	}
	superadminRole, err := models.Roles.GetOneByName(data.RoleSuperAdmin)
	if err != nil {
		log.Fatalf("failed to resolve superadmin role: %v", err)
	}
	if err := models.Roles.AssignOneForUser(user.ID, superadminRole.ID); err != nil {
		log.Fatalf("failed to assign superadmin role: %v", err)
	}
	fmt.Printf("Superadmin user berhasil dibuat:\n  id: %d\n  username: %s\n  phone: +%s%s\n", user.ID, user.Username, countryCode, phone)
}

func seedAll() {
	username, password, phone, countryCode := promptSuperadmin()
	ctx, db, cancel := openDBWithEnv()
	defer cancel()
	defer db.Close()
	if err := seedPermissionsAndRoles(ctx, db); err != nil {
		log.Fatalf("failed to seed permissions and roles: %v", err)
	}
	models := data.NewModels(db)
	user := &data.User{
		Username:    username,
		PhoneNumber: phone,
		CountryCode: countryCode,
		Image:       "",
		Verified:    true,
	}
	if err := user.SetPassword(password); err != nil {
		log.Fatalf("failed to hash password: %v", err)
	}
	if err := models.Users.InsertOne(user); err != nil {
		log.Fatalf("failed to insert superadmin user: %v", err)
	}
	superadminRole, err := models.Roles.GetOneByName(data.RoleSuperAdmin)
	if err != nil {
		log.Fatalf("failed to resolve superadmin role: %v", err)
	}
	if err := models.Roles.AssignOneForUser(user.ID, superadminRole.ID); err != nil {
		log.Fatalf("failed to assign superadmin role: %v", err)
	}
	fmt.Printf("Seed selesai. Superadmin user:\n  id: %d\n  username: %s\n  phone: +%s%s\n", user.ID, user.Username, countryCode, phone)
}

func promptSuperadmin() (username, password, phone, countryCode string) {
	fmt.Print("Masukkan username superadmin: ")
	fmt.Scanln(&username)
	fmt.Print("Masukkan password superadmin: ")
	fmt.Scanln(&password)
	fmt.Print("Masukkan nomor HP (tanpa kode negara): ")
	fmt.Scanln(&phone)
	fmt.Print("Masukkan kode negara tanpa tanda + [default 62]: ")
	fmt.Scanln(&countryCode)
	if countryCode == "" {
		countryCode = "62"
	}
	return
}

func openDBWithEnv() (context.Context, *sql.DB, context.CancelFunc) {
	env := os.Getenv("BOCILMAYO_ENV")
	if env == "" {
		env = "development"
	}
	godotenv.Load(".env." + env)
	godotenv.Load()
	dsn := os.Getenv("BOCILMAYO_DB_DSN")
	if dsn == "" {
		log.Fatal("BOCILMAYO_DB_DSN environment variable is not set")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	if err := db.PingContext(ctx); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	return ctx, db, cancel
}

func seedPermissionsAndRoles(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	// Insert permissions (skip existing)
	permissions := []struct{ code, description string }{
		{"front:sign_in", "Permission to sign in to front page"},
		{"front:sign_out", "Permission to sign out from front page"},
		{"front:activate_account", "Permission to activate account via OTP"},
		{"front:request_otp", "Permission to request a new OTP code"},
		{"front:password_reset", "Permission to reset account password"},
		{"front:update_user", "Permission to update own user profile"},
		{"dashboard:sign_in", "Permission to sign in to dashboard"},
		{"dashboard:sign_out", "Permission to sign out from dashboard"},
	}
	for _, p := range permissions {
		_, err := tx.ExecContext(ctx,
			`insert into permissions (code, description) values ($1, $2) on conflict (code) do nothing`,
			p.code, p.description,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("inserting permission %q: %w", p.code, err)
		}
	}

	// Insert roles (skip existing)
	roles := []struct{ name, description string }{
		{"user", "Default role for regular users"},
		{"superadmin", "Role for administrators with full access"},
	}
	for _, r := range roles {
		_, err := tx.ExecContext(ctx,
			`insert into roles (name, description) values ($1, $2) on conflict (name) do nothing`,
			r.name, r.description,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("inserting role %q: %w", r.name, err)
		}
	}

	// Assign permissions to 'user' role
	userPerms := []string{
		"front:sign_in", "front:sign_out", "front:activate_account",
		"front:request_otp", "front:password_reset", "front:update_user",
	}
	for _, code := range userPerms {
		_, err := tx.ExecContext(ctx, `
			insert into role_permission_mappings (role_id, permission_id)
			select r.id, p.id from roles r, permissions p
			where r.name = 'user' and p.code = $1
			on conflict do nothing`, code,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("assigning permission %q to user: %w", code, err)
		}
	}

	// Assign permissions to 'superadmin' role
	adminPerms := []string{"dashboard:sign_in", "dashboard:sign_out"}
	for _, code := range adminPerms {
		_, err := tx.ExecContext(ctx, `
			insert into role_permission_mappings (role_id, permission_id)
			select r.id, p.id from roles r, permissions p
			where r.name = 'superadmin' and p.code = $1
			on conflict do nothing`, code,
		)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("assigning permission %q to superadmin: %w", code, err)
		}
	}

	fmt.Println("permissions and roles seeded")
	return tx.Commit()
}
