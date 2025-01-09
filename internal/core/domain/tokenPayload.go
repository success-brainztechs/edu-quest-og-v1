package domain

// TokenPayload is an entity that represents the payload of the token
type TokenPayload struct {
	firstname string
	lastname  string
	email     string
	Role      UserRole
}
