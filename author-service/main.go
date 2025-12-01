package main

import (
	"author-service/config"
	"author-service/models"
	"context"
	"fmt"
	"log"
	"net"

	apb "author-service/author/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	port = ":50052"
)

type ManageAuthor struct {
	apb.UnimplementedManageAuthorServer
	author config.UseCaseAuthor
}

func (a *ManageAuthor) AddAuthor(ctx context.Context, newAuthor *apb.AddAuthorRequest) (*apb.AuthorResponse, error) {
	newAuthorName := newAuthor.GetAuthorName()
	if newAuthorName == "" {
		return nil, status.Error(codes.InvalidArgument, "Invaild New Author: must not empty")
	}

	_, err := a.author.FindByName(&newAuthorName)
	if err == nil {
		return nil, status.Errorf(codes.AlreadyExists, "Author Name %s is exists", newAuthor.GetAuthorName())
	}

	author, err := a.author.Create(&newAuthorName)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Create Author Failed: %v", err)
	}

	return &apb.AuthorResponse{
		Id:         int64(author.ID),
		AuthorName: author.AuthorName,
	}, nil
}

func (a *ManageAuthor) GetAllAuthor(ctx context.Context, _ *apb.ListAuthorRequest) (*apb.ListAuthorResponse, error) {
	authors, err := a.author.FindAll()
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Something Wrong.")
	}

	if len(authors) == 0 {
		return &apb.ListAuthorResponse{Authors: nil}, nil
	}

	listAuthor := make([]*apb.AuthorResponse, 0, len(authors))
	for _, author := range authors {
		listAuthor = append(listAuthor, &apb.AuthorResponse{
			Id:         int64(author.ID),
			AuthorName: author.AuthorName,
		})
	}

	return &apb.ListAuthorResponse{
		Authors: listAuthor,
	}, nil
}

func (a *ManageAuthor) GetAuthorById(ctx context.Context, authorId *apb.AuthorIdRequest) (*apb.AuthorResponse, error) {
	author, err := a.author.FindById(authorId.Id)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "Something Wrong.")
	}

	return &apb.AuthorResponse{
		Id:         authorId.Id,
		AuthorName: author.AuthorName,
	}, nil
}

func (a *ManageAuthor) UpdateAuthor(ctx context.Context, udpateAuthor *apb.UpdateAuthorRequest) (*apb.AuthorResponse, error) {
	updateAuthor := udpateAuthor.GetAuthorName()
	if updateAuthor == "" {
		return nil, status.Error(codes.InvalidArgument, "Invaild New Author: must not empty")
	}
	updated, err := a.author.Update(udpateAuthor.GetId(), &udpateAuthor.AuthorName)
	if err != nil {
		return nil, status.Errorf(codes.NotFound, "update fail: %v", err)
	}

	return &apb.AuthorResponse{
		Id:         int64(updated.ID),
		AuthorName: updated.AuthorName,
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalln("Listen port " + port + " Failed.")
	}

	db, err := config.InitDB()
	if err != nil {
		log.Fatalln("Fail connect Database.")

	}

	if err = db.AutoMigrate(&models.Author{}); err != nil {
		panic(fmt.Sprintf("Auto Migrate Not Successful... %v", err))
	}

	newUsecaseAuthor := config.NewUseCaseAuthorImplement(db)

	grpcServer := grpc.NewServer()
	apb.RegisterManageAuthorServer(grpcServer, &ManageAuthor{author: newUsecaseAuthor})

	log.Printf("Server Listening port: " + port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
