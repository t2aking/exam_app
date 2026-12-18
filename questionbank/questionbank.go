// Package questionbank は、問題集ファイル（JSON）の形式を定義し、読み込む。
// 形式は schema.json が正であり、取り込み前の検証にも同じスキーマを使う。
package questionbank

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/santhosh-tekuri/jsonschema/v6/kind"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

//go:embed schema.json
var Schema []byte

var compiled = mustCompile()

type File struct {
	Version   int        `json:"version"`
	Exam      Exam       `json:"exam"`
	Questions []Question `json:"questions"`
}

type Exam struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Question struct {
	ID               string   `json:"id"`
	Category         string   `json:"category"`
	Format           string   `json:"format"`
	Body             string   `json:"body"`
	Choices          []Choice `json:"choices"`
	Explanation      string   `json:"explanation"`
	FixedChoiceOrder bool     `json:"fixed_choice_order"`
	Retired          bool     `json:"retired"`
}

type Choice struct {
	Key         string `json:"key"`
	Body        string `json:"body"`
	Correct     bool   `json:"correct"`
	Explanation string `json:"explanation"`
}

// Problem は取り込めない理由の 1 つ。QuestionID はファイル全体の問題なら空。
type Problem struct {
	QuestionID string `json:"question_id"`
	Location   string `json:"location"`
	Message    string `json:"message"`
}

// Parse は data を問題集ファイルとして読み込む。問題が 1 つでもあれば File は使わないこと。
func Parse(data []byte) (File, []Problem) {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return File{}, []Problem{{Message: fmt.Sprintf("JSON として読めません: %v", err)}}
	}

	if err := compiled.Validate(doc); err != nil {
		var verr *jsonschema.ValidationError
		if !errors.As(err, &verr) {
			return File{}, []Problem{{Message: err.Error()}}
		}

		problems := schemaProblems(verr, doc)
		var partial File
		if json.Unmarshal(data, &partial) == nil {
			problems = append(problems, duplicateProblems(partial)...)
		}

		return File{}, problems
	}

	var file File
	if err := json.Unmarshal(data, &file); err != nil {
		return File{}, []Problem{{Message: fmt.Sprintf("JSON として読めません: %v", err)}}
	}

	return file, duplicateProblems(file)
}

// Validate は data が問題集ファイルの形式に合っているかを確かめる。
func Validate(data []byte) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("JSON として読めません: %w", err)
	}

	return compiled.Validate(doc)
}

func schemaProblems(verr *jsonschema.ValidationError, doc any) []Problem {
	var problems []Problem
	for _, leaf := range leaves(verr) {
		questionID, location := locate(leaf.InstanceLocation, doc)
		problems = append(problems, Problem{QuestionID: questionID, Location: location, Message: describe(leaf.ErrorKind)})
	}

	return problems
}

// leaves は原因の末端を集める。contains 系はその下に「各選択肢が正解でない」が並ぶだけなので、そこで止める...
func leaves(verr *jsonschema.ValidationError) []*jsonschema.ValidationError {
	if len(verr.Causes) == 0 || isContains(verr.ErrorKind) {
		return []*jsonschema.ValidationError{verr}
	}

	var found []*jsonschema.ValidationError
	for _, cause := range verr.Causes {
		found = append(found, leaves(cause)...)
	}

	return found
}

func isContains(k jsonschema.ErrorKind) bool {
	switch k.(type) {
	case *kind.Contains, *kind.MinContains, *kind.MaxContains:
		return true
	}

	return false
}

// locate は ["questions", "3", "choices", "1", "key"] を、問題 ID と "choices[1].key" に分ける。
func locate(path []string, doc any) (questionID, location string) {
	if len(path) >= 2 && path[0] == "questions" {
		questionID = questionIDAt(doc, path[1])
		path = path[2:]
	}

	var b strings.Builder
	for _, part := range path {
		if _, err := strconv.Atoi(part); err == nil {
			b.WriteString("[" + part + "]")
			continue
		}
		if b.Len() > 0 {
			b.WriteString(".")
		}
		b.WriteString(part)
	}

	return questionID, b.String()
}

func questionIDAt(doc any, index string) string {
	i, err := strconv.Atoi(index)
	if err != nil {
		return ""
	}
	root, _ := doc.(map[string]any)
	questions, _ := root["questions"].([]any)
	if i >= len(questions) {
		return ""
	}
	question, _ := questions[i].(map[string]any)
	if id, ok := question["id"].(string); ok && id != "" {
		return id
	}

	return fmt.Sprintf("%d 問目", i+1)
}

func describe(k jsonschema.ErrorKind) string {
	switch k := k.(type) {
	case *kind.Required:
		return "必須の項目がありません: " + strings.Join(k.Missing, ", ")
	case *kind.AdditionalProperties:
		return "知らない項目があります: " + strings.Join(k.Properties, ", ")
	case *kind.Const:
		return fmt.Sprintf("値は %v にしてください（%v でした）", k.Want, k.Got)
	case *kind.Enum:
		return fmt.Sprintf("値は %v のどれかにしてください（%v でした）", k.Want, k.Got)
	case *kind.Pattern:
		return fmt.Sprintf("形式が正しくありません（%q）", k.Got)
	case *kind.MinLength:
		return "空にはできません"
	case *kind.MaxLength:
		return fmt.Sprintf("%d 文字以内にしてください（%d 文字でした）", k.Want, k.Got)
	case *kind.MinItems:
		return fmt.Sprintf("%d 個以上必要です（%d 個でした）", k.Want, k.Got)
	case *kind.Contains:
		return "正解（correct: true）の選択肢がありません"
	case *kind.MinContains:
		return fmt.Sprintf("正解（correct: true）の選択肢が %d 個以上必要です（%d 個でした）", k.Want, len(k.Got))
	case *kind.MaxContains:
		return fmt.Sprintf("正解（correct: true）の選択肢は %d 個にしてください（%d 個でした）", k.Want, len(k.Got))
	case *kind.Type:
		return fmt.Sprintf("値の種類が違います（%s にしてください。%s でした）", strings.Join(k.Want, " / "), k.Got)
	default:
		return k.LocalizedString(message.NewPrinter(language.English))
	}
}

func duplicateProblems(file File) []Problem {
	var problems []Problem
	seenQuestions := map[string]int{}
	for i, q := range file.Questions {
		if first, ok := seenQuestions[q.ID]; ok {
			problems = append(problems, Problem{
				QuestionID: q.ID,
				Message:    fmt.Sprintf("問題 ID が重複しています（%d 問目と %d 問目）", first+1, i+1),
			})
		} else {
			seenQuestions[q.ID] = i
		}

		seenKeys := map[string]bool{}
		for j, c := range q.Choices {
			if seenKeys[c.Key] {
				problems = append(problems, Problem{
					QuestionID: q.ID,
					Location:   fmt.Sprintf("choices[%d].key", j),
					Message:    fmt.Sprintf("選択肢キー %q が重複しています", c.Key),
				})
			}
			seenKeys[c.Key] = true
		}
	}

	return problems
}

func mustCompile() *jsonschema.Schema {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(Schema))
	if err != nil {
		panic(err)
	}
	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", doc); err != nil {
		panic(err)
	}

	return c.MustCompile("schema.json")
}
