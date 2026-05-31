package game

import (
	"bnszs-data/models"
)

// MasteryStatPointPick 模型
type MasteryStatPointPick struct {
	models.Record
	StatPointPickAttribute  MasteryStatPointPickStatPointPickAttribute `bns:"stat-point-pick-attribute;key:true;required:true;max:0" json:"stat-point-pick-attribute" xml:"stat-point-pick-attribute,attr"`
	StatPointTier           int8 `bns:"stat-point-tier;key:true;required:true;max:100" json:"stat-point-tier" xml:"stat-point-tier,attr"`
	StatPointJob            models.JobSeq `bns:"stat-point-job;key:true;required:true;max:0" json:"stat-point-job" xml:"stat-point-job,attr"`
	RequiredStatPoint       int16 `bns:"required-stat-point;min:-32768;max:32767;default:0" json:"required-stat-point" xml:"required-stat-point,attr"`
	Effect                  string `bns:"effect;max:0" json:"effect" xml:"effect,attr"`
	Description             string `bns:"description;max:0" json:"description" xml:"description,attr"`
}

// 指定表名
func (MasteryStatPointPick) TableName() string {
	return "MasteryStatPointPickData.xml"
}

// 指定版本
func (MasteryStatPointPick) TableVersion() string {
	return "0.5"
}


// MasteryStatPointPickStatPointPickAttribute 枚举类型定义
type MasteryStatPointPickStatPointPickAttribute string

const (
	MasteryStatPointPickStatPointPickAttribute_SLOT1 MasteryStatPointPickStatPointPickAttribute = "slot1"
	MasteryStatPointPickStatPointPickAttribute_SLOT2 MasteryStatPointPickStatPointPickAttribute = "slot2"
	MasteryStatPointPickStatPointPickAttribute_SLOT3 MasteryStatPointPickStatPointPickAttribute = "slot3"
	MasteryStatPointPickStatPointPickAttribute_SLOT4 MasteryStatPointPickStatPointPickAttribute = "slot4"
	MasteryStatPointPickStatPointPickAttribute_SLOT5 MasteryStatPointPickStatPointPickAttribute = "slot5"
)

func (t *MasteryStatPointPickStatPointPickAttribute) UnmarshalText(text []byte) error {
	*t = MasteryStatPointPickStatPointPickAttribute(string(text))
	return nil
}

