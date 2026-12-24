package main

import (
    "context"
    "database/sql"
    "fmt"
    "os"
    "time"

    _ "github.com/jackc/pgx/v5/stdlib"
)

var db *sql.DB

func connectDB() error {
    // Read database configuration
    dsn := os.Getenv("DATABASE_URL")

    if dsn == "" {
        return fmt.Errorf("DATABASE_URL is not set")
    }

    // Initialize the database handle
    pool, err := sql.Open("pgx", dsn)

		//A successful sql.Open() does not necessarily mean that we have established a successful network connection with PostgreSQL.Go can create the database handle without immediately establishing the underlying connection. A subsequent database operation or PingContext() can trigger that connection.

    if err != nil {
        return err
    }

    // Configure connection pool
    pool.SetMaxOpenConns(5)
    pool.SetMaxIdleConns(2)
    pool.SetConnMaxIdleTime(5 * time.Minute)
    pool.SetConnMaxLifetime(30 * time.Minute)

    // Create context with timeout
    ctx, cancel := context.WithTimeout(
        context.Background(),
        5*time.Second,
    )

    defer cancel()

    // Verify database connectivity
    err = pool.PingContext(ctx)

    if err != nil {
        pool.Close()
        return err
    }

    // Save the verified database handle
    db = pool

    return nil
}

func addUser(ctx context.Context, user User) (bool, error) {
    query := `
        INSERT INTO public.users (id, name, email, password_hash)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (email) DO NOTHING
    `

    result, err := db.ExecContext(
        ctx,
        query,
        user.ID,
        user.Name,
        user.Email,
        user.PasswordHash,
    )

    if err != nil {
        return false, err
    }

    rows, err := result.RowsAffected()

    if err != nil {
        return false, err
    }

    return rows == 1, nil
}

func findUserByEmail(ctx context.Context, email string) (User, error) {
    var user User

    query := `
        SELECT id, name, email, password_hash
        FROM public.users
        WHERE email = $1
    `

    err := db.QueryRowContext(ctx, query, email).Scan(
        &user.ID,
        &user.Name,
        &user.Email,
        &user.PasswordHash,
    )

    if err != nil {
        return User{}, err
    }

    return user, nil
}