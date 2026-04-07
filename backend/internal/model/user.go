package model

const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

type User struct {
	ID         int64  `json:"id"`
	Username   string `json:"username"`
	Role       string `json:"role"`
	LarkUserID string `json:"larkUserId"`
	Password   string `json:"password,omitempty"`
}
