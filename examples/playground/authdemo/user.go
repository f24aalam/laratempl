// Package authdemo contains the playground's authentication demonstration types.
package authdemo

// User is the account shape used by the playground's native session guard.
type User struct {
	ID            int
	Name          string
	Password      string
	RememberToken string
}
