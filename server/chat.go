package main

import (
	"io"
	"log"

	"github.com/vandan/user/proto"
)

func (s *userServer) Chat(stream proto.UserService_ChatServer) error{

	for{
		req, err := stream.Recv()
		if err == io.EOF{
			return nil
		}
		if err != nil || req.Message == ""{
			println("error while getting request", err)
			continue
		}
		res := &proto.MessageResponse{
			Message: "Server, "+req.Message,
		}
		
		log.Printf("Got chat %v", req.Message)
		if err := stream.Send(res); err != nil{
			println("error while sending response", err)
			return err
		}
	}

}