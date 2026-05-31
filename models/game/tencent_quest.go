package game

import (
	"bnszs-data/models"
)

// TencentQuest 模型
type TencentQuest struct {
	models.Record
	Questid        int16 `bns:"questid;key:true;required:true;min:1;max:25200" json:"questid" xml:"questid,attr"`
	CheckVitality  bool `bns:"check-vitality;max:0;default:y" json:"check-vitality" xml:"check-vitality,attr"`
}

// 指定表名
func (TencentQuest) TableName() string {
	return "TencentQuestData.xml"
}

// 指定版本
func (TencentQuest) TableVersion() string {
	return "0.2"
}

