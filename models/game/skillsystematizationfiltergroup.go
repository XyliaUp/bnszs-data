package game

import (
	"bnszs-data/models"
)

// Skillsystematizationfiltergroup 模型
type Skillsystematizationfiltergroup struct {
	models.Record
	Alias    string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name     string `bns:"name;max:0" json:"name" xml:"name,attr"`
	SortNo   int8 `bns:"sort-no;min:-128;max:127;default:0" json:"sort-no" xml:"sort-no,attr"`
	Tooltip  string `bns:"tooltip;max:0" json:"tooltip" xml:"tooltip,attr"`
}

// 指定表名
func (Skillsystematizationfiltergroup) TableName() string {
	return "SkillsystematizationfiltergroupData.xml"
}

// 指定版本
func (Skillsystematizationfiltergroup) TableVersion() string {
	return "0.1"
}

