package main

import (
	"allmylinks/internal/storage"
	"allmylinks/internal/web"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/alexedwards/scs/sqlite3store"
	"github.com/alexedwards/scs/v2"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
	}))

	tmplCache, err := web.NewTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	db, err := sql.Open("sqlite", "file:app.db?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)")
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	err = createDefaultUser(db, logger)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}

	sessionManager := scs.New()
	sessionManager.Store = sqlite3store.New(db)
	sessionManager.Lifetime = 12 * time.Hour
	sessionManager.Cookie.Secure = true

	app := web.Application{
		Logger:        logger,
		TemplateCache: tmplCache,
		DB:            db,
		Storage: &storage.Storage{
			Users: storage.NewUserStorage(db),
		},
		SessionManager: sessionManager,
	}

	logger.Info("server running on port 8080")
	err = http.ListenAndServe(":8080", app.Routes())
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
}

func createDefaultUser(db *sql.DB, logger *slog.Logger) error {
	var usersCount int
	err := db.QueryRow(`select count(*) from users`).Scan(&usersCount)
	if err != nil {
		return fmt.Errorf("unable to count users: %w", err)
	}
	logger.Info("users count", "users_count", usersCount)
	if usersCount == 0 {
		logger.Info("creating default user user@example.com")
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte("password"), 12)
		if err != nil {
			return fmt.Errorf("unable to generate hashed password: %w", err)
		}
		_, err = db.Exec(`
			insert into users (email, hashed_password)
			values ('user@example.com', $1)`, string(hashedPassword),
		)
		if err != nil {
			return fmt.Errorf("unable to insert default user: %w", err)
		}
	}

	return nil
}
