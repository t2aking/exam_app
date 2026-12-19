package commands

import (
	"context"
	"fmt"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"app/questionbank"
)

// CheckQuestions は、問題集ファイルを取り込まずに、取り込みと同じチェックだけを行う。
type CheckQuestions struct{}

func (*CheckQuestions) Name() string { return "questions:check" }
func (*CheckQuestions) Description() string {
	return "問題集ファイル（JSON）を、取り込まずに取り込みと同じ方法でチェックする"
}

func (*CheckQuestions) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "FILE", Description: "問題集ファイルのパス", Required: true}}
}

func (*CheckQuestions) Run(ctx context.Context, c *console.Console) error {
	data, err := os.ReadFile(c.Args[0])
	if err != nil {
		return fmt.Errorf("ファイルを読めません: %w", err)
	}

	file, problems := questionbank.Parse(data)
	if len(problems) > 0 {
		for _, p := range problems {
			id := p.QuestionID
			if id == "" {
				id = "（ファイル全体）"
			}
			location := p.Location
			if location == "" {
				location = "-"
			}
			c.Line(fmt.Sprintf("%s\t%s\t%s", id, location, p.Message))
		}

		return fmt.Errorf("%d 件の問題があるため、このままでは取り込めません", len(problems))
	}

	categories := map[string]bool{}
	for _, q := range file.Questions {
		categories[q.Category] = true
	}
	c.Successf("取り込めます: 「%s」（%s）%d 問、分野 %d", file.Exam.Name, file.Exam.Code, len(file.Questions), len(categories))

	return nil
}
