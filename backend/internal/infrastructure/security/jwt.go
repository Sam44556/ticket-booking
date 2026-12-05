package security

import (
	"errors"
	"time"

	authapp "github.com/Sam44556/ticket-booking/backend/internal/application/auth"

	"github.com/golang-jwt/jwt/v5"
)

type JWTService struct {
	secret     []byte
	expiration time.Duration
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

func NewJWTService(secret string, expiration time.Duration) *JWTService {
	return &JWTService{
		secret:     []byte(secret),
		expiration: expiration,
	}
}

// Generate creates a token after successful login.
func (s *JWTService) Generate(userID string, role string) (string, error) {
	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.expiration)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(s.secret)
}

// Verify checks the token and extracts the user information.
func (s *JWTService) Verify(tokenString string) (*authapp.TokenClaims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			return s.secret, nil
		},
		jwt.WithValidMethods([]string{
			jwt.SigningMethodHS256.Alg(),
		}),
	)

	if err != nil || !token.Valid {
		return nil, errors.New("invalid or expired token")
	}

	if claims.Subject == "" || claims.Role == "" {
		return nil, errors.New("token is missing required claims")
	}

	return &authapp.TokenClaims{
		UserID: claims.Subject,
		Role:   claims.Role,
	}, nil
}
