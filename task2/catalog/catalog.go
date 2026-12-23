package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var ErrNotFound = errors.New("book not found")

const (
	minYear = 1450
	maxYear = 2026
)

type Book struct {
	ID        int
	Title     string
	Author    string
	Year      int
	Tags      []string
	Available bool
}

type Store interface {
	Add(b Book) (int, error)
	Get(id int) (Book, error)
	List() []Book // sorted by ID
	Update(b Book) error
	Delete(id int) error
}

type MemoryStore struct {
	books  map[int]Book
	nextID int
}

var _ Store = (*MemoryStore)(nil)

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{books: make(map[int]Book), nextID: 1}
}

func copyBook(b Book) Book {
	b.Tags = slices.Clone(b.Tags)
	return b
}

func validate(b Book) error {
	switch {
	case strings.TrimSpace(b.Title) == "":
		return errors.New("title must not be empty")
	case strings.TrimSpace(b.Author) == "":
		return errors.New("author must not be empty")
	case b.Year < minYear || b.Year > maxYear:
		return fmt.Errorf("year must be between %d and %d", minYear, maxYear)
	}
	return nil
}

func (s *MemoryStore) Add(b Book) (int, error) {
	if err := validate(b); err != nil {
		return 0, fmt.Errorf("add: %w", err)
	}
	b.ID = s.nextID
	b.Available = true
	s.books[b.ID] = copyBook(b)
	s.nextID++
	return b.ID, nil
}

func (s *MemoryStore) Get(id int) (Book, error) {
	b, ok := s.books[id]
	if !ok {
		return Book{}, fmt.Errorf("get %d: %w", id, ErrNotFound)
	}
	return copyBook(b), nil
}

func (s *MemoryStore) List() []Book {
	books := make([]Book, 0, len(s.books))
	for _, b := range s.books {
		books = append(books, copyBook(b))
	}
	slices.SortFunc(books, func(a, b Book) int { return a.ID - b.ID })
	return books
}

func (s *MemoryStore) Update(b Book) error {
	if _, ok := s.books[b.ID]; !ok {
		return fmt.Errorf("update %d: %w", b.ID, ErrNotFound)
	}
	if err := validate(b); err != nil {
		return fmt.Errorf("update: %w", err)
	}
	s.books[b.ID] = copyBook(b)
	return nil
}

func (s *MemoryStore) Delete(id int) error {
	if _, ok := s.books[id]; !ok {
		return fmt.Errorf("delete %d: %w", id, ErrNotFound)
	}
	delete(s.books, id)
	return nil
}

func Search(s Store, query string) []Book {
	q := strings.ToLower(query)
	var found []Book
	for _, b := range s.List() {
		if strings.Contains(strings.ToLower(b.Title), q) ||
			strings.Contains(strings.ToLower(b.Author), q) {
			found = append(found, b)
		}
	}
	return found
}

func TagIndex(s Store) map[string][]int {
	index := make(map[string][]int)
	for _, b := range s.List() {
		for _, tag := range b.Tags {
			if !slices.Contains(index[tag], b.ID) {
				index[tag] = append(index[tag], b.ID)
			}
		}
	}
	return index
}

func Borrow(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("borrow: %w", err)
	}
	if !b.Available {
		return fmt.Errorf("borrow: book %d is already borrowed", id)
	}
	b.Available = false
	return s.Update(b)
}

func Return(s Store, id int) error {
	b, err := s.Get(id)
	if err != nil {
		return fmt.Errorf("return: %w", err)
	}
	if b.Available {
		return fmt.Errorf("return: book %d is not borrowed", id)
	}
	b.Available = true
	return s.Update(b)
}
