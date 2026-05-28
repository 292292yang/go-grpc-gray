package main

import (
	"context"
	"fmt"
	"time"

	pb "example.com/grpc-gray-demo/gen/user/v1"
	"example.com/grpc-gray-demo/pkg/grpcgray"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

func main() {
	grpcgray.Register()
	conn, err := grpc.NewClient("gray:///user-service", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultServiceConfig(`
			{
			  "loadBalancingConfig": [
				{
				  "gray_balancer": {}
				}
			  ]
			}`,
		),
	)
	if err != nil {
		panic(err)
	}
	client := pb.NewUserServiceClient(conn)
	for i := 1; i <= 30; i++ {
		uid := int64(i)
		md := metadata.New(
			map[string]string{
				"uid": fmt.Sprintf("%d", uid),
			},
		)
		ctx := metadata.NewOutgoingContext(
			context.Background(),
			md,
		)
		resp, err := client.GetUser(
			ctx,
			&pb.GetUserRequest{
				Id: uid,
			},
		)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Printf("uid=%d -> version=%s\n", uid, resp.Version)
		time.Sleep(time.Second)
	}
}
