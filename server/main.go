package main

import (
	"context"
	"log"
	"net"

	pb "github.com/mahabubulhasibshawon/grpc-user-service/proto"
	"github.com/mahabubulhasibshawon/grpc-user-service/internal/db"
	"google.golang.org/grpc"
)

type userServer struct {
	pb.UnimplementedUserServiceServer
	repo *db.UserRepo
}

func (s *userServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	user, err := s.repo.CreateUser(req)
	if err != nil {
		return nil, err
	}
	return &pb.CreateUserResponse{User: user}, nil
}

func (s *userServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserResponse, error) {
	user, err := s.repo.GetUser(req.Id)
	if err != nil {
		return nil, err
	}
	return &pb.GetUserResponse{User: user}, nil
}

func (s *userServer) ListUsers(ctx context.Context, _ *pb.Empty) (*pb.ListUsersResponse, error) {
	users, err := s.repo.ListUsers()
	if err != nil {
		return nil, err
	}
	return &pb.ListUsersResponse{Users: users}, nil
}

func main() {
	dbConn := db.ConnectDB()
	defer dbConn.Close()

	repo := db.NewUserRepo(dbConn)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	server := grpc.NewServer()
	pb.RegisterUserServiceServer(server, &userServer{repo: repo})

	log.Println("🚀 gRPC User Service running with PostgreSQL on port 50051")
	if err := server.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
