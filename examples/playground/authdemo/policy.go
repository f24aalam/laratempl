package authdemo

import (
	"context"

	"go.laravel.com/auth"
)

// ViewOwnerPreview permits the account that owns the example resource.
func ViewOwnerPreview(ownerID int) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == ownerID)
	}
}

// PreviewOwner is the owner of the playground's example resource.
const PreviewOwner = 1
