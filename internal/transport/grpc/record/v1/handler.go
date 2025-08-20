package record

import (
	"context"
	// "fmt"
	// "go/token"
	// "strings"

	"github.com/DanilNaum/secret-storage-server/internal/entity"
	"github.com/DanilNaum/secret-storage-server/pkg/grpcserver"
	pb "github.com/DanilNaum/secret-storage-server/pkg/proto"
	"google.golang.org/grpc"
	// "google.golang.org/grpc/codes"
	// "google.golang.org/grpc/status"
)


type JWTManager[T any] interface {
	ParseToken(tokenString string) (T, error)
}
type usecase interface {
	CreateRecord(context.Context, int, *entity.Record) (string, error)
	DeleteRecord(context.Context, int, string) error
	GetRecord(context.Context, int, string) (*entity.Record, error)
	ListRecords(context.Context, int) ([]*entity.RecordInfo, error)
	UpdateRecord(context.Context, int, *entity.Record) error

}

type grpcRecordHandler struct {
	pb.UnimplementedRecordServiceServer
	jwtManager JWTManager[int]
	usecase    usecase
	grpcserver.Handler
}


func NewGrpcRecordHandler(jwtManager JWTManager[int], usecase usecase) *grpcRecordHandler {
	return &grpcRecordHandler{jwtManager: jwtManager, usecase: usecase}
}

type request interface {
	GetAuthToken() string
}

func (h *grpcRecordHandler) GetUnaryInterseptors() []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{h.authUnaryInterceptor}
}

func (h *grpcRecordHandler) GetStreamInterseptors() []grpc.StreamServerInterceptor {
	return []grpc.StreamServerInterceptor{h.authStreamInterceptor}
}

func (h *grpcRecordHandler) RegisterServer(gRPC *grpc.Server) {
	pb.RegisterRecordServiceServer(gRPC, h)
}

func (h *grpcRecordHandler) CreateRecord(ctx context.Context, req *pb.CreateRecordRequest) (*pb.CreateRecordResponse, error) {
	userId, err := h.getUserId(ctx)
	if err != nil {
		return nil, err
	}
	id, err := h.usecase.CreateRecord(ctx ,userId, recordToEntityRecord(req.Record))
	if err != nil {
		return &pb.CreateRecordResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}
	return &pb.CreateRecordResponse{
		Success:  true,
		ServerId: id,
	}, nil

}

func (h *grpcRecordHandler) DeleteRecord(ctx context.Context, req *pb.DeleteRecordRequest) (*pb.DeleteRecordResponse, error) {
	userId, err := h.getUserId(ctx)
	if err != nil {
		return nil, err
	}
	err = h.usecase.DeleteRecord(ctx, userId, req.ServerId)
	if err != nil {
		return &pb.DeleteRecordResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}
	return &pb.DeleteRecordResponse{
		Success: true,
	}, nil
}

func (h *grpcRecordHandler) DownloadFile(req *pb.FileDownloadRequest, stream grpc.ServerStreamingServer[pb.FileDownloadResponse]) error {
	userId, err := h.getUserId(stream.Context())
	if err != nil {
		return err
	}
	_ = userId
	return nil
}

func (h *grpcRecordHandler) GetRecord(ctx context.Context, req *pb.GetRecordRequest) (*pb.GetRecordResponse, error) {
	userId, err := h.getUserId(ctx)
	if err != nil {
		return nil, err
	}
	record, err := h.usecase.GetRecord(ctx, userId, req.ServerId)
	if err != nil {
		return &pb.GetRecordResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}
	return &pb.GetRecordResponse{
		Success: true,
		Record:  recordFromEntityRecord(record),
	}, nil
}

func (h *grpcRecordHandler) ListRecords(ctx context.Context, req *pb.ListRecordsRequest) (*pb.ListRecordsResponse, error) {
	userId, err := h.getUserId(ctx)
	if err != nil {
		return nil, err
	}
	records, err := h.usecase.ListRecords(ctx, userId)
	if err != nil {
		return &pb.ListRecordsResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}
	return &pb.ListRecordsResponse{
		Success: true,
		Records: serverRecordsFromEntityRecordsInfo(records),
	}, nil
}

func (h *grpcRecordHandler) UpdateRecord(ctx context.Context, req *pb.UpdateRecordRequest) (*pb.UpdateRecordResponse, error) {
	userId, err := h.getUserId(ctx)
	if err != nil {
		return nil, err
	}
	err = h.usecase.UpdateRecord(ctx, userId, recordToEntityRecord(req.Record))
	if err != nil {
		return &pb.UpdateRecordResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}
	return &pb.UpdateRecordResponse{
		Success: true,
	}, nil
}

func (h *grpcRecordHandler) UploadFile(stream grpc.ClientStreamingServer[pb.FileUploadRequest, pb.FileUploadResponse]) error {
	userId, err := h.getUserId(stream.Context())
	if err != nil {
		return err
	}
	_ = userId
	return nil
}
