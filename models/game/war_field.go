package game

import (
	"bnszs-data/models"
)

// WarField 模型
type WarField struct {
	models.Record
	Id                            int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MainZone                      string `bns:"main-zone;required:true;max:0" json:"main-zone" xml:"main-zone,attr"`
	BattleZone                    []string `bns:"battle-zone;required:true;repeat:10;max:0" json:"battle-zone" xml:"battle-zone,attr"`
	FieldBreakZone                []string `bns:"field-break-zone;required:true;repeat:2;max:0" json:"field-break-zone" xml:"field-break-zone,attr"`
	FieldBreakBossZone            string `bns:"field-break-boss-zone;required:true;max:0" json:"field-break-boss-zone" xml:"field-break-boss-zone,attr"`
	RequiredLevel                 int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel          int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest        []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck   WarFieldRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	FieldBreakZoneImprintEffect   string `bns:"field-break-zone-imprint-effect;required:true;max:0" json:"field-break-zone-imprint-effect" xml:"field-break-zone-imprint-effect,attr"`
	FieldBreakZoneImprintEnv      []string `bns:"field-break-zone-imprint-env;required:true;repeat:2;max:0" json:"field-break-zone-imprint-env" xml:"field-break-zone-imprint-env,attr"`
	BossBattleZoneEntranceEffect  string `bns:"boss-battle-zone-entrance-effect;required:true;max:0" json:"boss-battle-zone-entrance-effect" xml:"boss-battle-zone-entrance-effect,attr"`
	Group                         string `bns:"group;max:0" json:"group" xml:"group,attr"`
	FinishPcRespawn               string `bns:"finish-pc-respawn;required:true;max:0" json:"finish-pc-respawn" xml:"finish-pc-respawn,attr"`
}

// 指定表名
func (WarField) TableName() string {
	return "WarFieldData.xml"
}

// 指定版本
func (WarField) TableVersion() string {
	return "0.3"
}


// WarFieldRequiredPrecedingQuestCheck 枚举类型定义
type WarFieldRequiredPrecedingQuestCheck string

const (
	WarFieldRequiredPrecedingQuestCheck_AND WarFieldRequiredPrecedingQuestCheck = "and"
	WarFieldRequiredPrecedingQuestCheck_OR WarFieldRequiredPrecedingQuestCheck = "or"
)

func (t *WarFieldRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = WarFieldRequiredPrecedingQuestCheck(string(text))
	return nil
}

