package identity

type TokenClaims struct {
	UserID    string
	Issuer    string
	ExpiresAt int64
}
