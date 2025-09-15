package bookstore

import (
	"fmt"

	"github.com/rs/zerolog"
)

type BookService struct {
	Logger zerolog.Logger
	DB     *Store
}

func NewService(l zerolog.Logger, db *Store) *BookService {
	return &BookService{
		Logger: l,
		DB:     db,
	}
}

func (b *BookService) CreateBooks(book *Book) error {
	err := b.DB.Create(book)
	if err != nil {
		b.Logger.Info().Fields(book).Err(err).Msg("failed to create books")
	}
	return err
}
func (b *BookService) GetBooks() ([]*Book, error) {
	books, err := b.DB.GetAll()
	if err != nil {
		b.Logger.Info().Err(err).Msg("failed to get books")
		return nil, err
	}
	if len(books) > 0 {
		return books, nil
	}
	return nil, fmt.Errorf("no books available")
}

//func (b *BookService) GetBookByID() {
//	b.DB.GetBookByID()
//}
//func (b *BookService) UpdateBooks() {
//	b.DB.Update()
//}
//func (b *BookService) DeleteBooks() {
//
//}
