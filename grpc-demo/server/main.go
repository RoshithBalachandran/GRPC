package main

import (
	"fmt"
	"grpc/proto"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main() {
	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("failed to lisen ,%s", err)
	}
	grpcserver := grpc.NewServer()
	authserver := &AuthServer{User: make(map[string]string)}
	proto.RegisterAuthServerServer(grpcserver, authserver)

	fmt.Println("grpc server running on 50051")
	if err := grpcserver.Serve(lis); err != nil {
		log.Fatal(err)
	}
}
