package main

import (
	"context"
	"grpc-demo/proto"
	"log"
)



type AuthServer struct{
	proto.UnimplementedAuthServerServer
	User map[string]string
}

func (s *AuthServer)Signin(ctx context.Context,req *proto.SigninRequest)(*proto.AuthResponse,error){
	if _,exist:=s.User[req.Name];exist{
		return  &proto.AuthResponse{Message: "User alredy exist",Sucess: false},nil
	}
	s.User[req.Name]=req.Password
	log.Fatalf("New user Registerd :%s",req.Name)
	return  &proto.AuthResponse{Message: "Signup sucessfully",Sucess: false},nil
}

func (s *AuthServer)Login(ctx context.Context,req *proto.LoginRequest)(*proto.AuthResponse,error){
	if pwd,exixt:=s.User[req.Name];exixt && pwd==req.Password{
		return &proto.AuthResponse{Message: "Login sucessfull",Sucess: true},nil
	}

	return &proto.AuthResponse{Message: "Invalid credential",Sucess: false},nil
}
