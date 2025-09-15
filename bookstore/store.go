package bookstore

import (
	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
)

type Store struct {
	logger zerolog.Logger
	db     *sqlx.DB
}

func NewStore(l zerolog.Logger, db *sqlx.DB) *Store {
	return &Store{
		logger: l,
		db:     db,
	}
}

func (s *Store) Create(b *Book) error {
	_, err := s.db.NamedExec(`INSERT INTO books (name, author, publication) 
        VALUES (:name, :author, :publication)`, b)
	//&Book{Name: "Go in Action", Author: "William Kennedy", Publication: "Manning"})
	if err != nil {
		s.logger.Debug().Err(err)
	}
	return err
}

func (s *Store) GetAll() ([]*Book, error) {
	// Query books
	books := []*Book{}
	err := s.db.Select(&books, "SELECT * FROM books")
	if err != nil {
		s.logger.Debug().Err(err)
		return nil, err
	}
	return books, nil
}
