package auth

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type ForgotPasswordRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
}

type PasswordModel struct {
	Algorithm string
	Version   int
	Time      int
	Memory    int
	Threads   int
	Salt      []byte
	Key       []byte
	KeyLen    int
}
