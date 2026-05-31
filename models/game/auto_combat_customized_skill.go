package game

import (
	"bnszs-data/models"
)

// AutoCombatCustomizedSkill 模型
type AutoCombatCustomizedSkill struct {
	models.Record
	ParentSkillId                    int32 `bns:"parent-skill-id;key:true;required:true;min:-2147483647" json:"parent-skill-id" xml:"parent-skill-id,attr"`
	VariationId                      int8 `bns:"variation-id;key:true;required:true;min:-128;max:127" json:"variation-id" xml:"variation-id,attr"`
	Name                             string `bns:"name;max:70" json:"name" xml:"name,attr"`
	SortId                           int8 `bns:"sort-id;max:255;default:0" json:"sort-id" xml:"sort-id,attr"`
	RecommendSettingSlotIndex        int8 `bns:"recommend-setting-slot-index;max:5;default:0" json:"recommend-setting-slot-index" xml:"recommend-setting-slot-index,attr"`
	RecommendSettingCastCondition    []string `bns:"recommend-setting-cast-condition;repeat:2;max:0" json:"recommend-setting-cast-condition" xml:"recommend-setting-cast-condition,attr"`
	RecommendSettingCastConditionOp  AutoCombatCustomizedSkillRecommendSettingCastConditionOp `bns:"recommend-setting-cast-condition-op;max:0;default:or" json:"recommend-setting-cast-condition-op" xml:"recommend-setting-cast-condition-op,attr"`
}

// 指定表名
func (AutoCombatCustomizedSkill) TableName() string {
	return "AutoCombatCustomizedSkillData.xml"
}

// 指定版本
func (AutoCombatCustomizedSkill) TableVersion() string {
	return "0.2"
}


// AutoCombatCustomizedSkillRecommendSettingCastConditionOp 枚举类型定义
type AutoCombatCustomizedSkillRecommendSettingCastConditionOp string

const (
	AutoCombatCustomizedSkillRecommendSettingCastConditionOp_OR AutoCombatCustomizedSkillRecommendSettingCastConditionOp = "or"
	AutoCombatCustomizedSkillRecommendSettingCastConditionOp_AND AutoCombatCustomizedSkillRecommendSettingCastConditionOp = "and"
)

func (t *AutoCombatCustomizedSkillRecommendSettingCastConditionOp) UnmarshalText(text []byte) error {
	*t = AutoCombatCustomizedSkillRecommendSettingCastConditionOp(string(text))
	return nil
}

