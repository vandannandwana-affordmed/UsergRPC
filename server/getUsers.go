package main

import "github.com/vandan/user/proto"

func (s *userServer) GetUsers(req *proto.NoParam, stream proto.UserService_GetUsersServer) error {
	for _, user := range users {
		if err := stream.Send(&proto.UserResponse{
			Name:  user.name,
			Email: user.email,
			Time:  user.joinTime.String(),
		}); err != nil {
			return err
		}
	}

	return nil
}