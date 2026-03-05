package store

import (
	"api-crud-go/internal/model"
	"database/sql"
)


type Store interface {
	GetAll() ([]*model.Book, error)
	GetByID(id int) (*model.Book, error)
	Create(book *model.Book) (*model.Book, error)
	Update(id int, book *model.Book) (*model.Book, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) Store {
	return &store{db: db}
}

func (s *store) GetAll() ([]*model.Book, error) {
	rows, err := s.db.Query(`SELECT id, title, author FROM books`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var books []*model.Book
	
	for rows.Next() {
		book := &model.Book{}
		if err := rows.Scan(&book.ID, &book.Title, &book.Author); err != nil {
			return nil, err
		}
		books = append(books, book)
	}
	return books, nil
}

func (s *store) GetByID(id int) (*model.Book, error) {
	row := s.db.QueryRow(`SELECT id, title, author FROM books WHERE id = ?`, id)
	book := &model.Book{}
	if err := row.Scan(&book.ID, &book.Title, &book.Author); err != nil {
		return nil, err
	}
	return book, nil
}

func (s *store) Create(book *model.Book) (*model.Book, error) {
	result, err := s.db.Exec(`INSERT INTO books (title, author) VALUES (?, ?)`, book.Title, book.Author)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	book.ID = int(id)
	return book, nil
}

func (s *store) Update(id int, book *model.Book) (*model.Book, error) {
	q := `UPDATE books SET title = ?, author = ? WHERE id = ?`
	_, err := s.db.Exec(q, book.Title, book.Author, id)
	if err != nil {
		return nil, err
	}
	book.ID = id
	return book, nil
}

func (s *store) Delete(id int) error {
	q := `DELETE FROM books WHERE id = ?`
	_, err := s.db.Exec(q, id)
	if err != nil {
		return  err
	}
	return nil
}