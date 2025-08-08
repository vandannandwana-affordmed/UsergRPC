package main

import (
	"log"

	"github.com/vandan/user/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	port = ":8080"
)

func main() {
	conn, err := grpc.NewClient("localhost"+port, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect %v", err)
	}
	defer conn.Close()

	client := proto.NewUserServiceClient(conn)

	registerReq := &proto.RegisterUserRequest{
		Name:     "Vandan",
		Email:    "vandan@gmail.com",
		Password: "1234",
	}
	callRegisterUser(client, registerReq)

	loginReq := &proto.LoginRequest{
		Email:    "vandan@gmail.com",
		Password: "1234",
	}
	callLoginUser(client, loginReq)

	callGetUsers(client)

	//Start Chatting with server using Bi-Directional
	chats := []string{"Hello1", "Hello2", "Hello3"}
	callChatUser(client, chats)
}
