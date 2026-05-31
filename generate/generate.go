package generate

import (
	"encoding/xml"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// XMLTable 表示XML表结构
type XMLTable struct {
	XMLName xml.Name     `xml:"table"`
	Name    string       `xml:"name,attr"`
	Type    string       `xml:"type,attr"`
	Version string       `xml:"version,attr"`
	Module  string       `xml:"module,attr"`
	Pattern string       `xml:"pattern,attr"` // 表名模式
	Els     []XMLElement `xml:"el"`
}

// XMLElement 表示XML元素
type XMLElement struct {
	XMLName xml.Name  `xml:"el"`
	Name    string    `xml:"name,attr"`
	Child   string    `xml:"child,attr"`
	Attrs   []XMLAttr `xml:"attribute"`
	Subs    []XMLSub  `xml:"sub"` // 新增sub子结构支持
}

// XMLSub 表示XML子结构
type XMLSub struct {
	XMLName xml.Name  `xml:"sub"`
	Name    string    `xml:"name,attr"`
	Attrs   []XMLAttr `xml:"attribute"`
}

// XMLAttr 表示XML属性
type XMLAttr struct {
	XMLName    xml.Name  `xml:"attribute"`
	Name       string    `xml:"name,attr"`
	Type       string    `xml:"type,attr"`
	Key        bool      `xml:"key,attr"`
	Required   bool      `xml:"required,attr"`
	Repeat     int       `xml:"repeat,attr"`
	Default    string    `xml:"default,attr"`
	Min        int64     `xml:"min,attr"`
	Max        int64     `xml:"max,attr"`
	FMin       float32   `xml:"fmin,attr"`
	FMax       float32   `xml:"fmax,attr"`
	Cases      []XMLCase `xml:"case"`
	Deprecated bool      `xml:"deprecated,attr"`
}

// XMLCase 表示XML枚举值
type XMLCase struct {
	XMLName xml.Name `xml:"case"`
	Name    string   `xml:"name,attr"`
}

// GoField 表示Go字段
type GoField struct {
	Name         string
	Type         string
	Tag          string
	IsStruct     bool
	StructDef    string
	OriginalName string // 保存原始属性名（包含-）
}

// GoModel 表示Go模型
type GoModel struct {
	Package    string
	StructName string
	Fields     []GoField
}

// 类型映射
var typeMap = map[string]string{
	"Int8":      "int8",
	"Int16":     "int16",
	"Int32":     "int32",
	"Int64":     "int64",
	"Float32":   "float32",
	"String":    "string",
	"Bool":      "bool",
	"Seq":       "string",
	"Seq16":     "string",
	"Prop_seq":  "models.PropSeq", // 临时映射，会在processAttribute中替换
	"Vector16":  "models.Vector16",
	"Vector32":  "models.Vector32",
	"IColor":    "models.IColor",
	"FColor":    "models.FColor",
	"Box":       "models.Box",
	"Angle":     "models.Angle",
	"Distance":  "models.Distance",
	"Velocity":  "models.Velocity",
	"ScriptObj": "models.ScriptObj",
	"Version":   "models.Version",
	"Icon":      "models.Icon",
	"XUnknown2": "string", // 未知类型，暂时用string代替
	"PropField": "models.PropField",
	"Publisher": "models.Publisher",
	"ProbSeq":   "models.ProbSeq", // 新增ProbSeq类型映射
}

// 生成模型的主函数
func GenerateModels() {
	log.Println("开始生成模型...")
	// 定义目录路径
	definitionDir := "definition"
	outputDir := "models/game"

	// 确保输出目录存在
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatalf("创建输出目录失败: %v", err)
	}

	// 遍历definition目录下的所有XML文件
	files, err := filepath.Glob(filepath.Join(definitionDir, "*.xml"))
	if err != nil {
		log.Fatalf("获取XML文件列表失败: %v", err)
	}

	// 遍历所有XML文件
	for _, file := range files {
		// 检查是否为text模型，如果是则跳过
		fileName := filepath.Base(file)
		if strings.EqualFold(fileName, "text.xml") {
			continue
		}

		// 读取XML文件内容
		data, err := ioutil.ReadFile(file)
		if err != nil {
			log.Fatalf("读取文件失败: %s %v", file, err)
		}

		// 解析XML
		var table XMLTable
		if err := xml.Unmarshal(data, &table); err != nil {
			log.Fatalf("解析XML失败: %s %v", file, err)
		}

		// 生成Go模型
		model := generateGoModel(table, file)

		// 写入文件
		// 将文件名中的-替换为_
		outputFile := filepath.Join(outputDir, strings.ToLower(strings.Replace(table.Name, "-", "_", -1))+".go")
		if err := writeGoModel(model, table, outputFile); err != nil {
			log.Fatalf("写入文件失败: %s %v", outputFile, err)
		}

		log.Printf("生成模型成功: %s\n", outputFile)
	}
}

// 生成Go模型
// 枚举定义映射，用于检测重复
// key: 枚举名称, value: 枚举定义内容
var enumDefinitions = make(map[string]string)

// toCamelCase 将输入字符串转换为规范的驼峰命名
func toCamelCase(s string) string {
	// 将连字符和下划线替换为空格
	s = strings.Replace(s, "-", " ", -1)
	s = strings.Replace(s, "_", " ", -1)

	// 使用正则表达式在大写字母前添加空格
	re := regexp.MustCompile("([a-z])([A-Z])")
	s = re.ReplaceAllString(s, "$1 $2")

	// 分割字符串并转换为驼峰命名
	var parts []string
	for _, part := range strings.Fields(s) {
		parts = append(parts, strings.Title(part))
	}
	return strings.Join(parts, "")
}

func generateGoModel(table XMLTable, fileName string) GoModel {
	var fields []GoField
	// 处理表名，转换为规范的驼峰命名
	structName := toCamelCase(table.Name)

	// 查找record元素
	var recordEl XMLElement
	for _, el := range table.Els {
		if el.Name == "record" {
			recordEl = el
			break
		}
	}

	// 处理每个属性
	for _, attr := range recordEl.Attrs {
		// 检查是否为deprecated属性
		if attr.Deprecated {
			continue
		}

		goField := processAttribute(attr, table, fileName, enumDefinitions)
		fields = append(fields, goField)
	}

	// 收集所有子结构及其属性，保持XML中的顺序
	var subStructs []struct {
		name     string
		sub      XMLSub
		position int
	}

	for i, sub := range recordEl.Subs {
		subStructs = append(subStructs, struct {
			name     string
			sub      XMLSub
			position int
		}{
			name:     structName + toCamelCase(sub.Name),
			sub:      sub,
			position: i,
		})
	}

	// 按XML中的顺序处理子结构
	for _, ss := range subStructs {
		subStructName := ss.name
		sub := ss.sub

		// 为子结构创建对应的结构体
		var subFields []GoField

		// 处理子结构的属性
		for _, attr := range sub.Attrs {
			// 为子结构创建临时XMLTable对象
			// 使用基本表名和子结构名的组合，确保枚举类型名唯一性
			subTable := XMLTable{Name: table.Name + "_" + sub.Name}
			goField := processAttribute(attr, subTable, fileName, enumDefinitions)
			subFields = append(subFields, goField)
		}

		// 收集子结构字段中的枚举定义
		var subEnumDefs []string
		for _, field := range subFields {
			if field.IsStruct {
				subEnumDefs = append(subEnumDefs, field.StructDef)
			}
		}

		// 生成子结构体定义
		var subStructDef strings.Builder
		subStructDef.WriteString(fmt.Sprintf("// %s 子结构\ntype %s struct {\n", subStructName, subStructName))

		// 计算最长字段名长度，用于对齐
		maxFieldNameLength := 0
		for _, field := range subFields {
			if len(field.Name) > maxFieldNameLength {
				maxFieldNameLength = len(field.Name)
			}
		}

		// 写入子结构体字段
		for _, field := range subFields {
			spaces := maxFieldNameLength - len(field.Name) + 1
			subStructDef.WriteString(fmt.Sprintf("\t%s %s%s `%s`\n",
				field.Name, strings.Repeat(" ", spaces), field.Type, field.Tag))
		}

		// 结束子结构体定义
		subStructDef.WriteString("}\n")

		// 添加子结构字段的枚举定义
		for _, enumDef := range subEnumDefs {
			subStructDef.WriteString("\n")
			subStructDef.WriteString(enumDef)
		}

		// 添加子结构体作为主结构体的字段
		fieldName := subStructName
		fieldType := subStructName
		fieldTag := fmt.Sprintf("bns:\"%s\" json:\"%s\" xml:\"%s\"", sub.Name, sub.Name, sub.Name)

		// 处理结构体名称中的连字符
		fieldName = strings.Replace(fieldName, "-", "_", -1)
		fieldType = strings.Replace(fieldType, "-", "_", -1)

		fields = append(fields, GoField{
			Name:         fieldName,
			Type:         fieldType,
			Tag:          fieldTag,
			IsStruct:     true,
			StructDef:    subStructDef.String(),
			OriginalName: sub.Name,
		})
	}

	return GoModel{
		Package:    "game",
		StructName: structName,
		Fields:     fields,
	}
}

// 处理属性
func processAttribute(attr XMLAttr, table XMLTable, fileName string, enumDefinitions map[string]string) GoField {
	// 字段名转换为驼峰命名法（首字母大写）
	// 先将连字符替换为下划线
	cleanAttrName := strings.Replace(attr.Name, "-", "_", -1)
	// 按下划线分割并转换为驼峰
	parts := strings.Split(cleanAttrName, "_")
	for i, part := range parts {
		parts[i] = strings.Title(part)
	}
	fieldName := strings.Join(parts, "")

	// 确保字段名不包含连字符
	fieldName = strings.Replace(fieldName, "-", "_", -1)
	fieldType := getGoType(attr)

	// 如果是重复字段，将类型改为切片
	if attr.Repeat > 1 {
		fieldType = "[]" + fieldType
	}
	// 构建bns标签
	bnsTag := fmt.Sprintf("%s", attr.Name)

	// 添加主键标识
	if attr.Key {
		bnsTag += ";key:true"
	}

	// 添加必填标识
	if attr.Required {
		bnsTag += ";required:true"
	}

	// 添加重复标识
	if attr.Repeat > 1 {
		bnsTag += fmt.Sprintf(";repeat:%d", attr.Repeat)
	}

	// 添加最小值
	if attr.Min != 0 {
		bnsTag += fmt.Sprintf(";min:%d", attr.Min)
	}

	// 添加最大值
	if attr.Max != 2147483647 {
		bnsTag += fmt.Sprintf(";max:%d", attr.Max)
	}

	// 添加默认值
	if attr.Default != "" {
		bnsTag += fmt.Sprintf(";default:%s", attr.Default)
	}

	// 构建标签，将bns标签放在最前面
	tag := fmt.Sprintf("bns:\"%s\" json:\"%s\" xml:\"%s,attr\"", bnsTag, attr.Name, attr.Name)

	// 处理包含Cases的类型（枚举）
	// 特殊处理预定义类型
	if attr.Type == "prop_field" || attr.Type == "publisher" || attr.Type == "probseq" {
		// 这些类型在models/types.go中预定义
		fieldType = "models." + attr.Type
		return GoField{
			Name:         fieldName,
			Type:         fieldType,
			Tag:          tag,
			IsStruct:     false,
			StructDef:    "",
			OriginalName: attr.Name,
		}
	} else if attr.Type == "Prop_seq" {
		// 根据属性名选择对应的公共枚举类型
		var enumType string
		switch {
		case strings.Contains(attr.Name, "job"):
			enumType = "models.JobSeq"
		case strings.Contains(attr.Name, "race"):
			enumType = "models.RaceSeq"
		case strings.Contains(attr.Name, "sex"):
			enumType = "models.SexSeq"
		case strings.Contains(attr.Name, "stance"):
			enumType = "models.StanceSeq"
		default:
			// 如果无法确定类型，使用通用的PropSeq
			enumType = "models.PropSeq"
		}
		fieldType = enumType
		return GoField{
			Name:         fieldName,
			Type:         fieldType,
			Tag:          tag,
			IsStruct:     false,
			StructDef:    "",
			OriginalName: attr.Name,
		}
	}

	// 处理枚举类型
	if len(attr.Cases) > 0 {
		// 处理表名和属性名中的连字符，并转换为驼峰命名
		cleanTableName := strings.Replace(table.Name, "-", "_", -1)
		cleanAttrName := strings.Replace(attr.Name, "-", "_", -1)

		// 将下划线命名转换为驼峰命名
		typeNameParts := []string{}
		for _, part := range strings.Split(cleanTableName, "_") {
			typeNameParts = append(typeNameParts, strings.Title(part))
		}
		for _, part := range strings.Split(cleanAttrName, "_") {
			typeNameParts = append(typeNameParts, strings.Title(part))
		}
		typeName := strings.Join(typeNameParts, "")
		fieldType = typeName

		// 生成枚举定义内容
		var structDef strings.Builder
		structDef.WriteString(fmt.Sprintf("// %s 枚举类型定义\n", typeName))
		structDef.WriteString(fmt.Sprintf("type %s string\n\n", typeName))
		structDef.WriteString("const (\n")
		for _, c := range attr.Cases {
			// 将连字符和空格替换为下划线，生成有效的Go常量名称
			constName := strings.ToUpper(strings.Replace(strings.Replace(c.Name, "-", "_", -1), " ", "_", -1))
			structDef.WriteString(fmt.Sprintf("	%s_%s %s = \"%s\"\n", typeName, constName, typeName, c.Name))
		}
		structDef.WriteString(")\n\n") // 添加空行，确保与后面的函数定义分隔

		// 注：UnmarshalText接口用于从文本格式（如JSON/XML）解析枚举值
		structDef.WriteString(fmt.Sprintf("func (t *%s) UnmarshalText(text []byte) error {\n", typeName))
		structDef.WriteString(fmt.Sprintf("	*t = %s(string(text))\n", typeName))
		structDef.WriteString("	return nil\n")
		structDef.WriteString("}\n\n") // 添加空行，确保与后面的代码分隔

		// 检查枚举是否已存在
		if existingDef, exists := enumDefinitions[typeName]; exists {
			// 比较枚举定义是否一致
			if existingDef == structDef.String() {
				// 枚举定义完全一致，复用已有枚举
				return GoField{
					Name:         fieldName,
					Type:         fieldType,
					Tag:          tag,
					IsStruct:     false, // 已存在，不需要再次写入
					StructDef:    "",
					OriginalName: attr.Name,
				}
			} else {
				// 枚举定义不一致，输出错误并终止程序
				log.Fatalf("错误: 枚举 %s 已存在但定义不一致\n现有定义:\n%s\n新定义:\n%s\n", typeName, existingDef, structDef.String())
			}
		} else {
			// 枚举不存在，添加到映射
			enumDefinitions[typeName] = structDef.String()
		}

		return GoField{
			Name:         fieldName,
			Type:         fieldType,
			Tag:          tag,
			IsStruct:     true,
			StructDef:    structDef.String(),
			OriginalName: attr.Name,
		}
	}

	// 处理普通类型
	return GoField{
		Name:         fieldName,
		Type:         fieldType,
		Tag:          tag,
		IsStruct:     false,
		StructDef:    "",
		OriginalName: attr.Name,
	}
}

// 获取Go类型
func getGoType(attr XMLAttr) string {
	if goType, ok := typeMap[attr.Type]; ok {
		return goType
	}

	// 默认返回string
	return "string"
}

// 写入Go模型
func writeGoModel(model GoModel, table XMLTable, outputFile string) error {
	// 创建文件
	f, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("创建文件失败: %w", err)
	}
	defer f.Close()

	// 写入包声明
	if _, err := f.WriteString(fmt.Sprintf("package %s\n\n", model.Package)); err != nil {
		return fmt.Errorf("写入包声明失败: %w", err)
	}

	// 写入导入语句
	imports := "import (\n\t\"bnszs-data/models\"\n)\n\n"
	if _, err := f.WriteString(imports); err != nil {
		return fmt.Errorf("写入导入语句失败: %w", err)
	}

	// 写入主结构体定义
	// 生成结构体名称（确保不包含连字符）
	structName := model.StructName
	structName = strings.Replace(structName, "-", "_", -1)
	if strings.Contains(structName, "-") {
		parts := strings.Split(structName, "-")
		for i, part := range parts {
			if i > 0 {
				parts[i] = strings.Title(part)
			}
		}
		structName = strings.Join(parts, "")
	}

	structDef := fmt.Sprintf("// %s 模型\ntype %s struct {\n\tmodels.Record\n", structName, structName)
	if _, err := f.WriteString(structDef); err != nil {
		return fmt.Errorf("写入主结构体定义失败: %w", err)
	}

	// 写入字段
	// 首先计算最长字段名长度，用于对齐
	maxFieldNameLength := 0
	for _, field := range model.Fields {
		if len(field.Name) > maxFieldNameLength {
			maxFieldNameLength = len(field.Name)
		}
	}

	// 写入对齐的字段
	for _, field := range model.Fields {
		// 计算需要填充的空格数
		spaces := maxFieldNameLength - len(field.Name) + 1 // +1 为了至少有一个空格
		fieldLine := fmt.Sprintf("\t%s %s%s `%s`\n",
			field.Name, strings.Repeat(" ", spaces), field.Type, field.Tag)

		if _, err := f.WriteString(fieldLine); err != nil {
			return fmt.Errorf("写入字段失败: %w", err)
		}
	}

	// 结束结构体定义
	if _, err := f.WriteString("}\n"); err != nil {
		return fmt.Errorf("写入结构体结束失败: %w", err)
	}

	// 写入TableName方法
	structNameForMethod := model.StructName
	// 确保方法接收者名称不包含连字符
	structNameForMethod = strings.Replace(structNameForMethod, "-", "_", -1)
	if strings.Contains(structNameForMethod, "-") {
		parts := strings.Split(structNameForMethod, "-")
		for i, part := range parts {
			if i > 0 {
				parts[i] = strings.Title(part)
			}
		}
		structNameForMethod = strings.Join(parts, "")
	}

	// 生成表名：优先使用pattern属性，如果没有则使用驼峰命名+Data.xml
	var tableName string
	if table.Pattern != "" {
		tableName = table.Pattern
		// 将表名中的单个反斜杠替换为双反斜杠
		tableName = strings.Replace(tableName, "\\", "\\\\", -1)
	} else {
		// 驼峰命名
		camelCaseName := structNameForMethod
		// 添加Data.xml后缀
		tableName = camelCaseName + "Data.xml"
	}

	tableNameMethod := fmt.Sprintf("\n// 指定表名\nfunc (%s) TableName() string {\n\treturn \"%s\"\n}\n", structNameForMethod, tableName)
	if _, err := f.WriteString(tableNameMethod); err != nil {
		return fmt.Errorf("写入TableName方法失败: %w", err)
	}

	// 生成TableVersion方法
	tableVersionMethod := fmt.Sprintf("\n// 指定版本\nfunc (%s) TableVersion() string {\n\treturn \"%s\"\n}\n\n", structNameForMethod, table.Version)
	if _, err := f.WriteString(tableVersionMethod); err != nil {
		return fmt.Errorf("写入TableVersion方法失败: %w", err)
	}

	// 写入结构体定义（包括子结构体和枚举类型）
	// 跟踪已写入的类型定义，避免重复写入
	writtenTypes := make(map[string]bool)
	for _, field := range model.Fields {
		if field.IsStruct && field.StructDef != "" {
			// 提取类型名称（无论是结构体还是枚举）
			lines := strings.Split(field.StructDef, "\n")
			var typeName string
			for _, line := range lines {
				if strings.HasPrefix(line, "type ") && (strings.Contains(line, " struct") || strings.Contains(line, " string")) {
					parts := strings.Fields(line)
					if len(parts) >= 2 {
						typeName = parts[1]
						break
					}
				}
			}

			// 如果类型名称不为空且未写入过，则写入
			if typeName != "" && !writtenTypes[typeName] {
				if _, err := f.WriteString("\n"); err != nil {
					return fmt.Errorf("写入换行失败: %w", err)
				}
				if _, err := f.WriteString(field.StructDef); err != nil {
					return fmt.Errorf("写入类型定义失败: %w", err)
				}
				writtenTypes[typeName] = true
			}
		}
	}

	return nil
}
