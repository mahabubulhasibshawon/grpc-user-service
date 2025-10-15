package main

import (
	"context"
	"log"
	"time"

	pb "github.com/mahabubulhasibshawon/grpc-user-service/proto"
	"google.golang.org/grpc"
)

func main() {
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	client := pb.NewUserServiceClient(conn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*3)
	defer cancel()

	// Create new user
	res, err := client.CreateUser(ctx, &pb.CreateUserRequest{
		Name:     "MT",
		Email:    "mt@example.com",
		Password: "1234",
	})
	if err != nil {
		log.Fatalf("CreateUser failed: %v", err)
	}
	log.Printf("✅ Created User: %v", res.User)

	// Get user by ID
	getRes, err := client.GetUser(ctx, &pb.GetUserRequest{Id: res.User.Id})
	if err != nil {
		log.Fatalf("GetUser failed: %v", err)
	}
	log.Printf("📄 Retrieved User: %v", getRes.User)

	// List users
	listRes, err := client.ListUsers(ctx, &pb.Empty{})
	if err != nil {
		log.Fatalf("ListUsers failed: %v", err)
	}
	log.Printf("👥 All Users: %v", listRes.Users)
}
