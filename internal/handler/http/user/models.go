package user

type requestDummyLogin struct {
	Role string `json:"role"`
}

type responseDummyLogin struct {
	Token string `json:"token"`
}
