package game

import (
	"bnszs-data/models"
)

// Race2AttributesInfo 模型
type Race2AttributesInfo struct {
	models.Record
	MainTypeRace2       Race2AttributesInfoMainTypeRace2 `bns:"main-type-race2;key:true;required:true;max:0" json:"main-type-race2" xml:"main-type-race2,attr"`
	MainTypeAttributes  Race2AttributesInfoMainTypeAttributes `bns:"main-type-attributes;key:true;required:true;max:0" json:"main-type-attributes" xml:"main-type-attributes,attr"`
	MainTypeName        string `bns:"main-type-name;required:true;max:0" json:"main-type-name" xml:"main-type-name,attr"`
	MainTypeIcon        string `bns:"main-type-icon;required:true;max:256" json:"main-type-icon" xml:"main-type-icon,attr"`
	AttackType          Race2AttributesInfoAttackType `bns:"attack-type;required:true;max:0" json:"attack-type" xml:"attack-type,attr"`
	AttackTypeName      string `bns:"attack-type-name;required:true;max:0" json:"attack-type-name" xml:"attack-type-name,attr"`
	AttackTypeIcon      string `bns:"attack-type-icon;required:true;max:256" json:"attack-type-icon" xml:"attack-type-icon,attr"`
	DefendType          Race2AttributesInfoDefendType `bns:"defend-type;required:true;max:0" json:"defend-type" xml:"defend-type,attr"`
	DefendTypeName      string `bns:"defend-type-name;required:true;max:0" json:"defend-type-name" xml:"defend-type-name,attr"`
	DefendTypeIcon      string `bns:"defend-type-icon;required:true;max:256" json:"defend-type-icon" xml:"defend-type-icon,attr"`
}

// 指定表名
func (Race2AttributesInfo) TableName() string {
	return "Race2AttributesInfoData.xml"
}

// 指定版本
func (Race2AttributesInfo) TableVersion() string {
	return "1.1"
}


// Race2AttributesInfoMainTypeRace2 枚举类型定义
type Race2AttributesInfoMainTypeRace2 string

const (
	Race2AttributesInfoMainTypeRace2_NONE Race2AttributesInfoMainTypeRace2 = "none"
	Race2AttributesInfoMainTypeRace2_RACE1 Race2AttributesInfoMainTypeRace2 = "race1"
	Race2AttributesInfoMainTypeRace2_RACE2 Race2AttributesInfoMainTypeRace2 = "race2"
	Race2AttributesInfoMainTypeRace2_RACE3 Race2AttributesInfoMainTypeRace2 = "race3"
	Race2AttributesInfoMainTypeRace2_RACE4 Race2AttributesInfoMainTypeRace2 = "race4"
	Race2AttributesInfoMainTypeRace2_RACE5 Race2AttributesInfoMainTypeRace2 = "race5"
	Race2AttributesInfoMainTypeRace2_RACE6 Race2AttributesInfoMainTypeRace2 = "race6"
	Race2AttributesInfoMainTypeRace2_RACE7 Race2AttributesInfoMainTypeRace2 = "race7"
)

func (t *Race2AttributesInfoMainTypeRace2) UnmarshalText(text []byte) error {
	*t = Race2AttributesInfoMainTypeRace2(string(text))
	return nil
}


// Race2AttributesInfoMainTypeAttributes 枚举类型定义
type Race2AttributesInfoMainTypeAttributes string

const (
	Race2AttributesInfoMainTypeAttributes_NONE Race2AttributesInfoMainTypeAttributes = "none"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE1 Race2AttributesInfoMainTypeAttributes = "attribute1"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE2 Race2AttributesInfoMainTypeAttributes = "attribute2"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE3 Race2AttributesInfoMainTypeAttributes = "attribute3"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE4 Race2AttributesInfoMainTypeAttributes = "attribute4"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE5 Race2AttributesInfoMainTypeAttributes = "attribute5"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE6 Race2AttributesInfoMainTypeAttributes = "attribute6"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE7 Race2AttributesInfoMainTypeAttributes = "attribute7"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE8 Race2AttributesInfoMainTypeAttributes = "attribute8"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE9 Race2AttributesInfoMainTypeAttributes = "attribute9"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE10 Race2AttributesInfoMainTypeAttributes = "attribute10"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE11 Race2AttributesInfoMainTypeAttributes = "attribute11"
	Race2AttributesInfoMainTypeAttributes_ATTRIBUTE12 Race2AttributesInfoMainTypeAttributes = "attribute12"
)

func (t *Race2AttributesInfoMainTypeAttributes) UnmarshalText(text []byte) error {
	*t = Race2AttributesInfoMainTypeAttributes(string(text))
	return nil
}


// Race2AttributesInfoAttackType 枚举类型定义
type Race2AttributesInfoAttackType string

const (
	Race2AttributesInfoAttackType_NONE Race2AttributesInfoAttackType = "none"
	Race2AttributesInfoAttackType_ATTACK_POWER_EQUIP_MIN_AND_MAX Race2AttributesInfoAttackType = "attack-power-equip-min-and-max"
	Race2AttributesInfoAttackType_DEFEND_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "defend-power-equip-value"
	Race2AttributesInfoAttackType_DEFEND_RESIST_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "defend-resist-power-equip-value"
	Race2AttributesInfoAttackType_ATTACK_HIT_BASE_PERCENT Race2AttributesInfoAttackType = "attack-hit-base-percent"
	Race2AttributesInfoAttackType_ATTACK_HIT_VALUE Race2AttributesInfoAttackType = "attack-hit-value"
	Race2AttributesInfoAttackType_ATTACK_CRITICAL_BASE_PERCENT Race2AttributesInfoAttackType = "attack-critical-base-percent"
	Race2AttributesInfoAttackType_ATTACK_CRITICAL_VALUE Race2AttributesInfoAttackType = "attack-critical-value"
	Race2AttributesInfoAttackType_DEFEND_CRITICAL_BASE_PERCENT Race2AttributesInfoAttackType = "defend-critical-base-percent"
	Race2AttributesInfoAttackType_DEFEND_CRITICAL_VALUE Race2AttributesInfoAttackType = "defend-critical-value"
	Race2AttributesInfoAttackType_DEFEND_DODGE_BASE_PERCENT Race2AttributesInfoAttackType = "defend-dodge-base-percent"
	Race2AttributesInfoAttackType_DEFEND_DODGE_VALUE Race2AttributesInfoAttackType = "defend-dodge-value"
	Race2AttributesInfoAttackType_DEFEND_PARRY_BASE_PERCENT Race2AttributesInfoAttackType = "defend-parry-base-percent"
	Race2AttributesInfoAttackType_DEFEND_PARRY_VALUE Race2AttributesInfoAttackType = "defend-parry-value"
	Race2AttributesInfoAttackType_ATTACK_STIFF_DURATION_BASE_PERCENT Race2AttributesInfoAttackType = "attack-stiff-duration-base-percent"
	Race2AttributesInfoAttackType_ATTACK_STIFF_DURATION_VALUE Race2AttributesInfoAttackType = "attack-stiff-duration-value"
	Race2AttributesInfoAttackType_DEFEND_STIFF_DURATION_BASE_PERCENT Race2AttributesInfoAttackType = "defend-stiff-duration-base-percent"
	Race2AttributesInfoAttackType_DEFEND_STIFF_DURATION_VALUE Race2AttributesInfoAttackType = "defend-stiff-duration-value"
	Race2AttributesInfoAttackType_CAST_DURATION_BASE_PERCENT Race2AttributesInfoAttackType = "cast-duration-base-percent"
	Race2AttributesInfoAttackType_CAST_DURATION_VALUE Race2AttributesInfoAttackType = "cast-duration-value"
	Race2AttributesInfoAttackType_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT Race2AttributesInfoAttackType = "defend-physical-damage-reduce-percent"
	Race2AttributesInfoAttackType_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT Race2AttributesInfoAttackType = "defend-force-damage-reduce-percent"
	Race2AttributesInfoAttackType_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTACK_DAMAGE_MODIFY_DIFF Race2AttributesInfoAttackType = "attack-damage-modify-diff"
	Race2AttributesInfoAttackType_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "defend-damage-modify-percent"
	Race2AttributesInfoAttackType_DEFEND_DAMAGE_MODIFY_DIFF Race2AttributesInfoAttackType = "defend-damage-modify-diff"
	Race2AttributesInfoAttackType_MAX_HP Race2AttributesInfoAttackType = "max-hp"
	Race2AttributesInfoAttackType_HP_REGEN Race2AttributesInfoAttackType = "hp-regen"
	Race2AttributesInfoAttackType_HP_REGEN_COMBAT Race2AttributesInfoAttackType = "hp-regen-combat"
	Race2AttributesInfoAttackType_ATTACK_PIERCE_VALUE Race2AttributesInfoAttackType = "attack-pierce-value"
	Race2AttributesInfoAttackType_ATTACK_CONCENTRATE_VALUE Race2AttributesInfoAttackType = "attack-concentrate-value"
	Race2AttributesInfoAttackType_DEFEND_PERFECT_PARRY_REDUCE_PERCENT Race2AttributesInfoAttackType = "defend-perfect-parry-reduce-percent"
	Race2AttributesInfoAttackType_DEFEND_COUNTER_REDUCE_PERCENT Race2AttributesInfoAttackType = "defend-counter-reduce-percent"
	Race2AttributesInfoAttackType_ATTACK_CRITICAL_DAMAGE_PERCENT Race2AttributesInfoAttackType = "attack-critical-damage-percent"
	Race2AttributesInfoAttackType_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX Race2AttributesInfoAttackType = "pve-boss-level-npc-attack-power-equip-min-and-max"
	Race2AttributesInfoAttackType_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "pve-boss-level-npc-defend-power-equip-value"
	Race2AttributesInfoAttackType_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX Race2AttributesInfoAttackType = "pvp-attack-power-equip-min-and-max"
	Race2AttributesInfoAttackType_PVP_DEFEND_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "pvp-defend-power-equip-value"
	Race2AttributesInfoAttackType_ATTACK_CRITICAL_DAMAGE_VALUE Race2AttributesInfoAttackType = "attack-critical-damage-value"
	Race2AttributesInfoAttackType_MAX_GUARD_GAUGE Race2AttributesInfoAttackType = "max-guard-gauge"
	Race2AttributesInfoAttackType_ATTACK_ATTRIBUTE_VALUE Race2AttributesInfoAttackType = "attack-attribute-value"
	Race2AttributesInfoAttackType_R_ATTACK_STIFF_DURATION_EQUIP_VALUE Race2AttributesInfoAttackType = "r-attack-stiff-duration-equip-value"
	Race2AttributesInfoAttackType_R_DEFEND_STIFF_DURATION_EQUIP_VALUE Race2AttributesInfoAttackType = "r-defend-stiff-duration-equip-value"
	Race2AttributesInfoAttackType_R_AOE_DEFEND_POWER_VALUE_EQUIP Race2AttributesInfoAttackType = "r-aoe-defend-power-value-equip"
	Race2AttributesInfoAttackType_R_HEAL_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "r-heal-power-equip-value"
	Race2AttributesInfoAttackType_R_DEFEND_STRENGTH_EQUIP_VALUE Race2AttributesInfoAttackType = "r-defend-strength-equip-value"
	Race2AttributesInfoAttackType_R_ATTACK_PRECISE_EQUIP_VALUE Race2AttributesInfoAttackType = "r-attack-precise-equip-value"
	Race2AttributesInfoAttackType_R_ATTACK_AOE_PIERCE_VALUE_EQUIP Race2AttributesInfoAttackType = "r-attack-aoe-pierce-value-equip"
	Race2AttributesInfoAttackType_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE Race2AttributesInfoAttackType = "r-attack-abnormal-hit-equip-value"
	Race2AttributesInfoAttackType_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE Race2AttributesInfoAttackType = "r-defend-abnormal-dodge-equip-value"
	Race2AttributesInfoAttackType_R_SUPPORT_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "r-support-power-equip-value"
	Race2AttributesInfoAttackType_R_HYPERMOVE_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "r-hypermove-power-equip-value"
	Race2AttributesInfoAttackType_ATTACK_ATTRIBUTE_BASE_PERCENT Race2AttributesInfoAttackType = "attack-attribute-base-percent"
	Race2AttributesInfoAttackType_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT Race2AttributesInfoAttackType = "defend-difficulty-type-damage-reduce-percent"
	Race2AttributesInfoAttackType_ATTACK_ATTRIBUTE_VALUE_EQUIP Race2AttributesInfoAttackType = "attack-attribute-value-equip"
	Race2AttributesInfoAttackType_ABNORMAL_ATTACK_POWER_VALUE_EQUIP Race2AttributesInfoAttackType = "abnormal-attack-power-value-equip"
	Race2AttributesInfoAttackType_ABNORMAL_DEFEND_POWER_VALUE Race2AttributesInfoAttackType = "abnormal-defend-power-value"
	Race2AttributesInfoAttackType_HEAL_POWER_VALUE Race2AttributesInfoAttackType = "heal-power-value"
	Race2AttributesInfoAttackType_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP Race2AttributesInfoAttackType = "attack-critical-damage-value-equip"
	Race2AttributesInfoAttackType_ATTACK_PIERCE_BASE_PERCENT Race2AttributesInfoAttackType = "attack-pierce-base-percent"
	Race2AttributesInfoAttackType_ABNORMAL_ATTACK_BASE_PERCENT Race2AttributesInfoAttackType = "abnormal-attack-base-percent"
	Race2AttributesInfoAttackType_ABNORMAL_ATTACK_POWER_VALUE Race2AttributesInfoAttackType = "abnormal-attack-power-value"
	Race2AttributesInfoAttackType_ABNORMAL_DEFEND_BASE_PERCENT Race2AttributesInfoAttackType = "abnormal-defend-base-percent"
	Race2AttributesInfoAttackType_HEAL_POWER_BASE_PERCENT Race2AttributesInfoAttackType = "heal-power-base-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-1-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-2-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-3-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-4-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-5-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-6-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-7-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-1-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-2-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-3-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-4-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-5-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-6-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "race-type-7-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-1-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-2-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-3-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-4-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-5-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-6-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-7-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-8-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-9-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-10-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-11-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-12-attack-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-1-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-2-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-3-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-4-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-5-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-6-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-7-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-8-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-9-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-10-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-11-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoAttackType = "attribute-type-12-defend-damage-modify-percent"
	Race2AttributesInfoAttackType_DEFEND_CRITICAL_DAMAGE_VALUE Race2AttributesInfoAttackType = "defend-critical-damage-value"
	Race2AttributesInfoAttackType_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP Race2AttributesInfoAttackType = "defend-critical-damage-value-equip"
	Race2AttributesInfoAttackType_ATTACK_PARRY_PIERCE_PERCENT Race2AttributesInfoAttackType = "attack-parry-pierce-percent"
	Race2AttributesInfoAttackType_DEFEND_CRITICAL_DAMAGE_PERCENT Race2AttributesInfoAttackType = "defend-critical-damage-percent"
	Race2AttributesInfoAttackType_JOB_ABILITY_1 Race2AttributesInfoAttackType = "job-ability-1"
	Race2AttributesInfoAttackType_JOB_ABILITY_2 Race2AttributesInfoAttackType = "job-ability-2"
	Race2AttributesInfoAttackType_HEAL_POWER_DIFF Race2AttributesInfoAttackType = "heal-power-diff"
	Race2AttributesInfoAttackType_AOE_DEFEND_BASE_PERCENT Race2AttributesInfoAttackType = "aoe-defend-base-percent"
	Race2AttributesInfoAttackType_AOE_DEFEND_POWER_VALUE Race2AttributesInfoAttackType = "aoe-defend-power-value"
	Race2AttributesInfoAttackType_HATE_POWER_EQUIP_VALUE Race2AttributesInfoAttackType = "hate-power-equip-value"
	Race2AttributesInfoAttackType_ADDITIONAL_EXP_DIFF_BY_KILL Race2AttributesInfoAttackType = "additional-exp-diff-by-kill"
	Race2AttributesInfoAttackType_ADDITIONAL_EXP_PERCENT_BY_KILL Race2AttributesInfoAttackType = "additional-exp-percent-by-kill"
	Race2AttributesInfoAttackType_ATTACK_ABNORMAL_HIT_EQUIP_VALUE Race2AttributesInfoAttackType = "attack-abnormal-hit-equip-value"
	Race2AttributesInfoAttackType_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE Race2AttributesInfoAttackType = "defend-abnormal-resistance-equip-value"
)

func (t *Race2AttributesInfoAttackType) UnmarshalText(text []byte) error {
	*t = Race2AttributesInfoAttackType(string(text))
	return nil
}


// Race2AttributesInfoDefendType 枚举类型定义
type Race2AttributesInfoDefendType string

const (
	Race2AttributesInfoDefendType_NONE Race2AttributesInfoDefendType = "none"
	Race2AttributesInfoDefendType_ATTACK_POWER_EQUIP_MIN_AND_MAX Race2AttributesInfoDefendType = "attack-power-equip-min-and-max"
	Race2AttributesInfoDefendType_DEFEND_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "defend-power-equip-value"
	Race2AttributesInfoDefendType_DEFEND_RESIST_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "defend-resist-power-equip-value"
	Race2AttributesInfoDefendType_ATTACK_HIT_BASE_PERCENT Race2AttributesInfoDefendType = "attack-hit-base-percent"
	Race2AttributesInfoDefendType_ATTACK_HIT_VALUE Race2AttributesInfoDefendType = "attack-hit-value"
	Race2AttributesInfoDefendType_ATTACK_CRITICAL_BASE_PERCENT Race2AttributesInfoDefendType = "attack-critical-base-percent"
	Race2AttributesInfoDefendType_ATTACK_CRITICAL_VALUE Race2AttributesInfoDefendType = "attack-critical-value"
	Race2AttributesInfoDefendType_DEFEND_CRITICAL_BASE_PERCENT Race2AttributesInfoDefendType = "defend-critical-base-percent"
	Race2AttributesInfoDefendType_DEFEND_CRITICAL_VALUE Race2AttributesInfoDefendType = "defend-critical-value"
	Race2AttributesInfoDefendType_DEFEND_DODGE_BASE_PERCENT Race2AttributesInfoDefendType = "defend-dodge-base-percent"
	Race2AttributesInfoDefendType_DEFEND_DODGE_VALUE Race2AttributesInfoDefendType = "defend-dodge-value"
	Race2AttributesInfoDefendType_DEFEND_PARRY_BASE_PERCENT Race2AttributesInfoDefendType = "defend-parry-base-percent"
	Race2AttributesInfoDefendType_DEFEND_PARRY_VALUE Race2AttributesInfoDefendType = "defend-parry-value"
	Race2AttributesInfoDefendType_ATTACK_STIFF_DURATION_BASE_PERCENT Race2AttributesInfoDefendType = "attack-stiff-duration-base-percent"
	Race2AttributesInfoDefendType_ATTACK_STIFF_DURATION_VALUE Race2AttributesInfoDefendType = "attack-stiff-duration-value"
	Race2AttributesInfoDefendType_DEFEND_STIFF_DURATION_BASE_PERCENT Race2AttributesInfoDefendType = "defend-stiff-duration-base-percent"
	Race2AttributesInfoDefendType_DEFEND_STIFF_DURATION_VALUE Race2AttributesInfoDefendType = "defend-stiff-duration-value"
	Race2AttributesInfoDefendType_CAST_DURATION_BASE_PERCENT Race2AttributesInfoDefendType = "cast-duration-base-percent"
	Race2AttributesInfoDefendType_CAST_DURATION_VALUE Race2AttributesInfoDefendType = "cast-duration-value"
	Race2AttributesInfoDefendType_DEFEND_PHYSICAL_DAMAGE_REDUCE_PERCENT Race2AttributesInfoDefendType = "defend-physical-damage-reduce-percent"
	Race2AttributesInfoDefendType_DEFEND_FORCE_DAMAGE_REDUCE_PERCENT Race2AttributesInfoDefendType = "defend-force-damage-reduce-percent"
	Race2AttributesInfoDefendType_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTACK_DAMAGE_MODIFY_DIFF Race2AttributesInfoDefendType = "attack-damage-modify-diff"
	Race2AttributesInfoDefendType_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "defend-damage-modify-percent"
	Race2AttributesInfoDefendType_DEFEND_DAMAGE_MODIFY_DIFF Race2AttributesInfoDefendType = "defend-damage-modify-diff"
	Race2AttributesInfoDefendType_MAX_HP Race2AttributesInfoDefendType = "max-hp"
	Race2AttributesInfoDefendType_HP_REGEN Race2AttributesInfoDefendType = "hp-regen"
	Race2AttributesInfoDefendType_HP_REGEN_COMBAT Race2AttributesInfoDefendType = "hp-regen-combat"
	Race2AttributesInfoDefendType_ATTACK_PIERCE_VALUE Race2AttributesInfoDefendType = "attack-pierce-value"
	Race2AttributesInfoDefendType_ATTACK_CONCENTRATE_VALUE Race2AttributesInfoDefendType = "attack-concentrate-value"
	Race2AttributesInfoDefendType_DEFEND_PERFECT_PARRY_REDUCE_PERCENT Race2AttributesInfoDefendType = "defend-perfect-parry-reduce-percent"
	Race2AttributesInfoDefendType_DEFEND_COUNTER_REDUCE_PERCENT Race2AttributesInfoDefendType = "defend-counter-reduce-percent"
	Race2AttributesInfoDefendType_ATTACK_CRITICAL_DAMAGE_PERCENT Race2AttributesInfoDefendType = "attack-critical-damage-percent"
	Race2AttributesInfoDefendType_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_EQUIP_MIN_AND_MAX Race2AttributesInfoDefendType = "pve-boss-level-npc-attack-power-equip-min-and-max"
	Race2AttributesInfoDefendType_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "pve-boss-level-npc-defend-power-equip-value"
	Race2AttributesInfoDefendType_PVP_ATTACK_POWER_EQUIP_MIN_AND_MAX Race2AttributesInfoDefendType = "pvp-attack-power-equip-min-and-max"
	Race2AttributesInfoDefendType_PVP_DEFEND_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "pvp-defend-power-equip-value"
	Race2AttributesInfoDefendType_ATTACK_CRITICAL_DAMAGE_VALUE Race2AttributesInfoDefendType = "attack-critical-damage-value"
	Race2AttributesInfoDefendType_MAX_GUARD_GAUGE Race2AttributesInfoDefendType = "max-guard-gauge"
	Race2AttributesInfoDefendType_ATTACK_ATTRIBUTE_VALUE Race2AttributesInfoDefendType = "attack-attribute-value"
	Race2AttributesInfoDefendType_R_ATTACK_STIFF_DURATION_EQUIP_VALUE Race2AttributesInfoDefendType = "r-attack-stiff-duration-equip-value"
	Race2AttributesInfoDefendType_R_DEFEND_STIFF_DURATION_EQUIP_VALUE Race2AttributesInfoDefendType = "r-defend-stiff-duration-equip-value"
	Race2AttributesInfoDefendType_R_AOE_DEFEND_POWER_VALUE_EQUIP Race2AttributesInfoDefendType = "r-aoe-defend-power-value-equip"
	Race2AttributesInfoDefendType_R_HEAL_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "r-heal-power-equip-value"
	Race2AttributesInfoDefendType_R_DEFEND_STRENGTH_EQUIP_VALUE Race2AttributesInfoDefendType = "r-defend-strength-equip-value"
	Race2AttributesInfoDefendType_R_ATTACK_PRECISE_EQUIP_VALUE Race2AttributesInfoDefendType = "r-attack-precise-equip-value"
	Race2AttributesInfoDefendType_R_ATTACK_AOE_PIERCE_VALUE_EQUIP Race2AttributesInfoDefendType = "r-attack-aoe-pierce-value-equip"
	Race2AttributesInfoDefendType_R_ATTACK_ABNORMAL_HIT_EQUIP_VALUE Race2AttributesInfoDefendType = "r-attack-abnormal-hit-equip-value"
	Race2AttributesInfoDefendType_R_DEFEND_ABNORMAL_DODGE_EQUIP_VALUE Race2AttributesInfoDefendType = "r-defend-abnormal-dodge-equip-value"
	Race2AttributesInfoDefendType_R_SUPPORT_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "r-support-power-equip-value"
	Race2AttributesInfoDefendType_R_HYPERMOVE_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "r-hypermove-power-equip-value"
	Race2AttributesInfoDefendType_ATTACK_ATTRIBUTE_BASE_PERCENT Race2AttributesInfoDefendType = "attack-attribute-base-percent"
	Race2AttributesInfoDefendType_DEFEND_DIFFICULTY_TYPE_DAMAGE_REDUCE_PERCENT Race2AttributesInfoDefendType = "defend-difficulty-type-damage-reduce-percent"
	Race2AttributesInfoDefendType_ATTACK_ATTRIBUTE_VALUE_EQUIP Race2AttributesInfoDefendType = "attack-attribute-value-equip"
	Race2AttributesInfoDefendType_ABNORMAL_ATTACK_POWER_VALUE_EQUIP Race2AttributesInfoDefendType = "abnormal-attack-power-value-equip"
	Race2AttributesInfoDefendType_ABNORMAL_DEFEND_POWER_VALUE Race2AttributesInfoDefendType = "abnormal-defend-power-value"
	Race2AttributesInfoDefendType_HEAL_POWER_VALUE Race2AttributesInfoDefendType = "heal-power-value"
	Race2AttributesInfoDefendType_ATTACK_CRITICAL_DAMAGE_VALUE_EQUIP Race2AttributesInfoDefendType = "attack-critical-damage-value-equip"
	Race2AttributesInfoDefendType_ATTACK_PIERCE_BASE_PERCENT Race2AttributesInfoDefendType = "attack-pierce-base-percent"
	Race2AttributesInfoDefendType_ABNORMAL_ATTACK_BASE_PERCENT Race2AttributesInfoDefendType = "abnormal-attack-base-percent"
	Race2AttributesInfoDefendType_ABNORMAL_ATTACK_POWER_VALUE Race2AttributesInfoDefendType = "abnormal-attack-power-value"
	Race2AttributesInfoDefendType_ABNORMAL_DEFEND_BASE_PERCENT Race2AttributesInfoDefendType = "abnormal-defend-base-percent"
	Race2AttributesInfoDefendType_HEAL_POWER_BASE_PERCENT Race2AttributesInfoDefendType = "heal-power-base-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-1-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-2-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-3-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-4-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-5-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-6-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-7-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-1-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-2-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-3-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-4-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-5-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-6-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "race-type-7-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-1-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-2-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-3-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-4-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-5-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-6-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-7-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-8-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-9-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-10-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-11-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-12-attack-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-1-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-2-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-3-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-4-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-5-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-6-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-7-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-8-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-9-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-10-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-11-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT Race2AttributesInfoDefendType = "attribute-type-12-defend-damage-modify-percent"
	Race2AttributesInfoDefendType_DEFEND_CRITICAL_DAMAGE_VALUE Race2AttributesInfoDefendType = "defend-critical-damage-value"
	Race2AttributesInfoDefendType_DEFEND_CRITICAL_DAMAGE_VALUE_EQUIP Race2AttributesInfoDefendType = "defend-critical-damage-value-equip"
	Race2AttributesInfoDefendType_ATTACK_PARRY_PIERCE_PERCENT Race2AttributesInfoDefendType = "attack-parry-pierce-percent"
	Race2AttributesInfoDefendType_DEFEND_CRITICAL_DAMAGE_PERCENT Race2AttributesInfoDefendType = "defend-critical-damage-percent"
	Race2AttributesInfoDefendType_JOB_ABILITY_1 Race2AttributesInfoDefendType = "job-ability-1"
	Race2AttributesInfoDefendType_JOB_ABILITY_2 Race2AttributesInfoDefendType = "job-ability-2"
	Race2AttributesInfoDefendType_HEAL_POWER_DIFF Race2AttributesInfoDefendType = "heal-power-diff"
	Race2AttributesInfoDefendType_AOE_DEFEND_BASE_PERCENT Race2AttributesInfoDefendType = "aoe-defend-base-percent"
	Race2AttributesInfoDefendType_AOE_DEFEND_POWER_VALUE Race2AttributesInfoDefendType = "aoe-defend-power-value"
	Race2AttributesInfoDefendType_HATE_POWER_EQUIP_VALUE Race2AttributesInfoDefendType = "hate-power-equip-value"
	Race2AttributesInfoDefendType_ADDITIONAL_EXP_DIFF_BY_KILL Race2AttributesInfoDefendType = "additional-exp-diff-by-kill"
	Race2AttributesInfoDefendType_ADDITIONAL_EXP_PERCENT_BY_KILL Race2AttributesInfoDefendType = "additional-exp-percent-by-kill"
	Race2AttributesInfoDefendType_ATTACK_ABNORMAL_HIT_EQUIP_VALUE Race2AttributesInfoDefendType = "attack-abnormal-hit-equip-value"
	Race2AttributesInfoDefendType_DEFEND_ABNORMAL_RESISTANCE_EQUIP_VALUE Race2AttributesInfoDefendType = "defend-abnormal-resistance-equip-value"
)

func (t *Race2AttributesInfoDefendType) UnmarshalText(text []byte) error {
	*t = Race2AttributesInfoDefendType(string(text))
	return nil
}

