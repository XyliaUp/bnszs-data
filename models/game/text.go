package game

import (
	"bnszs-data/models"
)

// 文本模型
type Text struct {
	models.Record
	models.IReference
	Alias string `json:"alias" xml:"alias,attr"` // alias
	Text  string `json:"text" xml:",chardata"`   // element text content
}

// 指定表名
func (Text) TableName() string {
	return "TextData.x16"
}

// 实现引用主键
func (t *Text) GetReferenceKey() string {
	return t.Alias
}

// 实现引用转换值
func (t *Text) GetReferenceValue() interface{} {
	return t.Text
}
