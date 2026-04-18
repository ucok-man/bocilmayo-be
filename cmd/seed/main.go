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
	seedSuperadminOnly()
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
