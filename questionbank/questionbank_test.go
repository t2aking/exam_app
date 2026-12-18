package questionbank_test

import (
	"encoding/json"
	"os"
	"testing"

	"app/questionbank"
)

func TestTheSampleFileMatchesTheSchema(t *testing.T) {
	data, err := os.ReadFile("examples/sample.json")
	if err != nil {
		t.Fatal(err)
	}

	if err := questionbank.Validate(data); err != nil {
		t.Errorf("examples/sample.json: %v", err)
	}
}

func TestTheSchemaRejectsInvalidFiles(t *testing.T) {
	tests := map[string]func(file map[string]any){
		"an unknown version":             func(f map[string]any) { f["version"] = 2 },
		"a missing exam":                 func(f map[string]any) { delete(f, "exam") },
		"an exam code with capitals":     func(f map[string]any) { exam(f)["code"] = "AWS-SAA" },
		"no questions":                   func(f map[string]any) { f["questions"] = []any{} },
		"an unknown question field":      func(f map[string]any) { question(f, 0)["answer"] = "b" },
		"an unknown format":              func(f map[string]any) { question(f, 0)["format"] = "text" },
		"an empty body":                  func(f map[string]any) { question(f, 0)["body"] = "" },
		"a question ID with spaces":      func(f map[string]any) { question(f, 0)["id"] = "net 001" },
		"a single choice question":       func(f map[string]any) { question(f, 0)["choices"] = choices(f, 0)[:1] },
		"single with two correct":        func(f map[string]any) { choice(f, 0, 0)["correct"] = true },
		"single with no correct":         func(f map[string]any) { choice(f, 0, 1)["correct"] = false },
		"multiple with one correct":      func(f map[string]any) { choice(f, 1, 0)["correct"] = false },
		"a choice without correct":       func(f map[string]any) { delete(choice(f, 0, 0), "correct") },
		"a choice without a key":         func(f map[string]any) { delete(choice(f, 0, 0), "key") },
		"a choice with an unknown field": func(f map[string]any) { choice(f, 0, 0)["label"] = "A" },
	}

	for name, breakFile := range tests {
		t.Run(name, func(t *testing.T) {
			file := validFile(t)
			breakFile(file)
			data, err := json.Marshal(file)
			if err != nil {
				t.Fatal(err)
			}

			if err := questionbank.Validate(data); err == nil {
				t.Error("Validate accepted the file, want an error")
			}
		})
	}
}

func TestValidateRejectsMalformedJSON(t *testing.T) {
	if err := questionbank.Validate([]byte(`{"version": 1,`)); err == nil {
		t.Error("Validate accepted malformed JSON, want an error")
	}
}

// validFile has a single-choice question (correct: b) and a multiple-choice question (correct: a, c).
func validFile(t *testing.T) map[string]any {
	t.Helper()
	var file map[string]any
	err := json.Unmarshal([]byte(`{
		"version": 1,
		"exam": {"code": "aws-saa", "name": "AWS SAA"},
		"questions": [
			{"id": "q1", "category": "ネットワーク", "format": "single", "body": "?", "choices": [
				{"key": "a", "body": "x", "correct": false},
				{"key": "b", "body": "y", "correct": true}
			]},
			{"id": "q2", "category": "ネットワーク", "format": "multiple", "body": "?", "choices": [
				{"key": "a", "body": "x", "correct": true},
				{"key": "b", "body": "y", "correct": false},
				{"key": "c", "body": "z", "correct": true}
			]}
		]
	}`), &file)
	if err != nil {
		t.Fatal(err)
	}
	if err := questionbank.Validate(mustMarshal(t, file)); err != nil {
		t.Fatalf("the base file must be valid: %v", err)
	}

	return file
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	return data
}

func exam(f map[string]any) map[string]any { return f["exam"].(map[string]any) }

func question(f map[string]any, i int) map[string]any {
	return f["questions"].([]any)[i].(map[string]any)
}

func choices(f map[string]any, i int) []any { return question(f, i)["choices"].([]any) }

func choice(f map[string]any, q, c int) map[string]any { return choices(f, q)[c].(map[string]any) }
