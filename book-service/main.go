package main

import (
	apb "book-service/author/proto"
	bpb "book-service/book/proto"
	"book-service/config"
	"book-service/models"
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

const (
	port = ":50051"
)

type server struct {
	bpb.UnimplementedManageBookServer
	db           *gorm.DB
	authorClient apb.ManageAuthorClient
}

func (s *server) AddBook(ctx context.Context, newBook *bpb.AddBookRequest) (*bpb.BookResponse, error) {
	if newBook.GetPrice() < 0 {
		return nil, status.Errorf(codes.InvalidArgument, "invalid price: must be >= 0")
	}
	if strings.TrimSpace(newBook.GetBookName()) == "" {
		return nil, status.Errorf(codes.InvalidArgument, "book name cannot be empty")
	}

	book := &models.Book{
		BookName: newBook.GetBookName(),
		Price:    newBook.GetPrice(),
		AuthorID: uint64(newBook.GetAuthorId()),
	}

	result := s.db.Create(book)
	if result.Error != nil {
		return nil, status.Errorf(codes.Internal, "create book not successful.")
	}

	return &bpb.BookResponse{
		Success: true,
		Message: "Create Book Successful",
		Book: &bpb.Book{
			Id:       int64(book.ID),
			BookName: book.BookName,
			Price:    book.Price,
			AuthorId: int64(book.AuthorID),
		},
	}, nil
}

func (s *server) GetAllBook(ctx context.Context, _ *bpb.ListBooksRequest) (*bpb.ListBooksResponse, error) {
	var books []models.Book

	result := s.db.Find(&books)
	if result.Error != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch books: %v", result.Error)
	}

	if len(books) == 0 {
		return &bpb.ListBooksResponse{
			Success: true,
			Message: "no books found",
			Books:   []*bpb.Book{},
		}, nil
	}

	mappingBook := make([]*bpb.Book, 0, len(books))

	for _, b := range books {
		mappingBook = append(mappingBook, &bpb.Book{Id: int64(b.ID), BookName: b.BookName, Price: b.Price, AuthorId: int64(b.AuthorID)})
	}

	return &bpb.ListBooksResponse{
		Success: true,
		Message: "Get All Book Successful...",
		Books:   mappingBook,
	}, nil
}

func (s *server) GetBook(ctx context.Context, bookId *bpb.BookIdRequest) (*bpb.BookResponse, error) {
	if bookId == nil || bookId.GetId() <= 0 {
		return nil, status.Errorf(codes.InvalidArgument, "invalid book_id: must be > 0")
	}

	var book models.Book
	result := s.db.First(&book, bookId.GetId())
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		return nil, status.Errorf(codes.NotFound, "book id %d not found", bookId.GetId())
	}
	if result.Error != nil {
		return nil, status.Errorf(codes.Internal, "db error: %v", result.Error)
	}

	ctxWithTimeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	author, err := s.authorClient.GetAuthorById(ctxWithTimeout, &apb.AuthorIdRequest{Id: int64(book.AuthorID)})
	if err != nil {
		return nil, err
	}

	return &bpb.BookResponse{
		Success: true,
		Message: fmt.Sprintf("get book by id %d", book.ID),
		Book: &bpb.Book{
			Id:       int64(book.ID),
			BookName: book.BookName,
			Price:    book.Price,
			AuthorId: int64(book.AuthorID),
			Author: &bpb.Author{
				Id:         author.Id,
				AuthorName: author.AuthorName,
			},
		},
	}, nil
}

func (s *server) DeleteBook(ctx context.Context, bookId *bpb.BookIdRequest) (*bpb.BookResponse, error) {
	if bookId.Id < 0 || bookId == nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid book_id: must be > 0")
	}

	ctxWithTimeout, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	result, err := s.GetBook(ctxWithTimeout, bookId)

	if err != nil {
		return nil, err
	}

	deleteResult := s.db.Delete(&models.Book{}, bookId.GetId())
	if deleteResult.Error != nil {
		return nil, status.Errorf(codes.Internal, "failed to delete book id %d: %v", bookId.GetId(), deleteResult.Error)
	}

	return &bpb.BookResponse{
		Success: true,
		Message: fmt.Sprintf("Book with id %d deleted successfully", bookId.GetId()),
		Book:    result.Book,
	}, nil
}

func (s *server) UpdateBook(ctx context.Context, updateBook *bpb.UpdateBookRequest) (*bpb.BookResponse, error) {
	if updateBook.GetId() < 0 || updateBook == nil {
		return nil, status.Errorf(codes.InvalidArgument, "invalid book_id: must be > 0")
	}

	var book models.Book
	result := s.db.First(&book, updateBook.GetId())
	if result.Error != nil {
		return nil, status.Errorf(codes.Internal, "failed to fetch book id %d: %v", book.ID, result.Error.Error())
	}

	if result.RowsAffected == 0 {
		return nil, status.Errorf(codes.NotFound, "book id %d not found: %v", book.ID, result.Error.Error())
	}

	update := map[string]interface{}{
		"book_name": updateBook.BookName,
		"price":     updateBook.Price,
		"author_id": updateBook.AuthorId,
	}

	if err := s.db.Model(&book).Updates(update).Error; err != nil {
		return nil, status.Errorf(codes.Internal, "failed to update book: %v", err)
	}

	return &bpb.BookResponse{
		Success: true,
		Message: fmt.Sprintf("update book id: %d", book.ID),
		Book: &bpb.Book{
			Id:       int64(book.ID),
			BookName: book.BookName,
			Price:    book.Price,
			AuthorId: int64(book.AuthorID),
		},
	}, nil
}

func main() {
	lis, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	if err = db.AutoMigrate(&models.Book{}); err != nil {
		panic(fmt.Sprintf("Auto Migrate Not Successful... %v", err))
	}

		creds := insecure.NewCredentials()

	conn, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(creds))
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer conn.Close()
	c := apb.NewManageAuthorClient(conn)

	grpcServer := grpc.NewServer()
	bpb.RegisterManageBookServer(grpcServer, &server{db: db, authorClient: c})

	log.Printf("Server is listening on port %v", port)

	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}

}
