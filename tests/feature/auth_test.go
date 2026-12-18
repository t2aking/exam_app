package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/", "/question-imports/create"} {
		client.WithoutRedirects().Get(path).AssertRedirect("/login")
	}
	client.WithoutRedirects().
		Upload("/question-imports", nil, webtest.File{Field: "file", Name: "q.json", Content: []byte("{}")}).
		AssertRedirect("/login")
	client.AssertDatabaseEmpty("exams")
}

func TestTheLoginPageRenders(t *testing.T) {
	tests.New(t).Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestUsersCanLogInAndReturnToTheirPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.WithoutRedirects().Get("/question-imports/create").AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/question-imports/create").
		AssertAuthenticatedAs(&user)

	client.Get("/question-imports/create").AssertOK()
}

func TestAWrongPasswordDoesNotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoginAttemptsAreThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"wrong"}}
	for range 5 {
		client.From("/login").Post("/login", wrong).AssertRedirectBackWithErrors("email")
	}

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestLoggedInUsersSkipTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Get("/login").AssertRedirect("/")
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()

	client.WithoutRedirects().Get("/").AssertRedirect("/login")
}

func TestThereIsNoRegistration(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertNotFound()
	client.Post("/register", url.Values{"email": {"someone@example.com"}, "password": {"password"}}).AssertNotFound()
	client.AssertDatabaseEmpty("users")
}

func TestTheCreateUserCommandCreatesTheOnlyAccount(t *testing.T) {
	client := tests.New(t)

	client.Command("user:create",
		laraveltest.Answer("名前", "わたし"),
		laraveltest.Answer("メールアドレス", "me@example.com"),
		laraveltest.Answer("パスワード（8 文字以上）", "correct-horse"),
		laraveltest.Answer("パスワード（確認）", "correct-horse"),
	).AssertSuccessful()

	user, err := model.Query[models.User]().WhereEq("email", "me@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Name != "わたし" || !hash.Check("correct-horse", user.Password) {
		t.Errorf("user = %q with a password hash that doesn't match", user.Name)
	}
	client.Post("/login", url.Values{"email": {"me@example.com"}, "password": {"correct-horse"}}).AssertAuthenticated()
}

func TestTheCreateUserCommandRefusesASecondAccount(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	client.Command("user:create").AssertFailed().AssertErrorOutputContains("すでにアカウントがあります")

	client.AssertDatabaseCount("users", 1)
}

func TestTheCreateUserCommandRejectsMismatchedPasswords(t *testing.T) {
	client := tests.New(t)

	client.Command("user:create",
		laraveltest.Answer("名前", "わたし"),
		laraveltest.Answer("メールアドレス", "me@example.com"),
		laraveltest.Answer("パスワード（8 文字以上）", "correct-horse"),
		laraveltest.Answer("パスワード（確認）", "wrong-horse"),
	).AssertFailed().AssertErrorOutputContains("一致しません")

	client.AssertDatabaseEmpty("users")
}

func TestTheCreateUserCommandTakesTheNameAndEmailAsOptions(t *testing.T) {
	client := tests.New(t)

	client.CommandArgs([]string{"user:create", "--name=わたし", "--email=me@example.com"},
		laraveltest.Answer("パスワード（8 文字以上）", "correct-horse"),
		laraveltest.Answer("パスワード（確認）", "correct-horse"),
	).AssertSuccessful()

	client.AssertDatabaseHas("users", db.Values{"name": "わたし", "email": "me@example.com"})
}
