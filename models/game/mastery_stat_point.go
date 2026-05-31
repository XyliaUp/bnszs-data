package game

import (
	"bnszs-data/models"
)

// MasteryStatPoint 模型
type MasteryStatPoint struct {
	models.Record
	StatPointAttribute  MasteryStatPointStatPointAttribute `bns:"stat-point-attribute;key:true;required:true;max:0" json:"stat-point-attribute" xml:"stat-point-attribute,attr"`
	StatPoint           int16 `bns:"stat-point;key:true;required:true;min:1;max:1000" json:"stat-point" xml:"stat-point,attr"`
	StatEffect          string `bns:"stat-effect;max:0" json:"stat-effect" xml:"stat-effect,attr"`
	EventEffect         []string `bns:"event-effect;repeat:4;max:0" json:"event-effect" xml:"event-effect,attr"`
	Description         string `bns:"description;max:0" json:"description" xml:"description,attr"`
}

// 指定表名
func (MasteryStatPoint) TableName() string {
	return "MasteryStatPointData.xml"
}

// 指定版本
func (MasteryStatPoint) TableVersion() string {
	return "0.5"
}


// MasteryStatPointStatPointAttribute 枚举类型定义
type MasteryStatPointStatPointAttribute string

const (
	MasteryStatPointStatPointAttribute_ATTACKER MasteryStatPointStatPointAttribute = "attacker"
	MasteryStatPointStatPointAttribute_DEFENDER MasteryStatPointStatPointAttribute = "defender"
)

func (t *MasteryStatPointStatPointAttribute) UnmarshalText(text []byte) error {
	*t = MasteryStatPointStatPointAttribute(string(text))
	return nil
}

