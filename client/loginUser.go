package main

import (
	"context"
	"log"

	"github.com/vandan/user/proto"
)

func callLoginUser(client proto.UserServiceClient, loginReq *proto.LoginRequest){
	loginRes, err := client.LoginUser(context.Background(), loginReq)
	if err != nil{
		log.Fatalf("error while register %v", err)
	}
	log.Println(loginRes.Message)
}