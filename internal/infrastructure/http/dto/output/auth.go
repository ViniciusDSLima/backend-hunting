package output

import (
	domainusers "backend-hunting/internal/domain/users"
	"github.com/gin-gonic/gin"
)

type UserMe struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

func NewUserMe(u *domainusers.User) UserMe {
	return UserMe{ID: u.ID, Email: u.Email, Role: string(u.Role)}
}

func (u UserMe) Data() gin.H {
	return gin.H{"user": u}
}

type AccessToken struct {
	AccessToken string `json:"access_token"`
}

func (a AccessToken) Data() gin.H {
	return gin.H{"access_token": a.AccessToken}
}

type RegisterCreated struct{}

func (RegisterCreated) Data() gin.H {
	return gin.H{"created": true}
}

type LoggedOut struct{}

func (LoggedOut) Data() gin.H {
	return gin.H{"logged_out": true}
}

type PasswordResetSent struct{}

func (PasswordResetSent) Data() gin.H {
	return gin.H{"sent": true}
}

type PasswordResetOK struct{}

func (PasswordResetOK) Data() gin.H {
	return gin.H{"reset": true}
}

type StageAdvanced struct{}

func (StageAdvanced) Data() gin.H {
	return gin.H{"advanced": true}
}

type ApplicationRejected struct{}

func (ApplicationRejected) Data() gin.H {
	return gin.H{"rejected": true}
}
