package main

import (
	"context"
	"io"
	"log"
	"time"

	"github.com/vandan/user/proto"
)

func callChatUser(client proto.UserServiceClient, chats []string){

	stream, err := client.Chat(context.Background())
	if err != nil{
		log.Fatalf("error connecting %v", err)
	}

	done := make(chan bool)
	
	go func(){
		for{
			chat, err := stream.Recv()
			if err == io.EOF{
				break
			}
			if err != nil{
				log.Fatalf("error getting chats %v", err)
			}
			log.Println(chat)
		}
		close(done)
	}()

	for _, chat := range chats{
		req := &proto.MessageResponse{
			Message: chat,
		}
		if err := stream.Send(req); err != nil{
			log.Fatalf("error while sending chat %v", err)
		}
		time.Sleep(2 * time.Second)
	}
	if err := stream.CloseSend(); err != nil{
		log.Fatalf("error while closing %v", err)
	}
	<- done
	log.Println("Chatting Done")
}