package commands

import (
	"context"
	"errors"
	"flag"
	"net/mail"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateUser は、このアプリを使う本人のアカウントを作る。アカウントは 1 つだけ。
type CreateUser struct {
	name  string
	email string
}

func (*CreateUser) Name() string { return "user:create" }
func (*CreateUser) Description() string {
	return "ログイン用のアカウントを作る（1 つだけ）"
}

func (u *CreateUser) Flags(flags *flag.FlagSet) {
	flags.StringVar(&u.name, "name", "", "表示する名前（省略すると入力を求める）")
	flags.StringVar(&u.email, "email", "", "ログインに使うメールアドレス（省略すると入力を求める）")
}

func (u *CreateUser) Run(ctx context.Context, c *console.Console) error {
	count, err := model.Query[models.User]().Count(ctx)
	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("すでにアカウントがあります。このアプリのアカウントは 1 つだけです")
	}

	name, err := answer(ctx, c, u.name, "名前", "--name", nil)
	if err != nil {
		return err
	}

	email, err := answer(ctx, c, u.email, "メールアドレス", "--email", validEmail)
	if err != nil {
		return err
	}

	password, err := c.Secret(ctx, "パスワード（8 文字以上）", console.Required(), console.Validate(func(password string) error {
		if err := notGarbled(password, ""); err != nil {
			return err
		}
		if utf8.RuneCountInString(password) < 8 {
			return errors.New("8 文字以上にしてください")
		}

		return nil
	}))
	if err != nil {
		return err
	}

	confirmation, err := c.Secret(ctx, "パスワード（確認）", console.Required())
	if err != nil {
		return err
	}
	if confirmation != password {
		return errors.New("パスワードが一致しません。もう一度やり直してください")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	user := models.User{Name: name, Email: email, Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	c.Successf("%s のアカウントを作りました。", email)

	return nil
}

// answer はオプションで渡された値を使い、なければ入力を求める。
func answer(ctx context.Context, c *console.Console, given, question, option string, check func(string) error) (string, error) {
	validate := func(value string) error {
		if err := notGarbled(value, option); err != nil {
			return err
		}
		if check != nil {
			return check(value)
		}

		return nil
	}

	if given != "" {
		return given, validate(given)
	}

	return c.Ask(ctx, question, console.Required(), console.Validate(validate))
}

// notGarbled は文字化けを弾く。Laravel Go 0.3 の入力欄は、日本語をまとめて入力すると
// 8 バイトごとに区切って読むため、文字の途中で切れた部分が U+FFFD に化けることがある...
func notGarbled(value, option string) error {
	if !strings.ContainsRune(value, utf8.RuneError) {
		return nil
	}
	if option == "" {
		return errors.New("文字化けしました。入力を消して、1 文字ずつ入力し直してください")
	}

	return errors.New("文字化けしました。入力を消して 1 文字ずつ入力し直すか、Ctrl+C で中断して " + option + " オプションで指定してください")
}

func validEmail(email string) error {
	if _, err := mail.ParseAddress(email); err != nil {
		return errors.New("メールアドレスの形式で入力してください")
	}

	return nil
}
