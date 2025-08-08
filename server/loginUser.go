package main

import (
	"context"

	"github.com/vandan/user/proto"
)

func (s *userServer) LoginUser(_ context.Context, loginReq *proto.LoginRequest) (*proto.MessageResponse, error) {
	for _, user := range users {
		if user.email == loginReq.Email && user.password == loginReq.Password {
			return &proto.MessageResponse{
				Message: "User logged in Successfully",
			}, nil
		}
	}

	return &proto.MessageResponse{
		Message: "invalid email or password",
	}, nil
}