package parser

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/antlr4-go/antlr/v4"
	"github.com/chocoworks/t2m/model"
	gen "github.com/chocoworks/t2m/parser/gen/antlr"
)

type parseErrorCollector struct {
	*antlr.DefaultErrorListener
	errorLogs []string
}

func (l *parseErrorCollector) SyntaxError(recognizer antlr.Recognizer, offendingSymbol interface{}, line, column int, msg string, e antlr.RecognitionException) {
	l.errorLogs = append(l.errorLogs, fmt.Sprintf("line %d:%d %s", line, column, msg))
}

func ParseThriftDocument(input io.Reader, sourcePath string) (*model.Document, error) {
	lexer := gen.NewThriftLexer(antlr.NewIoStream(input))
	stream := antlr.NewCommonTokenStream(lexer, 0)
	p := gen.NewThriftParser(stream)
	errorListener := new(parseErrorCollector)
	p.RemoveErrorListeners()
	p.AddErrorListener(errorListener)
	tree := p.Document()

	if len(errorListener.errorLogs) > 0 {
		return nil, fmt.Errorf("parse thrift document failed: %v", errorListener.errorLogs)
	}

	document := &model.Document{
		Includes:   parseIncludes(tree),
		Namespaces: parseNamespaces(tree),
		Types:      parseTypes(tree),
		Consts:     parseConsts(tree),
		Enums:      parseEnums(tree),
		Structs:    parseStructs(tree),
		SourcePath: sourcePath,
	}

	return document, nil
}

func parseIncludes(tree gen.IDocumentContext) []*model.Include {
	includes := []*model.Include{}
	for _, header := range tree.AllHeader() {
		if include := header.Include_(); include != nil {
			includes = append(includes, &model.Include{
				Path: parseLiteral(include.LITERAL()),
			})
		}
	}
	return includes
}

func parseNamespaces(tree gen.IDocumentContext) map[string]*model.Namespace {
	namespaces := map[string]*model.Namespace{}
	for _, header := range tree.AllHeader() {
		if namespace := header.Namespace_(); namespace != nil {
			lang := namespace.IDENTIFIER(0).GetText()
			path := ""
			if namespace.IDENTIFIER(1) != nil {
				path = namespace.IDENTIFIER(1).GetText()
			} else if namespace.LITERAL() != nil {
				path = parseLiteral(namespace.LITERAL())
			}
			var annotations = parseAnnotations(namespace.Type_annotations())
			namespaces[lang] = &model.Namespace{
				Language:    lang,
				Path:        path,
				Annotations: annotations,
			}
		}
	}
	return namespaces
}

func parseTypes(tree gen.IDocumentContext) map[string]*model.TypeDef {
	types := map[string]*model.TypeDef{}
	for _, definition := range tree.AllDefinition() {
		if typedef := definition.Typedef_(); typedef != nil {
			sourceTypeName := typedef.Field_type().GetText()
			targetTypeName := typedef.IDENTIFIER().GetText()
			types[targetTypeName] = &model.TypeDef{
				Name:        targetTypeName,
				Type:        sourceTypeName,
				Annotations: parseAnnotations(typedef.Type_annotations()),
			}
		}
	}
	return types
}

func parseConsts(tree gen.IDocumentContext) map[string]*model.Const {
	consts := map[string]*model.Const{}
	for _, definition := range tree.AllDefinition() {
		if constdef := definition.Const_rule(); constdef != nil {
			typeName := constdef.Field_type().GetText()
			name := constdef.IDENTIFIER().GetText()
			consts[name] = &model.Const{
				Name:  name,
				Type:  typeName,
				Value: parseConstValue(constdef.Const_value()),
			}
		}
	}
	return consts
}

func parseEnums(tree gen.IDocumentContext) map[string]*model.Enum {
	enums := map[string]*model.Enum{}
	for _, definition := range tree.AllDefinition() {
		if enumdef := definition.Enum_rule(); enumdef != nil {
			name := enumdef.IDENTIFIER().GetText()
			enums[name] = &model.Enum{
				Name:        name,
				Values:      parseEnumValues(enumdef.AllEnum_field()),
				Annotations: parseAnnotations(enumdef.Type_annotations()),
			}
		}
	}
	return enums
}

func parseEnumValues(fields []gen.IEnum_fieldContext) map[string]int32 {
	values := map[string]int32{}
	for _, field := range fields {
		name := field.IDENTIFIER().GetText()
		var value int64 = 0
		if field.Integer() != nil {
			value, _ = strconv.ParseInt(field.Integer().GetText(), 10, 32)
		}
		values[name] = int32(value)
	}
	return values
}

func parseStructs(tree gen.IDocumentContext) map[string]*model.Struct {
	structs := map[string]*model.Struct{}
	for _, definition := range tree.AllDefinition() {
		if structdef := definition.Struct_(); structdef != nil {
			name := structdef.IDENTIFIER().GetText()
			structs[name] = &model.Struct{
				Name:        name,
				Fields:      parseFields(structdef.AllField()),
				Annotations: parseAnnotations(structdef.Type_annotations()),
			}
		}
	}
	return structs
}

func parseField(field gen.IFieldContext) *model.Field {
	id, _ := strconv.Atoi(field.Field_id().Integer().GetText())
	name := field.IDENTIFIER().GetText()
	optional := field.Field_req() != nil && field.Field_req().GetText() == "optional"
	return &model.Field{
		ID:           int32(id),
		Name:         name,
		Type:         field.Field_type().GetText(),
		Optional:     optional,
		DefaultValue: parseConstValue(field.Const_value()),
		Annotations:  parseAnnotations(field.Type_annotations()),
	}

}

func parseFields(fields []gen.IFieldContext) map[string]*model.Field {
	fieldsMap := map[string]*model.Field{}
	for _, field := range fields {
		parsed := parseField(field)
		if parsed != nil {
			fieldsMap[parsed.Name] = parsed
		}
	}
	return fieldsMap
}

func parseConstValue(constValue gen.IConst_valueContext) *model.ConstValue {
	if constValue == nil {
		return nil
	}
	value := &model.ConstValue{}
	if v := constValue.Integer(); v != nil {
		intNum, _ := strconv.ParseInt(v.GetText(), 10, 64)
		value.Integer = &intNum
	} else if v := constValue.DOUBLE(); v != nil {
		floatNum, _ := strconv.ParseFloat(v.GetText(), 64)
		value.Float = &floatNum
	} else if v := constValue.LITERAL(); v != nil {
		str := parseLiteral(v)
		value.String = &str
	} else if v := constValue.IDENTIFIER(); v != nil {
		id := v.GetText()
		value.Identifier = &id
	} else if v := constValue.Const_list(); v != nil {
		value.List = parseListValue(v)
	} else if v := constValue.Const_map(); v != nil {
		value.Map = parseMapValue(v)
	} else {
		return nil
	}
	return value
}

func parseListValue(listValue gen.IConst_listContext) []*model.ConstValue {
	list := []*model.ConstValue{}
	for _, item := range listValue.AllConst_value() {
		list = append(list, parseConstValue(item))
	}
	return list
}

func parseMapValue(mapValue gen.IConst_mapContext) map[string]*model.ConstValue {
	m := map[string]*model.ConstValue{}
	for _, entry := range mapValue.AllConst_map_entry() {
		key := entry.Const_value(0).GetText()
		if entry.Const_value(0).LITERAL() != nil {
			key = parseLiteral(entry.Const_value(0).LITERAL())
		}
		m[key] = parseConstValue(entry.Const_value(1))
	}
	return m
}

func parseAnnotations(annos gen.IType_annotationsContext) map[string]string {
	if annos == nil {
		return nil
	}
	annotations := map[string]string{}
	for _, anno := range annos.AllType_annotation() {
		name := anno.IDENTIFIER().GetText()
		var value string = ""
		if annoValue := anno.Annotation_value(); annoValue != nil {
			value = parseLiteral(annoValue.LITERAL())
		}
		annotations[name] = value
	}
	return annotations
}

var (
	escapeChars = map[rune]rune{
		'n':  '\n',
		'r':  '\r',
		't':  '\t',
		'b':  '\b',
		'f':  '\f',
		'\\': '\\',
		'"':  '"',
		'\'': '\'',
	}
)

type LiteralNode interface {
	GetText() string
}

func parseLiteral(literal LiteralNode) string {
	if literal == nil {
		return ""
	}
	rawStr := literal.GetText()
	if len(rawStr) <= 2 {
		return ""
	}
	quote := rawStr[0]
	if quote != '"' && quote != '\'' {
		return ""
	}
	builder := strings.Builder{}
	lastRune := rune(0)
	for _, r := range rawStr[1 : len(rawStr)-1] {
		if lastRune == '\\' {
			builder.WriteRune(escapeChars[r])
		} else if r != '\\' {
			builder.WriteRune(r)
		}
		lastRune = r
	}
	return builder.String()
}
