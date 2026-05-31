package game

import (
	"bnszs-data/models"
)

// Skillsystematization 模型
type Skillsystematization struct {
	models.Record
	Id               int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias            string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Systematization  SkillsystematizationSystematization `bns:"systematization;required:true;max:0" json:"systematization" xml:"systematization,attr"`
	Name             string `bns:"name;max:70" json:"name" xml:"name,attr"`
	Name2            string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Description      string `bns:"description;max:0" json:"description" xml:"description,attr"`
	SortNo           int8 `bns:"sort-no;min:-128;max:127;default:0" json:"sort-no" xml:"sort-no,attr"`
	Group            string `bns:"group;max:0" json:"group" xml:"group,attr"`
	FilterGroup      string `bns:"filter-group;max:0" json:"filter-group" xml:"filter-group,attr"`
}

// 指定表名
func (Skillsystematization) TableName() string {
	return "SkillsystematizationData.xml"
}

// 指定版本
func (Skillsystematization) TableVersion() string {
	return "0.7"
}


// SkillsystematizationSystematization 枚举类型定义
type SkillsystematizationSystematization string

const (
	SkillsystematizationSystematization_NONE SkillsystematizationSystematization = "none"
	SkillsystematizationSystematization_KNEEL SkillsystematizationSystematization = "kneel"
	SkillsystematizationSystematization_STUN SkillsystematizationSystematization = "stun"
	SkillsystematizationSystematization_KNOCKBACK SkillsystematizationSystematization = "knockback"
	SkillsystematizationSystematization_DOWN SkillsystematizationSystematization = "down"
	SkillsystematizationSystematization_CATCH SkillsystematizationSystematization = "catch"
	SkillsystematizationSystematization_MOUNT SkillsystematizationSystematization = "mount"
	SkillsystematizationSystematization_INHALATION SkillsystematizationSystematization = "inhalation"
	SkillsystematizationSystematization_SPEEDDOWN SkillsystematizationSystematization = "speeddown"
	SkillsystematizationSystematization_MIDAIR SkillsystematizationSystematization = "midair"
	SkillsystematizationSystematization_FREEZING SkillsystematizationSystematization = "freezing"
	SkillsystematizationSystematization_STIFF SkillsystematizationSystematization = "stiff"
	SkillsystematizationSystematization_PULL SkillsystematizationSystematization = "pull"
	SkillsystematizationSystematization_INTERNAL_INJURY SkillsystematizationSystematization = "internal-injury"
	SkillsystematizationSystematization_FLASH SkillsystematizationSystematization = "flash"
	SkillsystematizationSystematization_BLOCK_MOVE SkillsystematizationSystematization = "block-move"
	SkillsystematizationSystematization_BLEEDING SkillsystematizationSystematization = "bleeding"
	SkillsystematizationSystematization_SWOON SkillsystematizationSystematization = "swoon"
	SkillsystematizationSystematization_IMMUNE_PROJECTILE SkillsystematizationSystematization = "immune-projectile"
	SkillsystematizationSystematization_IMMUNE_CC SkillsystematizationSystematization = "immune-CC"
	SkillsystematizationSystematization_IMMUNE_DAMAGE SkillsystematizationSystematization = "immune-damage"
	SkillsystematizationSystematization_PARTY_BUFF SkillsystematizationSystematization = "party-buff"
	SkillsystematizationSystematization_PARTY_PROTECT SkillsystematizationSystematization = "party-protect"
	SkillsystematizationSystematization_PERFECT_PARRY SkillsystematizationSystematization = "perfect-parry"
	SkillsystematizationSystematization_COUNTER SkillsystematizationSystematization = "counter"
	SkillsystematizationSystematization_BOUNCE SkillsystematizationSystematization = "bounce"
	SkillsystematizationSystematization_PROTECT SkillsystematizationSystematization = "protect"
	SkillsystematizationSystematization_SP_HEAL SkillsystematizationSystematization = "sp-heal"
	SkillsystematizationSystematization_HP_HEAL SkillsystematizationSystematization = "hp-heal"
	SkillsystematizationSystematization_ATTACKDEFENCE_BLOCK SkillsystematizationSystematization = "attackdefence-block"
	SkillsystematizationSystematization_DEFENCE_BLOCK SkillsystematizationSystematization = "defence-block"
	SkillsystematizationSystematization_DASH_BLOCK SkillsystematizationSystematization = "dash-block"
	SkillsystematizationSystematization_ESCAPE SkillsystematizationSystematization = "escape"
	SkillsystematizationSystematization_SPEEDUP SkillsystematizationSystematization = "speedup"
	SkillsystematizationSystematization_HYPER SkillsystematizationSystematization = "hyper"
	SkillsystematizationSystematization_TUMBLING SkillsystematizationSystematization = "tumbling"
	SkillsystematizationSystematization_DASH SkillsystematizationSystematization = "dash"
	SkillsystematizationSystematization_SOULMASK SkillsystematizationSystematization = "soulmask"
	SkillsystematizationSystematization_PROVOCATION SkillsystematizationSystematization = "provocation"
	SkillsystematizationSystematization_HATE SkillsystematizationSystematization = "hate"
	SkillsystematizationSystematization_PASSIVE SkillsystematizationSystematization = "passive"
	SkillsystematizationSystematization_SUMMONED SkillsystematizationSystematization = "summoned"
	SkillsystematizationSystematization_PROJECTILE SkillsystematizationSystematization = "projectile"
	SkillsystematizationSystematization_DEFENCE_PIERCE SkillsystematizationSystematization = "defence-pierce"
	SkillsystematizationSystematization_BOUNCE_PIERCE SkillsystematizationSystematization = "bounce-pierce"
	SkillsystematizationSystematization_DEFENSE_CRUSH SkillsystematizationSystematization = "defense-crush"
	SkillsystematizationSystematization_UNION SkillsystematizationSystematization = "union"
	SkillsystematizationSystematization_LINK SkillsystematizationSystematization = "link"
	SkillsystematizationSystematization_DEFENCE SkillsystematizationSystematization = "defence"
	SkillsystematizationSystematization_ATTACKDEFENCE SkillsystematizationSystematization = "attackdefence"
	SkillsystematizationSystematization_SINGLE_TARGET SkillsystematizationSystematization = "single-target"
	SkillsystematizationSystematization_AOE_TARGET SkillsystematizationSystematization = "aoe-target"
	SkillsystematizationSystematization_TEAM_BUFF SkillsystematizationSystematization = "team-buff"
	SkillsystematizationSystematization_TEAM_PROTECT SkillsystematizationSystematization = "team-protect"
)

func (t *SkillsystematizationSystematization) UnmarshalText(text []byte) error {
	*t = SkillsystematizationSystematization(string(text))
	return nil
}

