package game

import (
	"bnszs-data/models"
)

// SimpleField 模型
type SimpleField struct {
	models.Record
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Zone                         string `bns:"zone;required:true;max:0" json:"zone" xml:"zone,attr"`
	Id                           int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	MaxPcCount                   int16 `bns:"max-pc-count;required:true;min:1;max:100" json:"max-pc-count" xml:"max-pc-count,attr"`
	RequiredLevel                int8 `bns:"required-level;max:100;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasteryLevel         int8 `bns:"required-mastery-level;max:100;default:0" json:"required-mastery-level" xml:"required-mastery-level,attr"`
	RequiredPrecedingQuest       []string `bns:"required-preceding-quest;repeat:3;max:0" json:"required-preceding-quest" xml:"required-preceding-quest,attr"`
	RequiredPrecedingQuestCheck  SimpleFieldRequiredPrecedingQuestCheck `bns:"required-preceding-quest-check;max:0;default:and" json:"required-preceding-quest-check" xml:"required-preceding-quest-check,attr"`
	Group                        string `bns:"group;max:0" json:"group" xml:"group,attr"`
	RecommendAttackPower         int16 `bns:"recommend-attack-power;max:9999;default:0" json:"recommend-attack-power" xml:"recommend-attack-power,attr"`
	StandardGearWeapon           string `bns:"standard-gear-weapon;required:true;max:0" json:"standard-gear-weapon" xml:"standard-gear-weapon,attr"`
	SimpleFieldName2             string `bns:"simple-field-name2;max:0" json:"simple-field-name2" xml:"simple-field-name2,attr"`
	SimpleFieldDesc              string `bns:"simple-field-desc;max:0" json:"simple-field-desc" xml:"simple-field-desc,attr"`
	RewardSummary                string `bns:"reward-summary;max:0" json:"reward-summary" xml:"reward-summary,attr"`
	UiTextGrade                  int8 `bns:"ui-text-grade;min:-128;max:8;default:0" json:"ui-text-grade" xml:"ui-text-grade,attr"`
	Tactic                       string `bns:"tactic;max:0" json:"tactic" xml:"tactic,attr"`
	RecommendAlias               string `bns:"recommend-alias;max:0" json:"recommend-alias" xml:"recommend-alias,attr"`
	RecommendLevelMin            int8 `bns:"recommend-level-min;min:-128;max:127;default:0" json:"recommend-level-min" xml:"recommend-level-min,attr"`
	RecommendLevelMax            int8 `bns:"recommend-level-max;min:-128;max:127;default:0" json:"recommend-level-max" xml:"recommend-level-max,attr"`
	RecommendMasteryLevelMin     int8 `bns:"recommend-mastery-level-min;min:-128;max:127;default:0" json:"recommend-mastery-level-min" xml:"recommend-mastery-level-min,attr"`
	RecommendMasteryLevelMax     int8 `bns:"recommend-mastery-level-max;min:-128;max:127;default:0" json:"recommend-mastery-level-max" xml:"recommend-mastery-level-max,attr"`
}

// 指定表名
func (SimpleField) TableName() string {
	return "SimpleFieldData.xml"
}

// 指定版本
func (SimpleField) TableVersion() string {
	return "0.61"
}


// SimpleFieldRequiredPrecedingQuestCheck 枚举类型定义
type SimpleFieldRequiredPrecedingQuestCheck string

const (
	SimpleFieldRequiredPrecedingQuestCheck_AND SimpleFieldRequiredPrecedingQuestCheck = "and"
	SimpleFieldRequiredPrecedingQuestCheck_OR SimpleFieldRequiredPrecedingQuestCheck = "or"
)

func (t *SimpleFieldRequiredPrecedingQuestCheck) UnmarshalText(text []byte) error {
	*t = SimpleFieldRequiredPrecedingQuestCheck(string(text))
	return nil
}

