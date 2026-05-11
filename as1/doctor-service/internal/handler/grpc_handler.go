package handler

import (
	"context"
	"errors"

	"doctor-service/internal/model"
	"doctor-service/internal/usecase"
	pb "doctor-service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DoctorHandler struct {
	pb.UnimplementedDoctorServiceServer
	uc *usecase.DoctorUseCase
}

func NewDoctorHandler(uc *usecase.DoctorUseCase) *DoctorHandler {
	return &DoctorHandler{uc: uc}
}

func (h *DoctorHandler) CreateDoctor(ctx context.Context, req *pb.CreateDoctorRequest) (*pb.DoctorResponse, error) {
	d, err := h.uc.CreateDoctor(req.FullName, req.Specialization, req.Email)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(d), nil
}

func (h *DoctorHandler) GetDoctor(ctx context.Context, req *pb.GetDoctorRequest) (*pb.DoctorResponse, error) {
	d, err := h.uc.GetDoctorByID(req.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(d), nil
}

func (h *DoctorHandler) ListDoctors(ctx context.Context, req *pb.ListDoctorsRequest) (*pb.ListDoctorsResponse, error) {
	doctors, err := h.uc.GetAllDoctors()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*pb.DoctorResponse, len(doctors))
	for i, d := range doctors {
		out[i] = toProto(d)
	}
	return &pb.ListDoctorsResponse{Doctors: out}, nil
}

func toProto(d model.Doctor) *pb.DoctorResponse {
	return &pb.DoctorResponse{
		Id:             d.ID,
		FullName:       d.FullName,
		Specialization: d.Specialization,
		Email:          d.Email,
	}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, model.ErrDoctorNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrFullNameRequired),
		errors.Is(err, model.ErrEmailRequired):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, model.ErrEmailExists):
		return status.Error(codes.AlreadyExists, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
