package api

import (
	"context"
	"log"

	"github.com/Braendie/auth-proto-chat/pkg/user_v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/emptypb"
)

type Server struct {
	user_v1.UnimplementedUserAPIServer
}

func New() *grpc.Server {
	s := grpc.NewServer()
	reflection.Register(s)
	user_v1.RegisterUserAPIServer(s, &Server{})

	return s
}

func (s *Server) Create(ctx context.Context, req *user_v1.CreateRequest) (*user_v1.CreateResponse, error) {
	log.Println("Create user:", req)
	return &user_v1.CreateResponse{}, nil
}

func (s *Server) Delete(ctx context.Context, req *user_v1.DeleteRequest) (*emptypb.Empty, error) {
	log.Println("Delete user:", req)
	return &emptypb.Empty{}, nil
}

func (s *Server) Get(ctx context.Context, req *user_v1.GetRequest) (*user_v1.GetResponse, error) {
	log.Println("Get user:", req)
	return &user_v1.GetResponse{}, nil
}

func (s *Server) Update(ctx context.Context, req *user_v1.UpdateRequest) (*emptypb.Empty, error) {
	log.Println("Update user:", req)
	return &emptypb.Empty{}, nil
}
