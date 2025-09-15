package main

import (
	"context"
	"fmt"
	proto "grpc/proto"
)

type AuthServer struct {
	proto.UnimplementedAuthServerServer
	User map[string]string
}

func (s *AuthServer) Signup(ctx context.Context, req *proto.SignupRequest) (*proto.AuthResponse, error) {
	if _, exist := s.User[req.Name]; exist {
		return &proto.AuthResponse{Message: "User alredy exist", Sucess: false}, nil
	}
	s.User[req.Name] = req.Password
	fmt.Println("New user registerd")
	return &proto.AuthResponse{Message: "Sign up sucessfull", Sucess: true}, nil
}

func (s *AuthServer) Login(ctx context.Context, req *proto.LoginRequest) (*proto.AuthResponse, error) {
	if pwd, exist := s.User[req.Name]; exist && pwd == req.Password {
		return &proto.AuthResponse{Message: "Login sucessfull", Sucess: true}, nil
	}
	return &proto.AuthResponse{Message: "Invalid credential", Sucess: false}, nil
}
