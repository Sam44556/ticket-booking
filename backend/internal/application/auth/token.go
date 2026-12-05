package auth

// Used by login to create a JWT.
type TokenGenerator interface {
	Generate(userID string, role string) (string, error)
}

// Used by middleware to verify a JWT.
type TokenVerifier interface {
	Verify(token string) (*TokenClaims, error)
}

// Information extracted from a valid JWT.
type TokenClaims struct {
	UserID string
	Role   string
}
