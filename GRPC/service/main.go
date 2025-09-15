package main

import (
	"grpc-demo/proto"
	"log"
	"net"

	"google.golang.org/grpc"
)

func main(){
	lis,err:=net.Listen("tcp",":50051")
	if err!=nil{
		log.Fatal(err)
	}
	grpcserver:=grpc.NewServer()
	auth:=&AuthServer{User: map[string]string{}}
	proto.RegisterAuthServerServer(grpcserver,auth)

	if err:=grpcserver.Serve(lis);err!=nil{
		log.Fatal(err)
	}
}