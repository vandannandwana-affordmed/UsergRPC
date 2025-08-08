package main

import (
	"context"
	"time"

	"github.com/vandan/user/proto"
)

func (s *userServer) RegisterUser(_ context.Context, registerReq *proto.RegisterUserRequest) (*proto.MessageResponse, error) {
	var user = User{
		name:     registerReq.Name,
		email:    registerReq.Email,
		password: registerReq.Password,
		joinTime: time.Now(),
	}
	users = append(users, user)

	return &proto.MessageResponse{
		Message: "User Registered Successful",
	}, nil
}