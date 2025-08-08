package main

import (
	"context"
	"io"
	"log"
	"time"

	"github.com/vandan/user/proto"
)

func callGetUsers(client proto.UserServiceClient){
	stream, err := client.GetUsers(context.Background(), &proto.NoParam{})
	if err != nil{
		log.Fatalf("could not get users %v", err)
	}

	for{
		user, err := stream.Recv()
		if err ==  io.EOF{
			break
		}
		if err != nil{
			log.Fatalf("error getting user %v", err)
		}
		log.Println(user)
		time.Sleep(2 * time.Second)
	}
	log.Println("Streaming finished")
}