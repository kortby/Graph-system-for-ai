package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestSeedingAlwaysLeavesAnAdminWhoCanLogIn(t *testing.T) {
	client := tests.New(t)

	client.Seed().Seed()

	client.AssertDatabaseCount("organizations", 2).AssertDatabaseCount("users", 2)
	client.Post("/login", url.Values{"email": {"admin@test.com"}, "password": {"Password1234"}}).
		AssertRedirectToRoute("tickets.index").
		AssertAuthenticated()
}
