package game

import (
	"bnszs-data/models"
)

// AutoCombatSkill 模型
type AutoCombatSkill struct {
	models.Record
	ParentSkillId    int32 `bns:"parent-skill-id;key:true;required:true;min:-2147483647" json:"parent-skill-id" xml:"parent-skill-id,attr"`
	VariationId      int8 `bns:"variation-id;key:true;required:true;min:-128;max:127" json:"variation-id" xml:"variation-id,attr"`
	Name             string `bns:"name;max:70" json:"name" xml:"name,attr"`
	Priority         int8 `bns:"priority;max:255;default:0" json:"priority" xml:"priority,attr"`
	CastCondition    []string `bns:"cast-condition;repeat:2;max:0" json:"cast-condition" xml:"cast-condition,attr"`
	CastConditionOp  AutoCombatSkillCastConditionOp `bns:"cast-condition-op;max:0;default:or" json:"cast-condition-op" xml:"cast-condition-op,attr"`
}

// 指定表名
func (AutoCombatSkill) TableName() string {
	return "AutoCombatSkillData.xml"
}

// 指定版本
func (AutoCombatSkill) TableVersion() string {
	return "0.2"
}


// AutoCombatSkillCastConditionOp 枚举类型定义
type AutoCombatSkillCastConditionOp string

const (
	AutoCombatSkillCastConditionOp_OR AutoCombatSkillCastConditionOp = "or"
	AutoCombatSkillCastConditionOp_AND AutoCombatSkillCastConditionOp = "and"
)

func (t *AutoCombatSkillCastConditionOp) UnmarshalText(text []byte) error {
	*t = AutoCombatSkillCastConditionOp(string(text))
	return nil
}

