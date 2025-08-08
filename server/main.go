package main

import (
	"log"
	"net"
	"time"

	"github.com/vandan/user/proto"
	"google.golang.org/grpc"
)

type User struct {
	name     string
	email    string
	password string
	joinTime time.Time
}

var users = []User{}

const (
	port = ":8080"
)

type userServer struct {
	proto.UserServiceServer
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("error while listening server %v", err)
	}

	grpcServer := grpc.NewServer()
	proto.RegisterUserServiceServer(grpcServer, &userServer{})
	log.Printf("server started at %v", lis.Addr())

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to start grpcServer %v", err)
	}
}