package game

import (
	"bnszs-data/models"
)

// Glyph 模型
type Glyph struct {
	models.Record
	Id                  int16 `bns:"id;key:true;required:true;min:1;max:30000" json:"id" xml:"id,attr"`
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                string `bns:"name;max:0" json:"name" xml:"name,attr"`
	GlyphType           GlyphGlyphType `bns:"glyph-type;required:true;max:0" json:"glyph-type" xml:"glyph-type,attr"`
	Color               GlyphColor `bns:"color;required:true;max:0" json:"color" xml:"color,attr"`
	Grade               int8 `bns:"grade;required:true;min:1;max:9" json:"grade" xml:"grade,attr"`
	Icon                models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	IsRepresentative    bool `bns:"is-representative;max:0;default:n" json:"is-representative" xml:"is-representative,attr"`
	ConditionEvent      string `bns:"condition-event;max:0" json:"condition-event" xml:"condition-event,attr"`
	ConditionEventType  GlyphConditionEventType `bns:"condition-event-type;max:0;default:none" json:"condition-event-type" xml:"condition-event-type,attr"`
	ConditionEventMin   string `bns:"condition-event-min;max:0" json:"condition-event-min" xml:"condition-event-min,attr"`
	ConditionEventMax   string `bns:"condition-event-max;max:0" json:"condition-event-max" xml:"condition-event-max,attr"`
	FlavorText          string `bns:"flavor-text;max:0" json:"flavor-text" xml:"flavor-text,attr"`
	RewardTier          int8 `bns:"reward-tier;required:true;max:8" json:"reward-tier" xml:"reward-tier,attr"`
	Ability             GlyphAbility `bns:"ability;repeat:5;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityValue        []int32 `bns:"ability-value;repeat:5;max:1000000;default:0" json:"ability-value" xml:"ability-value,attr"`
	AbilityId           int16 `bns:"ability-id;max:30000;default:0" json:"ability-id" xml:"ability-id,attr"`
	DungeonCondition    string `bns:"dungeon-condition;max:0" json:"dungeon-condition" xml:"dungeon-condition,attr"`
	GroupId             int16 `bns:"group-id;max:10000;default:0" json:"group-id" xml:"group-id,attr"`
}

// 指定表名
func (Glyph) TableName() string {
	return "GlyphData.xml"
}

// 指定版本
func (Glyph) TableVersion() string {
	return "8.0"
}


// GlyphGlyphType 枚举类型定义
type GlyphGlyphType string

const (
	GlyphGlyphType_NONE GlyphGlyphType = "none"
	GlyphGlyphType_NORMAL GlyphGlyphType = "normal"
	GlyphGlyphType_SPECIAL GlyphGlyphType = "special"
	GlyphGlyphType_MATERIAL GlyphGlyphType = "material"
)

func (t *GlyphGlyphType) UnmarshalText(text []byte) error {
	*t = GlyphGlyphType(string(text))
	return nil
}


// GlyphColor 枚举类型定义
type GlyphColor string

const (
	GlyphColor_NONE GlyphColor = "none"
	GlyphColor_RED GlyphColor = "red"
	GlyphColor_YELLOW GlyphColor = "yellow"
	GlyphColor_BLUE GlyphColor = "blue"
)

func (t *GlyphColor) UnmarshalText(text []byte) error {
	*t = GlyphColor(string(text))
	return nil
}


// GlyphConditionEventType 枚举类型定义
type GlyphConditionEventType string

const (
	GlyphConditionEventType_ATTACK GlyphConditionEventType = "attack"
	GlyphConditionEventType_DEFENSE GlyphConditionEventType = "defense"
	GlyphConditionEventType_UTILITY GlyphConditionEventType = "utility"
	GlyphConditionEventType_SPECIAL GlyphConditionEventType = "special"
	GlyphConditionEventType_NONE GlyphConditionEventType = "none"
)

func (t *GlyphConditionEventType) UnmarshalText(text []byte) error {
	*t = GlyphConditionEventType(string(text))
	return nil
}


// GlyphAbility 枚举类型定义
type GlyphAbility string

const (
	GlyphAbility_NONE GlyphAbility = "none"
	GlyphAbility_ATTACK_POWER_CREATURE_MIN_MAX GlyphAbility = "attack-power-creature-min-max"
	GlyphAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX GlyphAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	GlyphAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX GlyphAbility = "pvp-attack-power-creature-min-max"
	GlyphAbility_ATTACK_HIT_VALUE GlyphAbility = "attack-hit-value"
	GlyphAbility_ATTACK_CRITICAL_VALUE GlyphAbility = "attack-critical-value"
	GlyphAbility_ATTACK_CRITICAL_DAMAGE_VALUE GlyphAbility = "attack-critical-damage-value"
	GlyphAbility_ATTACK_ATTRIBUTE_VALUE GlyphAbility = "attack-attribute-value"
	GlyphAbility_ATTACK_PIERCE_VALUE GlyphAbility = "attack-pierce-value"
	GlyphAbility_ABNORMAL_ATTACK_POWER_VALUE GlyphAbility = "abnormal-attack-power-value"
	GlyphAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-1-attack-damage-modify-percent"
	GlyphAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-2-attack-damage-modify-percent"
	GlyphAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-3-attack-damage-modify-percent"
	GlyphAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-4-attack-damage-modify-percent"
	GlyphAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-5-attack-damage-modify-percent"
	GlyphAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-6-attack-damage-modify-percent"
	GlyphAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-7-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-1-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-2-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-3-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-4-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-5-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-6-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-7-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-8-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-9-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-10-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-11-attack-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-12-attack-damage-modify-percent"
	GlyphAbility_MAX_HP GlyphAbility = "max-hp"
	GlyphAbility_DEFEND_POWER_CREATURE_VALUE GlyphAbility = "defend-power-creature-value"
	GlyphAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE GlyphAbility = "pve-boss-level-npc-defend-power-creature-value"
	GlyphAbility_PVP_DEFEND_POWER_CREATURE_VALUE GlyphAbility = "pvp-defend-power-creature-value"
	GlyphAbility_DEFEND_DODGE_VALUE GlyphAbility = "defend-dodge-value"
	GlyphAbility_DEFEND_PARRY_VALUE GlyphAbility = "defend-parry-value"
	GlyphAbility_DEFEND_CRITICAL_VALUE GlyphAbility = "defend-critical-value"
	GlyphAbility_HP_REGEN GlyphAbility = "hp-regen"
	GlyphAbility_HEAL_POWER_VALUE GlyphAbility = "heal-power-value"
	GlyphAbility_ABNORMAL_DEFEND_POWER_VALUE GlyphAbility = "abnormal-defend-power-value"
	GlyphAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-1-defend-damage-modify-percent"
	GlyphAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-2-defend-damage-modify-percent"
	GlyphAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-3-defend-damage-modify-percent"
	GlyphAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-4-defend-damage-modify-percent"
	GlyphAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-5-defend-damage-modify-percent"
	GlyphAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-6-defend-damage-modify-percent"
	GlyphAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "race-type-7-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-1-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-2-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-3-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-4-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-5-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-6-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-7-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-8-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-9-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-10-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-11-defend-damage-modify-percent"
	GlyphAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT GlyphAbility = "attribute-type-12-defend-damage-modify-percent"
	GlyphAbility_R_ATTACK_STIFF_DURATION_VALUE GlyphAbility = "r-attack-stiff-duration-value"
	GlyphAbility_R_DEFEND_STIFF_DURATION_VALUE GlyphAbility = "r-defend-stiff-duration-value"
	GlyphAbility_R_ATTACK_CONCENTRATE_VALUE GlyphAbility = "r-attack-concentrate-value"
	GlyphAbility_R_AOE_DEFEND_POWER_VALUE GlyphAbility = "r-aoe-defend-power-value"
	GlyphAbility_R_DEFEND_STRENGTH_CREATURE_VALUE GlyphAbility = "r-defend-strength-creature-value"
	GlyphAbility_R_ATTACK_PRECISE_CREATURE_VALUE GlyphAbility = "r-attack-precise-creature-value"
	GlyphAbility_R_ATTACK_AOE_PIERCE_VALUE GlyphAbility = "r-attack-aoe-pierce-value"
	GlyphAbility_R_ATTACK_ABNORMAL_HIT_VALUE GlyphAbility = "r-attack-abnormal-hit-value"
	GlyphAbility_R_DEFEND_ABNORMAL_DODGE_VALUE GlyphAbility = "r-defend-abnormal-dodge-value"
	GlyphAbility_R_SUPPORT_POWER_VALUE GlyphAbility = "r-support-power-value"
	GlyphAbility_DEFEND_CRITICAL_DAMAGE_VALUE GlyphAbility = "defend-critical-damage-value"
	GlyphAbility_ATTACK_ATTRIBUTE_BASE_PERCENT GlyphAbility = "attack-attribute-base-percent"
	GlyphAbility_ATTACK_CRITICAL_DAMAGE_PERCENT GlyphAbility = "attack-critical-damage-percent"
	GlyphAbility_ATTACK_DAMAGE_MODIFY_PERCENT GlyphAbility = "attack-damage-modify-percent"
	GlyphAbility_ATTACK_CRITICAL_BASE_PERCENT GlyphAbility = "attack-critical-base-percent"
	GlyphAbility_ATTACK_ABNORMAL_HIT_VALUE GlyphAbility = "attack-abnormal-hit-value"
	GlyphAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE GlyphAbility = "defend-abnormal-resistance-value"
)

func (t *GlyphAbility) UnmarshalText(text []byte) error {
	*t = GlyphAbility(string(text))
	return nil
}

