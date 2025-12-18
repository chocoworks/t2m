package parser

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/antlr4-go/antlr/v4"
	"github.com/chocoworks/t2m/model"
	gen "github.com/chocoworks/t2m/parser/gen/antlr"
)

func TestParseThriftDocument(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		path     string
		expected *model.Document
		wantErr  bool
	}{
		{
			name:  "empty document",
			input: "",
			path:  "test.thrift",
			expected: &model.Document{
				SourcePath: "test.thrift",
			},
			wantErr: false,
		},
		{
			name:     "invalid document",
			input:    "invalid thrift document",
			path:     "test.thrift",
			expected: nil,
			wantErr:  true,
		},
		{
			name: "standard thrift",
			input: `
				include "base.thrift"

				namespace go tutorial

				// Define custom types
				typedef i32 MyInteger

				// Define constants
				const i32 INT32CONSTANT = 9853
				const map<string,string> MAPCONSTANT = {'hello':'world', 'goodnight':'moon'}

				// Define an enumeration
				enum Operation {
				ADD = 1,
				SUBTRACT = 2,
				MULTIPLY = 3,
				DIVIDE = 4,
				}

				// Define a struct (similar to a class in other languages)
				struct Work {
				1: i32 num1 = 0,
				2: i32 num2(go.tag = "json:\"num2\""),
				3: Operation op,
				4: optional string comment,
				5: required i16 int16,

				255: optional base.Base base,
				}
			`,
			path: "standard.thrift",
			expected: &model.Document{
				Includes: []*model.Include{
					{
						Path: "base.thrift",
					},
				},
				Namespaces: map[string]*model.Namespace{
					"go": {
						Language: "go",
						Path:     "tutorial",
					},
				},
				Types: map[string]*model.TypeDef{
					"MyInteger": {
						Name: "MyInteger",
						Type: "i32",
					},
				},
				Consts: map[string]*model.Const{
					"INT32CONSTANT": {
						Name:  "INT32CONSTANT",
						Type:  "i32",
						Value: &model.ConstValue{Integer: ptrOf[int64](9853)},
					},
					"MAPCONSTANT": {
						Name:  "MAPCONSTANT",
						Type:  "map<string,string>",
						Value: &model.ConstValue{Map: map[string]*model.ConstValue{"hello": {String: ptrOf("world")}, "goodnight": {String: ptrOf("moon")}}},
					},
				},
				Enums: map[string]*model.Enum{
					"Operation": {
						Name: "Operation",
						Values: map[string]int32{
							"ADD":      1,
							"SUBTRACT": 2,
							"MULTIPLY": 3,
							"DIVIDE":   4,
						},
					},
				},
				Structs: map[string]*model.Struct{
					"Work": {
						Name: "Work",
						Fields: map[string]*model.Field{
							"num1": {
								Name:         "num1",
								Type:         "i32",
								ID:           1,
								Optional:     false,
								DefaultValue: &model.ConstValue{Integer: ptrOf[int64](0)},
							},
							"num2": {
								Name:     "num2",
								Type:     "i32",
								ID:       2,
								Optional: false,
								Annotations: map[string]string{
									"go.tag": "json:\"num2\"",
								},
							},
							"op": {
								Name:     "op",
								Type:     "Operation",
								ID:       3,
								Optional: false,
							},
							"comment": {
								Name:     "comment",
								Type:     "string",
								ID:       4,
								Optional: true,
							},
							"int16": {
								Name:     "int16",
								Type:     "i16",
								ID:       5,
								Optional: false,
							},
							"base": {
								Name:     "base",
								Type:     "base.Base",
								ID:       255,
								Optional: true,
							},
						},
					},
				},

				SourcePath: "standard.thrift",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)
			actual, err := ParseThriftDocument(reader, tt.path)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseThriftDocument() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("ParseThriftDocument() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseIncludes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []*model.Include
	}{
		{
			name:  "empty include",
			input: "include \"hello.thrift\"",
			expected: []*model.Include{
				{
					Path: "hello.thrift",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseIncludes(p.Document())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseIncludes() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseNamespace(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]*model.Namespace
	}{
		{
			name:  "identifier",
			input: "namespace go hello",
			expected: map[string]*model.Namespace{
				"go": {
					Language: "go",
					Path:     "hello",
				},
			},
		},
		{
			name:  "literal",
			input: "namespace go \"hello\"",
			expected: map[string]*model.Namespace{
				"go": {
					Language: "go",
					Path:     "hello",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseNamespaces(p.Document())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseNamespaces() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseTypes(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]*model.TypeDef
	}{
		{
			name:  "int type",
			input: "typedef i32 IntType",
			expected: map[string]*model.TypeDef{
				"IntType": {
					Name: "IntType",
					Type: "i32",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseTypes(p.Document())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseTypes() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseConsts(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]*model.Const
	}{
		{
			name:  "number const",
			input: "const i32 number = 123",
			expected: map[string]*model.Const{
				"number": {
					Name: "number",
					Type: "i32",
					Value: &model.ConstValue{
						Integer: ptrOf(int64(123)),
					},
				},
			},
		},
		{
			name:  "string const",
			input: "const string str = \"hello\"",
			expected: map[string]*model.Const{
				"str": {
					Name: "str",
					Type: "string",
					Value: &model.ConstValue{
						String: ptrOf("hello"),
					},
				},
			},
		},
		{
			name:  "map const",
			input: "const map<string,string> mapValue = {'hello':'world', 'goodnight':'moon'}",
			expected: map[string]*model.Const{
				"mapValue": {
					Name: "mapValue",
					Type: "map<string,string>",
					Value: &model.ConstValue{
						Map: map[string]*model.ConstValue{
							"hello":     {String: ptrOf("world")},
							"goodnight": {String: ptrOf("moon")},
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseConsts(p.Document())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseConsts() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseEnums(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]*model.Enum
	}{
		{
			name:  "empty enum",
			input: "enum EmptyEnum {}",
			expected: map[string]*model.Enum{
				"EmptyEnum": {
					Name:   "EmptyEnum",
					Values: map[string]int32{},
				},
			},
		},
		{
			name: "enum with values",
			input: `
			enum EnumWithValues {
				value1 = 1,
				value2 = 2,
			}`,
			expected: map[string]*model.Enum{
				"EnumWithValues": {
					Name: "EnumWithValues",
					Values: map[string]int32{
						"value1": 1,
						"value2": 2,
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseEnums(p.Document())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseEnums() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseStructs(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]*model.Struct
	}{
		{
			name:  "empty struct",
			input: "struct EmptyStruct {}",
			expected: map[string]*model.Struct{
				"EmptyStruct": {
					Name:   "EmptyStruct",
					Fields: map[string]*model.Field{},
				},
			},
		},
		{
			name: "struct with fields",
			input: `
			struct StructWithFields { 
				1: required string field1, 
				2: optional int32 field2,
			}`,
			expected: map[string]*model.Struct{
				"StructWithFields": {
					Name: "StructWithFields",
					Fields: map[string]*model.Field{
						"field1": {
							Name: "field1",
							Type: "string",
							ID:   1,
						},
						"field2": {
							Name:     "field2",
							Type:     "int32",
							ID:       2,
							Optional: true,
						},
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseStructs(p.Document())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseStructs() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseConstValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *model.ConstValue
	}{
		{
			name:     "nil const value",
			input:    "",
			expected: nil,
		},
		{
			name:     "string const value",
			input:    "\"value\"",
			expected: &model.ConstValue{String: ptrOf("value")},
		},
		{
			name:     "int const value",
			input:    "123",
			expected: &model.ConstValue{Integer: ptrOf[int64](123)},
		},
		{
			name:     "float const value",
			input:    "123.456",
			expected: &model.ConstValue{Float: ptrOf(123.456)},
		},
		{
			name:     "id const value",
			input:    "id",
			expected: &model.ConstValue{Identifier: ptrOf("id")},
		},
		{
			name:     "list const value",
			input:    "[\"value\"]",
			expected: &model.ConstValue{List: []*model.ConstValue{{String: ptrOf("value")}}},
		},
		{
			name:     "map const value",
			input:    "{\"key\": \"value\"}",
			expected: &model.ConstValue{Map: map[string]*model.ConstValue{"key": {String: ptrOf("value")}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseConstValue(p.Const_value())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseConstValue() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseListValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []*model.ConstValue
	}{
		{
			name:     "empty list value",
			input:    "[]",
			expected: []*model.ConstValue{},
		},
		{
			name:     "single list value",
			input:    "[\"value\"]",
			expected: []*model.ConstValue{{String: ptrOf("value")}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseListValue(p.Const_list())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseListValue() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseMapValue(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected map[string]*model.ConstValue
	}{
		{
			name:     "empty map value",
			input:    "{}",
			expected: map[string]*model.ConstValue{},
		},
		{
			name:     "single map value",
			input:    "{\"key\": \"value\"}",
			expected: map[string]*model.ConstValue{"key": {String: ptrOf("value")}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.input)
			actual := parseMapValue(p.Const_map())
			if !CompareByJsonMarshal(actual, tt.expected) {
				t.Errorf("parseMapValue() = %s, want %s", J(actual), J(tt.expected))
			}
		})
	}
}

func TestParseAnnotations(t *testing.T) {
	tests := []struct {
		name        string
		annotations string
		expected    map[string]string
	}{
		{
			name:        "empty annotations",
			annotations: "",
			expected:    map[string]string{},
		},
		{
			name:        "single annotation",
			annotations: "(go.tag=\"json\")",
			expected:    map[string]string{"go.tag": "json"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := getParser(tt.annotations)
			actual := parseAnnotations(p.Type_annotations())
			if !reflect.DeepEqual(actual, tt.expected) {
				t.Errorf("parseAnnotations() = %v, want %v", actual, tt.expected)
			}
		})
	}
}

type mockLiteralNode struct {
	text string
}

func (n *mockLiteralNode) GetText() string {
	return n.text
}

func TestParseLiteral(t *testing.T) {
	tests := []struct {
		name     string
		literal  LiteralNode
		expected string
	}{
		{
			name:     "empty literal",
			literal:  nil,
			expected: "",
		},
		{
			name:     "single quote literal",
			literal:  &mockLiteralNode{text: "'hello'"},
			expected: "hello",
		},
		{
			name:     "double quote literal",
			literal:  &mockLiteralNode{text: "\"hello\""},
			expected: "hello",
		},
		{
			name:     "escaped single quote literal",
			literal:  &mockLiteralNode{text: "'hello\\'world'"},
			expected: "hello'world",
		},
		{
			name:     "escaped double quote literal",
			literal:  &mockLiteralNode{text: "\"hello\\\"world\""},
			expected: "hello\"world",
		},
		{
			name:     "malformed literal 1",
			literal:  &mockLiteralNode{text: "a"},
			expected: "",
		},
		{
			name:     "malformed literal 2",
			literal:  &mockLiteralNode{text: "aa'"},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := parseLiteral(tt.literal)
			if actual != tt.expected {
				t.Errorf("parseLiteral() = %v, want %v", actual, tt.expected)
			}
		})
	}
}

func getParser(input string) *gen.ThriftParser {
	lexer := gen.NewThriftLexer(antlr.NewInputStream(input))
	stream := antlr.NewCommonTokenStream(lexer, 0)
	p := gen.NewThriftParser(stream)
	p.RemoveErrorListeners()
	errorListener := new(parseErrorCollector)
	p.AddErrorListener(errorListener)
	return p
}

func ptrOf[T any](v T) *T {
	return &v
}

type JsonWrapper struct {
	value any
}

func (w *JsonWrapper) String() string {
	jsonStr, _ := json.Marshal(w.value)
	return string(jsonStr)
}

func J(v any) *JsonWrapper {
	return &JsonWrapper{value: v}
}

func CompareByJsonMarshal(a, b any) bool {
	return J(a).String() == J(b).String()
}
