package config

import (
	"author-service/models"
	"errors"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type UseCaseAuthor interface {
	FindById(id int64) (*models.Author, error)
	FindAll() ([]models.Author, error)
	Create(authorName *string) (*models.Author, error)
	Update(id int64, UpdateAuthorName *string) (*models.Author, error)
	FindByName(authorName *string) (*models.Author, error)
}

type UseCaseAuthorImplement struct {
	db *gorm.DB
}

func (a *UseCaseAuthorImplement) FindAll() ([]models.Author, error) {
	var authors []models.Author
	if result := a.db.Find(&authors); result.Error != nil {
		return nil, result.Error
	}

	return authors, nil
}

func (a *UseCaseAuthorImplement) FindById(id int64) (*models.Author, error) {
	author := new(models.Author)

	if result := a.db.Find(author, id); result.Error != nil {
		return nil, result.Error
	}

	return author, nil
}

func (a *UseCaseAuthorImplement) Create(authorName *string) (*models.Author, error) {
	newAuthor := &models.Author{
		AuthorName: *authorName,
	}

	if result := a.db.Create(newAuthor); result.Error != nil {
		return nil, result.Error
	}
	return newAuthor, nil
}

func (a *UseCaseAuthorImplement) Update(id int64, UpdateAuthorName *string) (*models.Author, error) {
	existAuthor, err := a.FindById(id)
	if err != nil {
		return nil, errors.New("author not found")
	}

	existAuthor.AuthorName = *UpdateAuthorName

	if result := a.db.Save(existAuthor); result.Error != nil {
		return nil, result.Error
	}
	return existAuthor, nil
}
func (a *UseCaseAuthorImplement) FindByName(authorName *string) (*models.Author, error) {
	author := new(models.Author)

	if result := a.db.Where("author_name = ?", authorName).First(author); result.Error != nil {
		return nil, result.Error
	}

	return author, nil
}

func InitDB() (*gorm.DB, error) {
	return gorm.Open(sqlite.Open("author.db"), &gorm.Config{})
}

func NewUseCaseAuthorImplement(db *gorm.DB) UseCaseAuthor {
	return &UseCaseAuthorImplement{
		db: db,
	}
}
