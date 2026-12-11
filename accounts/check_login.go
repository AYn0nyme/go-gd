package accounts

type CheckLoginResponse int8

const (
	CHECK_LOGIN_NON_EXISTENT CheckLoginResponse = iota
	CHECK_LOGIN_INVALID_INFOS
	CHECK_LOGIN_VALID
)

// Change this later on to be multi purpose, such as maybe get the account alongside?
func CheckLogin() CheckLoginResponse {
	// Database check

	return 0
}
