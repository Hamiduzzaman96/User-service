package main

import (
	"log"
	"net"

	pb "github.com/Hamiduzzaman96/User---Servic/github.com/Hamiduzzaman96/User---Servic/proto/userpb"
	handler "github.com/Hamiduzzaman96/User---Servic/internal/handler/grpc"
	"github.com/Hamiduzzaman96/User---Servic/internal/repository"
	"github.com/Hamiduzzaman96/User---Servic/internal/usecase"
	"github.com/Hamiduzzaman96/User---Servic/pkg/database"
	"google.golang.org/grpc"
)

func main() {
	db, err := database.NewMySQL()

	if err != nil {
		log.Fatal(err)
	}

	repo := repository.NewUserRepository(db)

	uc := usecase.NewUserUsecase(repo)

	handler := handler.NewUserHandler(uc)

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatal(err)
	}

	server := grpc.NewServer()

	pb.RegisterUserServiceServer(server, handler)

	log.Println("gRPC server running on :50051")

	server.Serve(lis)

}
