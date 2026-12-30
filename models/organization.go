package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Organization struct {
	model.Model

	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	IsSynthetic bool      `json:"is_synthetic"`
	Seed        int64     `json:"seed"`
	ClockAt     time.Time `json:"clock_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// CurrentOrganization returns the signed-in user's organization, which is the
// only source of tenancy: no handler reads an organization from the request.
func CurrentOrganization(ctx context.Context) (Organization, error) {
	user := CurrentUser(ctx)
	if user == nil || user.OrgID == nil {
		return Organization{}, auth.Deny("Your account does not belong to an organization.")
	}

	return model.Find[Organization](ctx, *user.OrgID)
}
