package testrepo

import "fmt"

// UserStore manages user persistence.
type UserStore struct {
	users  map[int]*User
	nextID int
}

// NewUserStore creates an empty user store.
func NewUserStore() *UserStore {
	return &UserStore{
		users:  make(map[int]*User),
		nextID: 1,
	}
}

// Add inserts a user and assigns an ID.
func (s *UserStore) Add(u *User) {
	u.ID = s.nextID
	s.nextID++
	s.users[u.ID] = u
}

// Get retrieves a user by ID.
func (s *UserStore) Get(id int) (*User, error) {
	u, ok := s.users[id]
	if !ok {
		return nil, fmt.Errorf("user %d not found", id)
	}
	return u, nil
}

// List returns all users.
func (s *UserStore) List() []*User {
	result := make([]*User, 0, len(s.users))
	for _, u := range s.users {
		result = append(result, u)
	}
	return result
}
