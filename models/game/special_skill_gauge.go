package game

import (
	"bnszs-data/models"
)

// SpecialSkillGauge 模型
type SpecialSkillGauge struct {
	models.Record
	Job                  models.JobSeq `bns:"job;key:true;required:true;max:0" json:"job" xml:"job,attr"`
	GaugeIncreasePerSec  int16 `bns:"gauge-increase-per-sec;min:-32768;max:32767;default:0" json:"gauge-increase-per-sec" xml:"gauge-increase-per-sec,attr"`
}

// 指定表名
func (SpecialSkillGauge) TableName() string {
	return "SpecialSkillGaugeData.xml"
}

// 指定版本
func (SpecialSkillGauge) TableVersion() string {
	return "0.1"
}

