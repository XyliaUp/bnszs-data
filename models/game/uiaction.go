package game

import (
	"bnszs-data/models"
)

// Uiaction 模型
type Uiaction struct {
	models.Record
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Text   string `bns:"text;max:0" json:"text" xml:"text,attr"`
}

// 指定表名
func (Uiaction) TableName() string {
	return "UiactionData.xml"
}

// 指定版本
func (Uiaction) TableVersion() string {
	return "0.1"
}

