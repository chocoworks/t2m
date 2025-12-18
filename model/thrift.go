package model

type Document struct {
	Includes   []*Include            `json:"includes,omitempty"`
	Namespaces map[string]*Namespace `json:"namespaces,omitempty"`
	Types      map[string]*TypeDef   `json:"types,omitempty"`
	Consts     map[string]*Const     `json:"consts,omitempty"`
	Enums      map[string]*Enum      `json:"enums,omitempty"`
	Structs    map[string]*Struct    `json:"structs,omitempty"`

	SourcePath string // source file path
}

type Namespace struct {
	Language    string
	Path        string
	Annotations map[string]string `json:"annotations,omitempty"`
}

type Include struct {
	Path string
}

type TypeDef struct {
	Name        string
	Type        string
	Annotations map[string]string `json:"annotations,omitempty"`
}

type Const struct {
	Name  string
	Type  string
	Value *ConstValue
}

type Enum struct {
	Name        string
	Values      map[string]int32  `json:"values,omitempty"`
	Annotations map[string]string `json:"annotations,omitempty"`
}

type Struct struct {
	Name   string
	Fields map[string]*Field `json:"fields,omitempty"`

	Annotations map[string]string `json:"annotations,omitempty"`
}

type Field struct {
	Name         string
	Type         string
	ID           int32
	Optional     bool
	DefaultValue *ConstValue `json:"defaultValue,omitempty"`

	Annotations map[string]string `json:"annotations,omitempty"`
}

type ConstValue struct {
	Integer    *int64                 `json:"integer,omitempty"`
	Float      *float64               `json:"float,omitempty"`
	String     *string                `json:"string,omitempty"`
	Identifier *string                `json:"identifier,omitempty"`
	List       []*ConstValue          `json:"list,omitempty"`
	Map        map[string]*ConstValue `json:"map,omitempty"`
}
