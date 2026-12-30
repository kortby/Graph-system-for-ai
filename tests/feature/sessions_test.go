package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/tickets").AssertRedirectToRoute("login")
	client.Get("/login").AssertOK().AssertInertia("Sessions/Create")
}

func TestMembersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	org := client.Create(factories.Organization)
	user := client.Create(factories.User, factories.MemberOf(org))

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("tickets.index").
		AssertAuthenticatedAs(&user)

	client.Get("/tickets").AssertOK().AssertInertia("Tickets/Index").AssertProp("organization.id", org.ID)

	client.Post("/logout", nil).AssertRedirectToRoute("login").AssertGuest()
}

func TestAWrongPasswordIsRejected(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestAUserWithoutAnOrganizationIsForbidden(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/tickets").AssertForbidden()
}
