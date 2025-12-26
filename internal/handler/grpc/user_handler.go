package handler

import (
	"context"

	pb "github.com/Hamiduzzaman96/User---Servic/github.com/Hamiduzzaman96/User---Servic/proto/userpb"
	"github.com/Hamiduzzaman96/User---Servic/internal/usecase"
)

type Userhandler struct {
	usecase *usecase.UserUsecase
	pb.UnimplementedUserServiceServer
}

func NewUserHandler(u *usecase.UserUsecase) *Userhandler {
	return &Userhandler{usecase: u}
}

func (h *Userhandler) GetUserByID(ctx context.Context, req *pb.GetUserRequest) (*pb.UserResponse, error) {
	user, err := h.usecase.GetUserByID(ctx, req.Id)

	if err != nil {
		return nil, err
	}

	return &pb.UserResponse{
		Id:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}, nil
}
