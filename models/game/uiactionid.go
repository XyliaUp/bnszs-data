package game

import (
	"bnszs-data/models"
)

// Uiactionid 模型
type Uiactionid struct {
	models.Record
	Alias   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Action  string `bns:"action;max:256" json:"action" xml:"action,attr"`
}

// 指定表名
func (Uiactionid) TableName() string {
	return "UiactionidData.xml"
}

// 指定版本
func (Uiactionid) TableVersion() string {
	return "0.2"
}

