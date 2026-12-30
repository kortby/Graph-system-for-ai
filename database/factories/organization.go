package factories

import (
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var Organization = factory.New(func(fake *factory.Faker) models.Organization {
	return models.Organization{
		Name:        fake.Unique().Company(),
		IsSynthetic: true,
		Seed:        1,
		ClockAt:     time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
	}
})

func MemberOf(org models.Organization) func(*models.User) {
	return func(user *models.User) { user.OrgID = &org.ID }
}
