package service

import (
	"api-rest/internal/model"
	"api-rest/internal/store"
	"errors"
)

type Service struct {
	store store.Store
}

func New(s store.Store) *Service {
	return &Service{store: s}
}

func (s *Service) GetAll() ([]*model.Book, error) {
	return s.store.GetAll()
}

func (s *Service) GetById(id int) (*model.Book, error) {
	return s.store.GetById(id)
}

func (s *Service) Create(book model.Book) (*model.Book, error) {

	if book.Title == "" {
		return nil, errors.New("necesitamos el titulo")
	}

	return s.store.Create(&book)
}

func (s *Service) Update(book model.Book, id int) (*model.Book, error) {
	return s.store.Update(&book, id)
}

func (s *Service) Delete(id int) error {
	return s.store.Delete(id)
}
