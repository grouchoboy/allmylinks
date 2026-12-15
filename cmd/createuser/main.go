package main

import (
	"context"
	"database/sql"
	"flag"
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

func run() error {
	flag.Parse()
	if flag.NArg() != 1 {
		return fmt.Errorf("email is required")
	}
	email := flag.Arg(0)
	fmt.Println(email)

	conn, err := sql.Open("sqlite", "file:./app.db?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() {
		_ = conn.Close()
	}()

	hash, err := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	id, err := db.New(conn).CreateUser(context.Background(), db.CreateUserParams{
		Email:        email,
		PasswordHash: string(hash),
	})
	if err != nil {
		return fmt.Errorf("create development user: %w", err)
	}

	fmt.Printf("created development user manu@example.com (id=%d)\n", id)
	return nil
}
