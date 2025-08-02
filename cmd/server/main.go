package main

import (
	"context"
	"log"
	"net"

	userpb "github.com/ialekseychuk/gprc_test/gen/go/user/v1"
	"google.golang.org/grpc"
)

type userService struct {}

func (s *userService) GetUser(_ context.Context, req *userpb.GetUserRequest) (*userpb.GetUserResponse, error) {
	return &userpb.GetUserResponse{
		User: &userpb.User{
			Uuid: req.Uuid,
			Fullname: "Test User",
		},
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal("failed to listen:", err)
	}
	grpcServer := grpc.NewServer()
	userpb.RegisterUserServiceServer(grpcServer, &userService{})
	grpcServer.Serve(lis)
}

// type UserServiceServer interface {
// 	GetUser(context.Context, *GetUserRequest) (*GetUserResponse, error)
// 	mustEmbedUnimplementedUserServiceServer()
// }
