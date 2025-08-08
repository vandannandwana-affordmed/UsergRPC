package main

import (
	"context"
	"log"

	"github.com/vandan/user/proto"
)

func callRegisterUser(client proto.UserServiceClient, registerReq *proto.RegisterUserRequest) {
	registerRes, err := client.RegisterUser(context.Background(), registerReq)
	if err != nil {
		log.Fatalf("error while register %v", err)
	}
	log.Println(registerRes.Message)
}
