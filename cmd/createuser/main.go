package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"golang.org/x/crypto/bcrypt"
	"grouchoboy.com/aml/internal/db"
	_ "modernc.org/sqlite"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

// run creates the default development user in the migrated local database.
func run() error {
	conn, err := sql.Open("sqlite", "file:./app.db?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer conn.Close()

	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	id, err := db.New(conn).CreateUser(context.Background(), db.CreateUserParams{
		Email:        "manu@example.com",
		PasswordHash: string(hash),
	})
	if err != nil {
		return fmt.Errorf("create development user: %w", err)
	}

	fmt.Printf("created development user manu@example.com (id=%d)\n", id)
	return nil
}
