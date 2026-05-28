package main

import (
	"context"
	"fmt"
	"log"
	"net"

	pb "example.com/grpc-gray-demo/gen/user/v1"

	"google.golang.org/grpc"
)

type server struct {
	pb.UnimplementedUserServiceServer
}

func (s *server) GetUser(
	ctx context.Context,
	req *pb.GetUserRequest,
) (*pb.GetUserResponse, error) {

	return &pb.GetUserResponse{
		Version: "v1",
	}, nil
}

func main() {

	lis, err := net.Listen("tcp", ":9001")
	if err != nil {
		panic(err)
	}

	s := grpc.NewServer()

	pb.RegisterUserServiceServer(
		s,
		&server{},
	)

	fmt.Println("server v1 running at :9001")

	log.Fatal(s.Serve(lis))
}
