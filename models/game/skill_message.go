package game

import (
	"bnszs-data/models"
)

// SkillMessage 模型
type SkillMessage struct {
	models.Record
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Skill3Id     int32 `bns:"skill3-id;key:true;required:true;min:1;max:200000000" json:"skill3-id" xml:"skill3-id,attr"`
	VariationId  int8 `bns:"variation-id;key:true;required:true;min:-128;max:127" json:"variation-id" xml:"variation-id,attr"`
	Message      []string `bns:"message;repeat:4;max:0" json:"message" xml:"message,attr"`
	Probability  []int16 `bns:"probability;repeat:4;max:100;default:0" json:"probability" xml:"probability,attr"`
}

// 指定表名
func (SkillMessage) TableName() string {
	return "SkillMessageData.xml"
}

// 指定版本
func (SkillMessage) TableVersion() string {
	return "0.1"
}

