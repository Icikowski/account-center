package layouts

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"

	"git.sr.ht/~icikowski/account-center/internal/consts"
	"git.sr.ht/~icikowski/account-center/internal/model"
)

// BaseData represents the base data structure that is passed to all templates in the application.
type BaseData struct {
	InstanceName      string
	Features          Features
	Counters          Counters
	User              *User
	EffectiveServices []model.EffectiveService
}

// Counters holds the number of services and knowledge base articles.
type Counters struct {
	Services              int
	KnowledgeBaseArticles int
}

// User hold information about the currently logged in user, such as their full name and email address.
type User struct {
	FullName    string
	Email       string
	Picture     string
	UseGravatar bool
}

// ProfilePictureURL returns the best available avatar URL for the user.
// It prefers the OIDC picture claim, then Gravatar when enabled, then a local fallback image.
func (u *User) ProfilePictureURL() string {
	if u == nil {
		return consts.RouteFallbackProfilePicture
	}

	if u.Picture != "" {
		return u.Picture
	} else if !u.UseGravatar {
		return consts.RouteFallbackProfilePicture
	}

	return u.gravatarURL()
}

func (u *User) gravatarURL() string {
	emailHash := "000000000000000000000000000000000000000000000000000000"
	if u.Email != "" {
		hasher := sha256.Sum256([]byte(strings.TrimSpace(u.Email)))
		emailHash = hex.EncodeToString(hasher[:])
	}

	values := url.Values{}
	values.Add("size", "256")
	values.Add("rating", "pg")
	if u.FullName != "" {
		values.Add("default", "initials")
		values.Add("name", u.FullName)
	} else {
		values.Add("default", "mp")
	}

	return "https://gravatar.com/avatar/" + emailHash + "?" + values.Encode()
}

// Features hold information about enabled optional features of the application.
type Features struct {
	BrowserExtensions bool
	ProfilePage       bool
}

type contextKeyLayoutData struct{}

// NewContext creates a new context with the given [BaseData] set.
func NewContext(ctx context.Context, data BaseData) context.Context {
	return context.WithValue(ctx, contextKeyLayoutData{}, data)
}

// FromContext retrieves the [BaseData] from the context.
func FromContext(ctx context.Context) BaseData {
	data, ok := ctx.Value(contextKeyLayoutData{}).(BaseData)
	if !ok {
		return BaseData{}
	}
	return data
}
