package game

import (
	"bnszs-data/models"
)

// Skillmodifylimit 模型
type Skillmodifylimit struct {
	models.Record
	Alias                              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RecycleDurationMinRatioPercent     int16 `bns:"recycle-duration-min-ratio-percent;required:true;min:-32768;max:32767" json:"recycle-duration-min-ratio-percent" xml:"recycle-duration-min-ratio-percent,attr"`
	RecycleDurationMaxRatioPercent     int16 `bns:"recycle-duration-max-ratio-percent;required:true;min:-32768;max:32767" json:"recycle-duration-max-ratio-percent" xml:"recycle-duration-max-ratio-percent,attr"`
	DamagePowerPercentMinRatioPercent  int16 `bns:"damage-power-percent-min-ratio-percent;required:true;min:-32768;max:32767" json:"damage-power-percent-min-ratio-percent" xml:"damage-power-percent-min-ratio-percent,attr"`
	DamagePowerPercentMaxRatioPercent  int16 `bns:"damage-power-percent-max-ratio-percent;required:true;min:-32768;max:32767" json:"damage-power-percent-max-ratio-percent" xml:"damage-power-percent-max-ratio-percent,attr"`
	HpDrainPercentMinRatioPercent      int16 `bns:"hp-drain-percent-min-ratio-percent;required:true;min:-32768;max:32767" json:"hp-drain-percent-min-ratio-percent" xml:"hp-drain-percent-min-ratio-percent,attr"`
	HpDrainPercentMaxRatioPercent      int16 `bns:"hp-drain-percent-max-ratio-percent;required:true;min:-32768;max:32767" json:"hp-drain-percent-max-ratio-percent" xml:"hp-drain-percent-max-ratio-percent,attr"`
	HealPercentMinRatioPercent         int16 `bns:"heal-percent-min-ratio-percent;required:true;min:-32768;max:32767" json:"heal-percent-min-ratio-percent" xml:"heal-percent-min-ratio-percent,attr"`
	HealPercentMaxRatioPercent         int16 `bns:"heal-percent-max-ratio-percent;required:true;min:-32768;max:32767" json:"heal-percent-max-ratio-percent" xml:"heal-percent-max-ratio-percent,attr"`
}

// 指定表名
func (Skillmodifylimit) TableName() string {
	return "SkillmodifylimitData.xml"
}

// 指定版本
func (Skillmodifylimit) TableVersion() string {
	return "0.4"
}

