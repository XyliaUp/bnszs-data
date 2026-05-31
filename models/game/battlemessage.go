package game

import (
	"bnszs-data/models"
)

// Battlemessage 模型
type Battlemessage struct {
	models.Record
	ObjectType       BattlemessageObjectType `bns:"object-type;key:true;required:true;max:0" json:"object-type" xml:"object-type,attr"`
	SkillResultType  BattlemessageSkillResultType `bns:"skill-result-type;key:true;required:true;max:0" json:"skill-result-type" xml:"skill-result-type,attr"`
	EffectType       BattlemessageEffectType `bns:"effect-type;key:true;required:true;max:0" json:"effect-type" xml:"effect-type,attr"`
	GameMessage      string `bns:"game-message;max:0" json:"game-message" xml:"game-message,attr"`
}

// 指定表名
func (Battlemessage) TableName() string {
	return "BattlemessageData.xml"
}

// 指定版本
func (Battlemessage) TableVersion() string {
	return "0.3"
}


// BattlemessageObjectType 枚举类型定义
type BattlemessageObjectType string

const (
	BattlemessageObjectType_PLAYER_ATTACK BattlemessageObjectType = "player-attack"
	BattlemessageObjectType_PLAYER_ATTACKED BattlemessageObjectType = "player-attacked"
	BattlemessageObjectType_OTHER BattlemessageObjectType = "other"
	BattlemessageObjectType_NONE_CASTER BattlemessageObjectType = "none-caster"
)

func (t *BattlemessageObjectType) UnmarshalText(text []byte) error {
	*t = BattlemessageObjectType(string(text))
	return nil
}


// BattlemessageSkillResultType 枚举类型定义
type BattlemessageSkillResultType string

const (
	BattlemessageSkillResultType_HIT BattlemessageSkillResultType = "hit"
	BattlemessageSkillResultType_CRI BattlemessageSkillResultType = "cri"
	BattlemessageSkillResultType_PARRY BattlemessageSkillResultType = "parry"
	BattlemessageSkillResultType_PPARRY BattlemessageSkillResultType = "pparry"
	BattlemessageSkillResultType_COUNTER BattlemessageSkillResultType = "counter"
	BattlemessageSkillResultType_MISS BattlemessageSkillResultType = "miss"
	BattlemessageSkillResultType_DODGE BattlemessageSkillResultType = "dodge"
	BattlemessageSkillResultType_BOUNCE BattlemessageSkillResultType = "bounce"
	BattlemessageSkillResultType_NONE_SKILL BattlemessageSkillResultType = "none-skill"
)

func (t *BattlemessageSkillResultType) UnmarshalText(text []byte) error {
	*t = BattlemessageSkillResultType(string(text))
	return nil
}


// BattlemessageEffectType 枚举类型定义
type BattlemessageEffectType string

const (
	BattlemessageEffectType_NONE_EFFECT BattlemessageEffectType = "none-effect"
	BattlemessageEffectType_INSTANT_DAMAGE BattlemessageEffectType = "instant-damage"
	BattlemessageEffectType_ATTACH_DAMAGE BattlemessageEffectType = "attach-damage"
	BattlemessageEffectType_INTERVAL_DAMAGE BattlemessageEffectType = "interval-damage"
	BattlemessageEffectType_ATTACH_FAIL_DAMAGE BattlemessageEffectType = "attach-fail-damage"
	BattlemessageEffectType_DETACH_DAMAGE BattlemessageEffectType = "detach-damage"
	BattlemessageEffectType_WALL_DAMAGE BattlemessageEffectType = "wall-damage"
	BattlemessageEffectType_INSTANT_HP BattlemessageEffectType = "instant-hp"
	BattlemessageEffectType_INTERVAL_HP BattlemessageEffectType = "interval-hp"
	BattlemessageEffectType_INSTANT_SP BattlemessageEffectType = "instant-sp"
	BattlemessageEffectType_INTERVAL_SP BattlemessageEffectType = "interval-sp"
	BattlemessageEffectType_INSTANT_SP_DAMAGE BattlemessageEffectType = "instant-sp-damage"
	BattlemessageEffectType_INTERVAL_SP_DAMAGE BattlemessageEffectType = "interval-sp-damage"
	BattlemessageEffectType_INSTANT_HP_DRAIN BattlemessageEffectType = "instant-hp-drain"
	BattlemessageEffectType_INSTANT_SP_DRAIN BattlemessageEffectType = "instant-sp-drain"
	BattlemessageEffectType_INSTANT_HP_SP_DRAIN BattlemessageEffectType = "instant-hp-sp-drain"
	BattlemessageEffectType_ATTACH BattlemessageEffectType = "attach"
	BattlemessageEffectType_ATTACH_FAIL BattlemessageEffectType = "attach-fail"
	BattlemessageEffectType_INTERVAL BattlemessageEffectType = "interval"
	BattlemessageEffectType_DETACH BattlemessageEffectType = "detach"
	BattlemessageEffectType_EXHAUSTION BattlemessageEffectType = "exhaustion"
	BattlemessageEffectType_DEAD BattlemessageEffectType = "dead"
)

func (t *BattlemessageEffectType) UnmarshalText(text []byte) error {
	*t = BattlemessageEffectType(string(text))
	return nil
}

