package record

import (
	"context"

	"github.com/DanilNaum/secret-storage-server/internal/entity"
)

type repository interface {
	CreateRecord(context.Context, int, *entity.Record) (string, error)
	DeleteRecord(context.Context, int, string) error
	GetRecord(context.Context, int, string) (*entity.Record, error)
	ListRecords(context.Context, int) ([]*entity.RecordInfo, error)
	UpdateRecord(context.Context, int, *entity.Record) error
}

type recordUsecase struct {
	repo repository
}

// NewRecordUsecase will create new an recordUsecase object representation of record.Usecase interface
func NewRecordUsecase(repo repository) *recordUsecase {
	return &recordUsecase{repo}
}

func (u *recordUsecase) CreateRecord(ctx context.Context, userID int, record *entity.Record) (string, error) {
	return u.repo.CreateRecord(ctx, userID, record)
}
func (u *recordUsecase) DeleteRecord(ctx context.Context, userID int, recordID string) error {
	return u.repo.DeleteRecord(ctx, userID, recordID)
}
func (u *recordUsecase) GetRecord(ctx context.Context, userID int, recordID string) (*entity.Record, error) {
	return u.repo.GetRecord(ctx, userID, recordID)
}
func (u *recordUsecase) ListRecords(ctx context.Context, userID int) ([]*entity.RecordInfo, error) {
	return u.repo.ListRecords(ctx, userID)
}
func (u *recordUsecase) UpdateRecord(ctx context.Context, userID int, record *entity.Record) error {
	return u.repo.UpdateRecord(ctx, userID, record)
}
