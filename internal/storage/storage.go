package storage

import (
	"context"
	"errors"

	"github.com/DanilNaum/secret-storage-server/internal/entity"
	"github.com/jackc/pgconn"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v4"
	"github.com/jackc/pgx/v4/pgxpool"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrNotFound          = errors.New("not found")
)

type storage struct {
	conn *pgxpool.Pool
}

// NewStorage creates a new storage instance with the provided database connection pool.
// It returns a pointer to the storage struct.
func NewStorage(conn *pgxpool.Pool) *storage {
	return &storage{
		conn: conn,
	}
}

func (s *storage) CreateUser(ctx context.Context, user *entity.UserDTO) (int, error) {
	query := "INSERT INTO users (login, password_hash, salt) VALUES ($1, $2, $3) RETURNING uuid"

	var id int
	err := s.conn.QueryRow(ctx, query, user.Login, user.PasswordHash, user.Salt).Scan(&id)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) {
			if pgErr.Code == pgerrcode.UniqueViolation {
				return 0, ErrUserAlreadyExists
			}
		}
		return 0, err
	}
	return id, nil
}

func (s *storage) GetUserByLogin(ctx context.Context, login string) (*entity.UserDTO, error) {
	query := "SELECT uuid, login, password_hash, salt FROM users WHERE login = $1"

	var user entity.UserDTO
	err := s.conn.QueryRow(ctx, query, login).Scan(&user.ID, &user.Login, &user.PasswordHash, &user.Salt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

// func (s *storage) CreateRecord(ctx context.Context, userID int, record *entity.Record) (string, error) {
// 	query
// }
// func (s *storage) DeleteRecord(ctx context.Context, userID int, recordID string) error {

// }
// func (s *storage) GetRecord(ctx context.Context, userID int, recordID string) (*entity.Record, error) {

// }
// func (s *storage) ListRecords(ctx context.Context, userID int) ([]*entity.RecordInfo, error) {

// }
// func (s *storage) UpdateRecord(ctx context.Context, userID int, record *entity.Record) error {

// }
