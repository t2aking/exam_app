package feature_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"app/tests"
)

func TestCheckingAValidQuestionFile(t *testing.T) {
	client := tests.New(t)
	path, err := filepath.Abs("../../questionbank/examples/sample.json")
	if err != nil {
		t.Fatal(err)
	}

	client.CommandArgs([]string{"questions:check", path}).
		AssertSuccessful().
		AssertErrorOutputContains("取り込めます").
		AssertErrorOutputContains("6 問")

	client.AssertDatabaseEmpty("questions")
}

func TestCheckingAFileWithProblems(t *testing.T) {
	client := tests.New(t)
	file := sampleFile(t)
	questionAt(file, 2)["id"] = "net-001"
	path := writeJSON(t, file)

	client.CommandArgs([]string{"questions:check", path}).
		AssertFailed().
		AssertOutputContains("net-001").
		AssertOutputContains("問題 ID が重複しています")
}

func TestCheckingAMissingFile(t *testing.T) {
	client := tests.New(t)

	client.CommandArgs([]string{"questions:check", filepath.Join(t.TempDir(), "none.json")}).AssertFailed()
}

func writeJSON(t *testing.T, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "questions.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}

	return path
}
