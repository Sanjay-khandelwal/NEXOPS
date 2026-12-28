package identity

import domainuser "github.com/Sanjay-khandelwal/NEXOPS/services/identity-organization-service/internal/domain/user"

type LoginResult struct {
	User        *domainuser.User
	AccessToken string
}
