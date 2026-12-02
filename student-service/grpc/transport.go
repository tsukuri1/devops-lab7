package grpc

import (
	"context"

	grpctransport "github.com/go-kit/kit/transport/grpc"

	"example.com/student-service/pb"
	"example.com/student-service/student"
	"example.com/student-service/transport"
)

type grpcServer struct {
	create  grpctransport.Handler
	getByID grpctransport.Handler
	group   grpctransport.Handler
	pb.UnimplementedStudentServiceServer
}

func NewGRPCServer(endpoints transport.Endpoints) pb.StudentServiceServer {
	options := []grpctransport.ServerOption{}

	return &grpcServer{
		create: grpctransport.NewServer(
			endpoints.Create, decodeGRPCCreateRequest, encodeGRPCCreateResponse, options...,
		),
		getByID: grpctransport.NewServer(
			endpoints.GetByID, decodeGRPCGetByIDRequest, encodeGRPCGetByIDResponse, options...,
		),
		group: grpctransport.NewServer(
			endpoints.ChangeGroup, decodeGRPCChangeGroupRequest, encodeGRPCChangeGroupResponse, options...,
		),
	}
}

func (s *grpcServer) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	_, resp, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.CreateResponse), nil
}

func (s *grpcServer) GetByID(ctx context.Context, req *pb.GetByIDRequest) (*pb.GetByIDResponse, error) {
	_, resp, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.GetByIDResponse), nil
}

func (s *grpcServer) ChangeGroup(ctx context.Context, req *pb.ChangeGroupRequest) (*pb.ChangeGroupResponse, error) {
	_, resp, err := s.group.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.ChangeGroupResponse), nil
}

// --- декодеры/энкодеры ---

func decodeGRPCCreateRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.CreateRequest)
	return transport.CreateRequest{
		Student: student.Student{
			FullName: req.FullName,
			Group:    req.Group,
			Gpa:      req.Gpa, EnrolledOn: req.EnrolledOn,
		},
	}, nil
}

func encodeGRPCCreateResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.CreateResponse)
	var errStr string
	if resp.Err != nil {
		errStr = resp.Err.Error()
	}
	return &pb.CreateResponse{Id: resp.ID, Error: errStr}, nil
}

func decodeGRPCGetByIDRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.GetByIDRequest)
	return transport.GetByIDRequest{ID: req.Id}, nil
}

func encodeGRPCGetByIDResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.GetByIDResponse)
	var errStr string
	if resp.Err != nil {
		errStr = resp.Err.Error()
	}
	return &pb.GetByIDResponse{
		Student: &pb.Student{
			Id: resp.Student.ID, FullName: resp.Student.FullName,
			Group: resp.Student.Group, Gpa: resp.Student.Gpa,
			EnrolledOn: resp.Student.EnrolledOn,
		},
		Error: errStr,
	}, nil
}

func decodeGRPCChangeGroupRequest(_ context.Context, grpcReq interface{}) (interface{}, error) {
	req := grpcReq.(*pb.ChangeGroupRequest)
	return transport.ChangeGroupRequest{ID: req.Id, Group: req.Group}, nil
}

func encodeGRPCChangeGroupResponse(_ context.Context, response interface{}) (interface{}, error) {
	resp := response.(transport.ChangeGroupResponse)
	var errStr string
	if resp.Err != nil {
		errStr = resp.Err.Error()
	}
	return &pb.ChangeGroupResponse{Error: errStr}, nil
}
