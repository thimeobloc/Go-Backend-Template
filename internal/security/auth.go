package security

func Authenticate(token string) bool {
	return token == "secret-token"
}
