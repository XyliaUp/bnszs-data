package game

import (
	"bnszs-data/models"
)

// WorldAccountCardCollection 模型
type WorldAccountCardCollection struct {
	models.Record
	Id                         int16 `bns:"id;key:true;required:true;min:1;max:1000" json:"id" xml:"id,attr"`
	Alias                      string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	CollectionName             string `bns:"collection-name;max:0" json:"collection-name" xml:"collection-name,attr"`
	CollectionSeason           int16 `bns:"collection-season;min:-32768;max:32767;default:0" json:"collection-season" xml:"collection-season,attr"`
	CollectionGrade            int8 `bns:"collection-grade;min:1;max:9;default:1" json:"collection-grade" xml:"collection-grade,attr"`
	CollectionCard             []string `bns:"collection-card;repeat:8;max:0" json:"collection-card" xml:"collection-card,attr"`
	CollectionCardCount        []int16 `bns:"collection-card-count;repeat:8;min:-32768;max:32767;default:0" json:"collection-card-count" xml:"collection-card-count,attr"`
	CollectionCardPoint        []int16 `bns:"collection-card-point;repeat:8;min:-32768;max:32767;default:0" json:"collection-card-point" xml:"collection-card-point,attr"`
	CollectionActivatePoint    int16 `bns:"collection-activate-point;required:true;min:1;max:32767" json:"collection-activate-point" xml:"collection-activate-point,attr"`
	AbilityActivatePointRange  []int16 `bns:"ability-activate-point-range;repeat:5;min:-32768;max:32767;default:0" json:"ability-activate-point-range" xml:"ability-activate-point-range,attr"`
	Ability                    WorldAccountCardCollectionAbility `bns:"ability;repeat:5;max:0;default:none" json:"ability" xml:"ability,attr"`
	AbilityBaseValue           []int32 `bns:"ability-base-value;repeat:5;max:1000000;default:0" json:"ability-base-value" xml:"ability-base-value,attr"`
	EffectActivatePointRange   []int16 `bns:"effect-activate-point-range;repeat:5;min:-32768;max:32767;default:0" json:"effect-activate-point-range" xml:"effect-activate-point-range,attr"`
	Effect                     []string `bns:"effect;repeat:5;max:0" json:"effect" xml:"effect,attr"`
	EffectDesc                 []string `bns:"effect-desc;repeat:5;max:128" json:"effect-desc" xml:"effect-desc,attr"`
	CompletionRewardItem       string `bns:"completion-reward-item;max:0" json:"completion-reward-item" xml:"completion-reward-item,attr"`
	CompletionRewardItemCount  int16 `bns:"completion-reward-item-count;min:-32768;max:32767;default:0" json:"completion-reward-item-count" xml:"completion-reward-item-count,attr"`
	StartTime                  string `bns:"start-time;max:0" json:"start-time" xml:"start-time,attr"`
	EndTime                    string `bns:"end-time;max:0" json:"end-time" xml:"end-time,attr"`
	CanNotUsed                 bool `bns:"can-not-used;max:0;default:n" json:"can-not-used" xml:"can-not-used,attr"`
	MainImage                  string `bns:"main-image;max:128" json:"main-image" xml:"main-image,attr"`
	CollectionType             WorldAccountCardCollectionCollectionType `bns:"collection-type;required:true;max:0" json:"collection-type" xml:"collection-type,attr"`
}

// 指定表名
func (WorldAccountCardCollection) TableName() string {
	return "WorldAccountCardCollectionData.xml"
}

// 指定版本
func (WorldAccountCardCollection) TableVersion() string {
	return "4.0"
}


// WorldAccountCardCollectionAbility 枚举类型定义
type WorldAccountCardCollectionAbility string

const (
	WorldAccountCardCollectionAbility_NONE WorldAccountCardCollectionAbility = "none"
	WorldAccountCardCollectionAbility_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountCardCollectionAbility = "attack-power-creature-min-max"
	WorldAccountCardCollectionAbility_PVE_BOSS_LEVEL_NPC_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountCardCollectionAbility = "pve-boss-level-npc-attack-power-creature-min-max"
	WorldAccountCardCollectionAbility_PVP_ATTACK_POWER_CREATURE_MIN_MAX WorldAccountCardCollectionAbility = "pvp-attack-power-creature-min-max"
	WorldAccountCardCollectionAbility_ATTACK_HIT_VALUE WorldAccountCardCollectionAbility = "attack-hit-value"
	WorldAccountCardCollectionAbility_ATTACK_CRITICAL_VALUE WorldAccountCardCollectionAbility = "attack-critical-value"
	WorldAccountCardCollectionAbility_ATTACK_CRITICAL_DAMAGE_VALUE WorldAccountCardCollectionAbility = "attack-critical-damage-value"
	WorldAccountCardCollectionAbility_ATTACK_ATTRIBUTE_VALUE WorldAccountCardCollectionAbility = "attack-attribute-value"
	WorldAccountCardCollectionAbility_ATTACK_PIERCE_VALUE WorldAccountCardCollectionAbility = "attack-pierce-value"
	WorldAccountCardCollectionAbility_ABNORMAL_ATTACK_POWER_VALUE WorldAccountCardCollectionAbility = "abnormal-attack-power-value"
	WorldAccountCardCollectionAbility_RACE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-1-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-2-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-3-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-4-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-5-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-6-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-7-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_1_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-1-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_2_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-2-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_3_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-3-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_4_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-4-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_5_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-5-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_6_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-6-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_7_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-7-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_8_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-8-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_9_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-9-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_10_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-10-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_11_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-11-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_12_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-12-attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_MAX_HP WorldAccountCardCollectionAbility = "max-hp"
	WorldAccountCardCollectionAbility_DEFEND_POWER_CREATURE_VALUE WorldAccountCardCollectionAbility = "defend-power-creature-value"
	WorldAccountCardCollectionAbility_PVE_BOSS_LEVEL_NPC_DEFEND_POWER_CREATURE_VALUE WorldAccountCardCollectionAbility = "pve-boss-level-npc-defend-power-creature-value"
	WorldAccountCardCollectionAbility_PVP_DEFEND_POWER_CREATURE_VALUE WorldAccountCardCollectionAbility = "pvp-defend-power-creature-value"
	WorldAccountCardCollectionAbility_DEFEND_DODGE_VALUE WorldAccountCardCollectionAbility = "defend-dodge-value"
	WorldAccountCardCollectionAbility_DEFEND_PARRY_VALUE WorldAccountCardCollectionAbility = "defend-parry-value"
	WorldAccountCardCollectionAbility_DEFEND_CRITICAL_VALUE WorldAccountCardCollectionAbility = "defend-critical-value"
	WorldAccountCardCollectionAbility_HP_REGEN WorldAccountCardCollectionAbility = "hp-regen"
	WorldAccountCardCollectionAbility_HEAL_POWER_VALUE WorldAccountCardCollectionAbility = "heal-power-value"
	WorldAccountCardCollectionAbility_ABNORMAL_DEFEND_POWER_VALUE WorldAccountCardCollectionAbility = "abnormal-defend-power-value"
	WorldAccountCardCollectionAbility_RACE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-1-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-2-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-3-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-4-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-5-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-6-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_RACE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "race-type-7-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_1_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-1-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_2_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-2-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_3_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-3-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_4_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-4-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_5_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-5-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_6_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-6-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_7_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-7-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_8_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-8-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_9_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-9-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_10_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-10-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_11_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-11-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTRIBUTE_TYPE_12_DEFEND_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attribute-type-12-defend-damage-modify-percent"
	WorldAccountCardCollectionAbility_R_ATTACK_STIFF_DURATION_VALUE WorldAccountCardCollectionAbility = "r-attack-stiff-duration-value"
	WorldAccountCardCollectionAbility_R_DEFEND_STIFF_DURATION_VALUE WorldAccountCardCollectionAbility = "r-defend-stiff-duration-value"
	WorldAccountCardCollectionAbility_R_ATTACK_CONCENTRATE_VALUE WorldAccountCardCollectionAbility = "r-attack-concentrate-value"
	WorldAccountCardCollectionAbility_R_AOE_DEFEND_POWER_VALUE WorldAccountCardCollectionAbility = "r-aoe-defend-power-value"
	WorldAccountCardCollectionAbility_R_DEFEND_STRENGTH_CREATURE_VALUE WorldAccountCardCollectionAbility = "r-defend-strength-creature-value"
	WorldAccountCardCollectionAbility_R_ATTACK_PRECISE_CREATURE_VALUE WorldAccountCardCollectionAbility = "r-attack-precise-creature-value"
	WorldAccountCardCollectionAbility_R_ATTACK_AOE_PIERCE_VALUE WorldAccountCardCollectionAbility = "r-attack-aoe-pierce-value"
	WorldAccountCardCollectionAbility_R_ATTACK_ABNORMAL_HIT_VALUE WorldAccountCardCollectionAbility = "r-attack-abnormal-hit-value"
	WorldAccountCardCollectionAbility_R_DEFEND_ABNORMAL_DODGE_VALUE WorldAccountCardCollectionAbility = "r-defend-abnormal-dodge-value"
	WorldAccountCardCollectionAbility_R_SUPPORT_POWER_VALUE WorldAccountCardCollectionAbility = "r-support-power-value"
	WorldAccountCardCollectionAbility_DEFEND_CRITICAL_DAMAGE_VALUE WorldAccountCardCollectionAbility = "defend-critical-damage-value"
	WorldAccountCardCollectionAbility_ATTACK_ATTRIBUTE_BASE_PERCENT WorldAccountCardCollectionAbility = "attack-attribute-base-percent"
	WorldAccountCardCollectionAbility_ATTACK_CRITICAL_DAMAGE_PERCENT WorldAccountCardCollectionAbility = "attack-critical-damage-percent"
	WorldAccountCardCollectionAbility_ATTACK_DAMAGE_MODIFY_PERCENT WorldAccountCardCollectionAbility = "attack-damage-modify-percent"
	WorldAccountCardCollectionAbility_ATTACK_CRITICAL_BASE_PERCENT WorldAccountCardCollectionAbility = "attack-critical-base-percent"
	WorldAccountCardCollectionAbility_ATTACK_ABNORMAL_HIT_VALUE WorldAccountCardCollectionAbility = "attack-abnormal-hit-value"
	WorldAccountCardCollectionAbility_DEFEND_ABNORMAL_RESISTANCE_VALUE WorldAccountCardCollectionAbility = "defend-abnormal-resistance-value"
)

func (t *WorldAccountCardCollectionAbility) UnmarshalText(text []byte) error {
	*t = WorldAccountCardCollectionAbility(string(text))
	return nil
}


// WorldAccountCardCollectionCollectionType 枚举类型定义
type WorldAccountCardCollectionCollectionType string

const (
	WorldAccountCardCollectionCollectionType_NONE WorldAccountCardCollectionCollectionType = "none"
	WorldAccountCardCollectionCollectionType_EVENT WorldAccountCardCollectionCollectionType = "event"
)

func (t *WorldAccountCardCollectionCollectionType) UnmarshalText(text []byte) error {
	*t = WorldAccountCardCollectionCollectionType(string(text))
	return nil
}

