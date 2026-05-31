package game

import (
	"bnszs-data/models"
)

// Subtitle 模型
type Subtitle struct {
	models.Record
	Alias  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Text   string `bns:"text;max:0" json:"text" xml:"text,attr"`
}

// 指定表名
func (Subtitle) TableName() string {
	return "SubtitleData.xml"
}

// 指定版本
func (Subtitle) TableVersion() string {
	return "0.1"
}

