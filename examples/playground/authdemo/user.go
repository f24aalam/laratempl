// Package authdemo contains the playground's authentication demonstration types.
package authdemo

import "strconv"

// User is the account shape used by the playground's native session guard.
type User struct {
	ID            int
	Name          string
	Password      string
	RememberToken string
}

func (u User) AuthIdentifier() string    { return strconv.Itoa(u.ID) }
func (u User) AuthPassword() string      { return u.Password }
func (u User) AuthRememberToken() string { return u.RememberToken }
