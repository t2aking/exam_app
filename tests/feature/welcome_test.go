package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.LoggedIn(t)

	client.Get("/").AssertOK().AssertInertia("Welcome").AssertProp("laravelVersion", laravel.Version)
}
