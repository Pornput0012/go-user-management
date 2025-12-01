package main

import (
	apb "book-author-service/author/proto"
	bpb "book-author-service/book/proto"
	"context"
	"log"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

const (
	port = ":8080"
)

func main() {
	app := fiber.New()
	creds := insecure.NewCredentials()

	conn_book, err := grpc.NewClient("localhost:50051", grpc.WithTransportCredentials(creds))
	conn_author, err := grpc.NewClient("localhost:50052", grpc.WithTransportCredentials(creds))

	bookService := bpb.NewManageBookClient(conn_book)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer conn_book.Close()
	authorService := apb.NewManageAuthorClient(conn_author)
	if err != nil {
		log.Fatalf("Failed to create client: %v", err)
	}
	defer conn_author.Close()

	bookGroup := app.Group("/books")

	bookGroup.Get("/", func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		books, err := bookService.GetAllBook(ctx, &bpb.ListBooksRequest{})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(books)
	})

	bookGroup.Get("/:id", func(c *fiber.Ctx) error {
		bookId, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		book, err := bookService.GetBook(ctx, &bpb.BookIdRequest{Id: int64(bookId)})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(book)
	})

	bookGroup.Delete("/:id", func(c *fiber.Ctx) error {
		bookId, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		book, err := bookService.DeleteBook(ctx, &bpb.BookIdRequest{Id: int64(bookId)})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(book)
	})

	bookGroup.Post("/", func(c *fiber.Ctx) error {
		newBook := new(bpb.AddBookRequest)

		if err := c.BodyParser(newBook); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		book, err := bookService.AddBook(ctx, newBook)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(book)

	})

	bookGroup.Put("/:id", func(c *fiber.Ctx) error {
		bookId, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		updateBook := new(bpb.UpdateBookRequest)

		if err := c.BodyParser(updateBook); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		updateBook.Id = int64(bookId)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		book, err := bookService.UpdateBook(ctx, updateBook)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		return c.JSON(book)

	})

	authorGroup := app.Group("/authors")

	authorGroup.Post("/", func(c *fiber.Ctx) error {
		newAuthor := new(apb.AddAuthorRequest)

		if err := c.BodyParser(newAuthor); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		author, err := authorService.AddAuthor(ctx, newAuthor)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}

		return c.JSON(author)
	})

	authorGroup.Get("/", func(c *fiber.Ctx) error {

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		authors, err := authorService.GetAllAuthor(ctx, &apb.ListAuthorRequest{})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}

		return c.JSON(authors)
	})

	authorGroup.Get("/:id", func(c *fiber.Ctx) error {
		authorId, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		author, err := authorService.GetAuthorById(ctx, &apb.AuthorIdRequest{Id: int64(authorId)})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}

		return c.JSON(author)
	})

	authorGroup.Put("/:id", func(c *fiber.Ctx) error {
		authorId, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}

		updateAuthor := new(apb.UpdateAuthorRequest)
		if err := c.BodyParser(updateAuthor); err != nil {
			return c.Status(fiber.StatusBadRequest).SendString(err.Error())
		}
		updateAuthor.Id = int64(authorId)

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		author, err := authorService.UpdateAuthor(ctx, updateAuthor)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).SendString(err.Error())
		}

		return c.JSON(author)
	})

	log.Fatal(app.Listen(port))

}
