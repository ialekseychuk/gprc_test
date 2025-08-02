package main

import (
	"context"
	"fmt"
	"log"

	userpb "github.com/ialekseychuk/gprc_test/gen/go/user/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)


func main() {
	opts := []grpc.DialOption{
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	}
	conn, err := grpc.Dial("localhost:50051", opts...)
	if err != nil {
		log.Fatal("failed to connect:", err)
	}
	defer conn.Close()

	client := userpb.NewUserServiceClient(conn)
	res, err := client.GetUser(context.Background(), &userpb.GetUserRequest{
		Uuid: "123e4567-e89b-12d3-a456-426614174000",
	})
	

	fmt.Println("Response:", res.User.Uuid)
}
