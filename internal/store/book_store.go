package store

import (
	"api-rest/internal/model"
	"database/sql"
)

type Store interface {
	GetAll() ([]*model.Book, error)
	GetById(id int) (*model.Book, error)
	Create(book *model.Book) (*model.Book, error)
	Update(book *model.Book, id int) (*model.Book, error)
	Delete(id int) error
}

type store struct {
	db *sql.DB
}

func (s *store) GetAll() ([]*model.Book, error) {
	q := "SELECT id, title, autor from books"
	rows, err := s.db.Query(q)

	if err != nil {
		// Throw error here
		return nil, err
	}
	defer func(rows *sql.Rows) {
		err := rows.Close()
		if err != nil {
			return
		}
	}(rows)

	var books []*model.Book
	for rows.Next() {
		b := model.Book{}
		if err := rows.Scan(&b.ID, &b.Title, &b.Autor); err != nil {
			return nil, err
		}
		books = append(books, &b)
	}

	return books, nil
}

func (s *store) GetById(id int) (*model.Book, error) {
	b := model.Book{}
	q := `SELECT id, title, autor from books where id = ?`
	err := s.db.QueryRow(q, id).Scan(&b.ID, &b.Title, &b.Autor)

	if err != nil {
		return nil, err
	}

	return &b, nil
}

func (s *store) Create(book *model.Book) (*model.Book, error) {
	q := `INSERT INTO books (title, autor) VALUES (?,?)`

	resp, err := s.db.Exec(q, book.Title, book.Autor)
	if err != nil {
		return nil, err
	}

	id, err := resp.LastInsertId()
	if err != nil {
		return nil, err
	}

	book.ID = int(id)

	return book, nil
}

func (s *store) Update(book *model.Book, id int) (*model.Book, error) {

	q := `UPDATE books set title = ?, autor = ? where id = ?`
	_, err := s.db.Exec(q, book.Title, book.Autor, id)

	if err != nil {
		return nil, err
	}

	book.ID = id

	return book, nil
}

func (s *store) Delete(id int) error {
	q := `DELETE from books where id = ?`

	_, err := s.db.Exec(q, id)
	if err != nil {
		return err
	}
	return nil
}

func New(db *sql.DB) Store {
	return &store{db: db}
}
