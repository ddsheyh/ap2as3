package handler

import (
	"context"
	"errors"
	"time"

	"appointment-service/internal/model"
	"appointment-service/internal/usecase"
	pb "appointment-service/proto"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AppointmentHandler struct {
	pb.UnimplementedAppointmentServiceServer
	uc *usecase.AppointmentUseCase
}

func NewAppointmentHandler(uc *usecase.AppointmentUseCase) *AppointmentHandler {
	return &AppointmentHandler{uc: uc}
}

func (h *AppointmentHandler) CreateAppointment(ctx context.Context, req *pb.CreateAppointmentRequest) (*pb.AppointmentResponse, error) {
	a, err := h.uc.CreateAppointment(ctx, req.Title, req.Description, req.DoctorId)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(a), nil
}

func (h *AppointmentHandler) GetAppointment(ctx context.Context, req *pb.GetAppointmentRequest) (*pb.AppointmentResponse, error) {
	a, err := h.uc.GetAppointmentByID(req.Id)
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(a), nil
}

func (h *AppointmentHandler) ListAppointments(ctx context.Context, req *pb.ListAppointmentsRequest) (*pb.ListAppointmentsResponse, error) {
	appts, err := h.uc.GetAllAppointments()
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := make([]*pb.AppointmentResponse, len(appts))
	for i, a := range appts {
		out[i] = toProto(a)
	}
	return &pb.ListAppointmentsResponse{Appointments: out}, nil
}

func (h *AppointmentHandler) UpdateAppointmentStatus(ctx context.Context, req *pb.UpdateStatusRequest) (*pb.AppointmentResponse, error) {
	a, err := h.uc.UpdateAppointmentStatus(ctx, req.Id, model.Status(req.Status))
	if err != nil {
		return nil, toGRPCError(err)
	}
	return toProto(a), nil
}

func toProto(a model.Appointment) *pb.AppointmentResponse {
	return &pb.AppointmentResponse{
		Id:          a.ID,
		Title:       a.Title,
		Description: a.Description,
		DoctorId:    a.DoctorID,
		Status:      string(a.Status),
		CreatedAt:   a.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   a.UpdatedAt.Format(time.RFC3339),
	}
}

func toGRPCError(err error) error {
	switch {
	case errors.Is(err, model.ErrAppointmentNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrTitleRequired),
		errors.Is(err, model.ErrDoctorIDRequired),
		errors.Is(err, model.ErrInvalidStatus),
		errors.Is(err, model.ErrForbiddenTransition):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, model.ErrDoctorNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, model.ErrDoctorServiceDown):
		return status.Error(codes.Unavailable, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
