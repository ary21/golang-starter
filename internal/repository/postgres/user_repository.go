package postgres

import (
    "context"
    "database/sql"
    "errors"
    "fmt"
    "strings"

    "github.com/google/uuid"
    "github.com/jackc/pgx/v5/pgconn"
    "github.com/ekonurarifin/myapp/internal/domain"
)

type userRepository struct {
    db *sql.DB
}

// NewUserRepository create new instance of userRepository
func NewUserRepository(db *sql.DB) domain.UserRepository {
    return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
    query := `
        INSERT INTO users (name, email, password, role, is_active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
        RETURNING id, created_at, updated_at
    `

    err := r.db.QueryRowContext(
        ctx, query,
        user.Name, user.Email, user.Password, user.Role, user.IsActive,
    ).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) {
            if pgErr.Code == "23505" { // unique violation
                return domain.ErrAlreadyExists
            }
        }
        return fmt.Errorf("failed to create user: %w", err)
    }

    return nil
}

func (r *userRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
    query := `
        SELECT id, name, email, password, role, is_active, created_at, updated_at, deleted_at
        FROM users
        WHERE id = $1 AND deleted_at IS NULL
    `

    user := &domain.User{}
    err := r.db.QueryRowContext(ctx, query, id).Scan(
        &user.ID, &user.Name, &user.Email, &user.Password, &user.Role,
        &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
    )

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, fmt.Errorf("failed to find user by id: %w", err)
    }

    return user, nil
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
    query := `
        SELECT id, name, email, password, role, is_active, created_at, updated_at, deleted_at
        FROM users
        WHERE email = $1 AND deleted_at IS NULL
    `

    user := &domain.User{}
    err := r.db.QueryRowContext(ctx, query, email).Scan(
        &user.ID, &user.Name, &user.Email, &user.Password, &user.Role,
        &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
    )

    if err != nil {
        if errors.Is(err, sql.ErrNoRows) {
            return nil, domain.ErrNotFound
        }
        return nil, fmt.Errorf("failed to find user by email: %w", err)
    }

    return user, nil
}

func (r *userRepository) FindAll(ctx context.Context, filter domain.UserFilter) ([]*domain.User, int64, error) {
    // Basic dynamic query building logic
    var (
        conditions []string
        args       []interface{}
        argCounter = 1
    )

    query := `SELECT id, name, email, password, role, is_active, created_at, updated_at, deleted_at FROM users`
    countQuery := `SELECT COUNT(*) FROM users`

    conditions = append(conditions, "deleted_at IS NULL")

    if filter.Search != "" {
        conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", argCounter, argCounter))
        args = append(args, "%"+filter.Search+"%")
        argCounter++
    }

    if filter.Role != "" {
        conditions = append(conditions, fmt.Sprintf("role = $%d", argCounter))
        args = append(args, filter.Role)
        argCounter++
    }

    if filter.IsActive != nil {
        conditions = append(conditions, fmt.Sprintf("is_active = $%d", argCounter))
        args = append(args, *filter.IsActive)
        argCounter++
    }

    if len(conditions) > 0 {
        whereClause := " WHERE " + strings.Join(conditions, " AND ")
        query += whereClause
        countQuery += whereClause
    }

    // Total count calculation
    var total int64
    if err := r.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
        return nil, 0, fmt.Errorf("failed to count users: %w", err)
    }

    // Sorting and Pagination
    if filter.SortBy == "" {
        filter.SortBy = "created_at"
    }
    if filter.SortDir == "" {
        filter.SortDir = "DESC"
    }
    query += fmt.Sprintf(" ORDER BY %s %s", filter.SortBy, filter.SortDir)

    if filter.Limit > 0 {
        query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCounter, argCounter+1)
        offset := (filter.Page - 1) * filter.Limit
        args = append(args, filter.Limit, offset)
    }

    rows, err := r.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, 0, fmt.Errorf("failed to query users: %w", err)
    }
    defer rows.Close()

    var users []*domain.User
    for rows.Next() {
        user := &domain.User{}
        err := rows.Scan(
            &user.ID, &user.Name, &user.Email, &user.Password, &user.Role,
            &user.IsActive, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
        )
        if err != nil {
            return nil, 0, fmt.Errorf("failed to scan user: %w", err)
        }
        users = append(users, user)
    }

    return users, total, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
    query := `
        UPDATE users
        SET name = $1, email = $2, password = $3, role = $4, is_active = $5, updated_at = NOW()
        WHERE id = $6 AND deleted_at IS NULL
    `

    res, err := r.db.ExecContext(
        ctx, query,
        user.Name, user.Email, user.Password, user.Role, user.IsActive, user.ID,
    )

    if err != nil {
        var pgErr *pgconn.PgError
        if errors.As(err, &pgErr) {
            if pgErr.Code == "23505" {
                return domain.ErrAlreadyExists
            }
        }
        return fmt.Errorf("failed to update user: %w", err)
    }

    count, err := res.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get affected rows: %w", err)
    }

    if count == 0 {
        return domain.ErrNotFound
    }

    return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
    query := `UPDATE users SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
    
    res, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("failed to delete user: %w", err)
    }

    count, err := res.RowsAffected()
    if err != nil {
        return err
    }

    if count == 0 {
        return domain.ErrNotFound
    }

    return nil
}

func (r *userRepository) HardDelete(ctx context.Context, id uuid.UUID) error {
    query := `DELETE FROM users WHERE id = $1`
    
    res, err := r.db.ExecContext(ctx, query, id)
    if err != nil {
        return fmt.Errorf("failed to hard delete user: %w", err)
    }

    count, err := res.RowsAffected()
    if err != nil {
        return err
    }

    if count == 0 {
        return domain.ErrNotFound
    }

    return nil
}
