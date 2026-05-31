package game

import (
	"bnszs-data/models"
)

// MasteryLevel 模型
type MasteryLevel struct {
	models.Record
	MasteryLevel                int8 `bns:"mastery-level;key:true;required:true;min:1;max:100" json:"mastery-level" xml:"mastery-level,attr"`
	MasteryExp                  int64 `bns:"mastery-exp;required:true;max:6000000000000" json:"mastery-exp" xml:"mastery-exp,attr"`
	SkillBuildUpPoint           int16 `bns:"skill-build-up-point;min:-32768;max:32767;default:0" json:"skill-build-up-point" xml:"skill-build-up-point,attr"`
	CannotMasteryExpUpInMinExp  bool `bns:"cannot-mastery-exp-up-in-min-exp;max:0;default:n" json:"cannot-mastery-exp-up-in-min-exp" xml:"cannot-mastery-exp-up-in-min-exp,attr"`
	UnlockItem                  string `bns:"unlock-item;max:0" json:"unlock-item" xml:"unlock-item,attr"`
	UnlockItemCount             int16 `bns:"unlock-item-count;min:-32768;max:32767;default:0" json:"unlock-item-count" xml:"unlock-item-count,attr"`
	AcquireTp                   int8 `bns:"acquire-tp;max:127;default:1" json:"acquire-tp" xml:"acquire-tp,attr"`
	CurrentStatPoint            int16 `bns:"current-stat-point;min:-32768;max:32767;default:0" json:"current-stat-point" xml:"current-stat-point,attr"`
	AccumulatedAcquireTp        int16 `bns:"accumulated-acquire-tp;min:-32768;max:32767" json:"accumulated-acquire-tp" xml:"accumulated-acquire-tp,attr"`
	LevelGuidePath              string `bns:"level-guide-path;max:100" json:"level-guide-path" xml:"level-guide-path,attr"`
	AdditionalStatPointMax      int16 `bns:"additional-stat-point-max;max:1000;default:0" json:"additional-stat-point-max" xml:"additional-stat-point-max,attr"`
	StatPointAttackerMax        int16 `bns:"stat-point-attacker-max;max:1000;default:0" json:"stat-point-attacker-max" xml:"stat-point-attacker-max,attr"`
	StatPointDefenderMax        int16 `bns:"stat-point-defender-max;max:1000;default:0" json:"stat-point-defender-max" xml:"stat-point-defender-max,attr"`
	TeleportPriceLevelWeight    int8 `bns:"teleport-price-level-weight;max:10000;default:100" json:"teleport-price-level-weight" xml:"teleport-price-level-weight,attr"`
}

// 指定表名
func (MasteryLevel) TableName() string {
	return "MasteryLevelData.xml"
}

// 指定版本
func (MasteryLevel) TableVersion() string {
	return "2.0"
}

