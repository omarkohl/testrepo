package testrepo

// User represents a user in the system.
type User struct {
	ID    int
	Name  string
	Email string
}

// NewUser creates a new user with the given name and email.
func NewUser(name, email string) *User {
	return &User{
		Name:  name,
		Email: email,
	}
}
