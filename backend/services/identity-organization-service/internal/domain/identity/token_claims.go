package identity

type TokenClaims struct {
	UserID    string
	Issuer    string
	TokenType string
	ExpiresAt int64
}
