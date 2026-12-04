package auth

type TokenGenerator interface {
	Generate(userID string, role string) (string, error)
}
