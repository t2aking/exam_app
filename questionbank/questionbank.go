// Package questionbank は、問題集ファイル（JSON）の形式を定義する。
// 形式は schema.json が正であり、取り込み前の検証にも同じスキーマを使う。
package questionbank

import (
	"bytes"
	_ "embed"
	"fmt"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

//go:embed schema.json
var Schema []byte

var compiled = mustCompile()

// Validate は data が問題集ファイルの形式に合っているかを確かめる。
// 問題 ID や選択肢キーの重複など、スキーマで表せない検査は取り込み側で行う。
func Validate(data []byte) error {
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("JSON として読めません: %w", err)
	}

	return compiled.Validate(doc)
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
