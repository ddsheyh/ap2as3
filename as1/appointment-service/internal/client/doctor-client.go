package client

import (
	"context"

	doctorpb "doctor-service/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
)

type DoctorClient struct {
	client doctorpb.DoctorServiceClient
	conn   *grpc.ClientConn
}

func NewDoctorClient(addr string) (*DoctorClient, error) {
	conn, err := grpc.Dial(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &DoctorClient{
		client: doctorpb.NewDoctorServiceClient(conn),
		conn:   conn,
	}, nil
}

func (c *DoctorClient) Close() {
	c.conn.Close()
}

func (c *DoctorClient) DoctorExists(ctx context.Context, doctorID string) (bool, error) {
	_, err := c.client.GetDoctor(ctx, &doctorpb.GetDoctorRequest{Id: doctorID})
	if err != nil {
		if st, ok := status.FromError(err); ok && st.Code() == codes.NotFound {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
