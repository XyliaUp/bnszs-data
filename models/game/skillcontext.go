package game

import (
	"bnszs-data/models"
)

// Skillcontext 模型
type Skillcontext struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Playerstance        models.StanceSeq `bns:"playerstance;key:true;required:true;max:0" json:"playerstance" xml:"playerstance,attr"`
	Playerstate         SkillcontextPlayerstate `bns:"playerstate;key:true;required:true;max:0" json:"playerstate" xml:"playerstate,attr"`
	Playerlinking       SkillcontextPlayerlinking `bns:"playerlinking;key:true;required:true;max:0" json:"playerlinking" xml:"playerlinking,attr"`
	Playerlinkstage     SkillcontextPlayerlinkstage `bns:"playerlinkstage;key:true;required:true;max:0" json:"playerlinkstage" xml:"playerlinkstage,attr"`
	Enemydistance       SkillcontextEnemydistance `bns:"enemydistance;key:true;required:true;max:0" json:"enemydistance" xml:"enemydistance,attr"`
	Enemystate          SkillcontextEnemystate `bns:"enemystate;key:true;required:true;max:0" json:"enemystate" xml:"enemystate,attr"`
	ContextUseDefault   bool `bns:"context-use-default;required:true;max:0" json:"context-use-default" xml:"context-use-default,attr"`
	Context             []int32 `bns:"context;repeat:2;min:-2147483647;default:0" json:"context" xml:"context,attr"`
	SkillbarUseDefault  bool `bns:"skillbar-use-default;required:true;max:0" json:"skillbar-use-default" xml:"skillbar-use-default,attr"`
	SkillbarStance      []int32 `bns:"skillbar-stance;repeat:3;min:-2147483647;default:0" json:"skillbar-stance" xml:"skillbar-stance,attr"`
	Skillbar            []int32 `bns:"skillbar;repeat:12;min:-2147483647;default:0" json:"skillbar" xml:"skillbar,attr"`
	ContextFallback     []int32 `bns:"context-fallback;repeat:2;min:-2147483647;default:0" json:"context-fallback" xml:"context-fallback,attr"`
	CmdKeyUp            int32 `bns:"cmd-key-up;min:-2147483647;default:0" json:"cmd-key-up" xml:"cmd-key-up,attr"`
	CmdKeyDown          int32 `bns:"cmd-key-down;min:-2147483647;default:0" json:"cmd-key-down" xml:"cmd-key-down,attr"`
	CmdKeyLeft          int32 `bns:"cmd-key-left;min:-2147483647;default:0" json:"cmd-key-left" xml:"cmd-key-left,attr"`
	CmdKeyRight         int32 `bns:"cmd-key-right;min:-2147483647;default:0" json:"cmd-key-right" xml:"cmd-key-right,attr"`
}

// 指定表名
func (Skillcontext) TableName() string {
	return "SkillcontextData.xml"
}

// 指定版本
func (Skillcontext) TableVersion() string {
	return "1.13"
}


// SkillcontextPlayerstate 枚举类型定义
type SkillcontextPlayerstate string

const (
	SkillcontextPlayerstate_NONE SkillcontextPlayerstate = "none"
	SkillcontextPlayerstate_IMPREGNABILITY SkillcontextPlayerstate = "impregnability"
	SkillcontextPlayerstate_SUMMONED SkillcontextPlayerstate = "summoned"
	SkillcontextPlayerstate_DEADBODY SkillcontextPlayerstate = "deadbody"
	SkillcontextPlayerstate_SPRINT SkillcontextPlayerstate = "sprint"
	SkillcontextPlayerstate_SPRINT_JUMP SkillcontextPlayerstate = "sprint_jump"
	SkillcontextPlayerstate_DRIFT SkillcontextPlayerstate = "drift"
	SkillcontextPlayerstate_GLIDE SkillcontextPlayerstate = "glide"
	SkillcontextPlayerstate_DIVING SkillcontextPlayerstate = "diving"
	SkillcontextPlayerstate_SWIM SkillcontextPlayerstate = "swim"
	SkillcontextPlayerstate_DEATH SkillcontextPlayerstate = "death"
	SkillcontextPlayerstate_BURROW SkillcontextPlayerstate = "burrow"
	SkillcontextPlayerstate_LINKED SkillcontextPlayerstate = "linked"
	SkillcontextPlayerstate_FALLING SkillcontextPlayerstate = "falling"
	SkillcontextPlayerstate_DOWN SkillcontextPlayerstate = "down"
	SkillcontextPlayerstate_MIDAIR_3 SkillcontextPlayerstate = "midair_3"
	SkillcontextPlayerstate_MIDAIR_2 SkillcontextPlayerstate = "midair_2"
	SkillcontextPlayerstate_MIDAIR_1 SkillcontextPlayerstate = "midair_1"
	SkillcontextPlayerstate_KNEEL SkillcontextPlayerstate = "kneel"
	SkillcontextPlayerstate_STUN SkillcontextPlayerstate = "stun"
	SkillcontextPlayerstate_BACK_180 SkillcontextPlayerstate = "back_180"
	SkillcontextPlayerstate_RUPTURE SkillcontextPlayerstate = "rupture"
	SkillcontextPlayerstate_DEFENCE SkillcontextPlayerstate = "defence"
	SkillcontextPlayerstate_BLOCK_MOVE SkillcontextPlayerstate = "block_move"
	SkillcontextPlayerstate_WILDFIRE_2 SkillcontextPlayerstate = "wildfire_2"
)

func (t *SkillcontextPlayerstate) UnmarshalText(text []byte) error {
	*t = SkillcontextPlayerstate(string(text))
	return nil
}


// SkillcontextPlayerlinking 枚举类型定义
type SkillcontextPlayerlinking string

const (
	SkillcontextPlayerlinking_NONE SkillcontextPlayerlinking = "none"
	SkillcontextPlayerlinking_MOUNT SkillcontextPlayerlinking = "mount"
	SkillcontextPlayerlinking_INHALATION SkillcontextPlayerlinking = "inhalation"
	SkillcontextPlayerlinking_SLUGFEST SkillcontextPlayerlinking = "slugfest"
	SkillcontextPlayerlinking_CATCH SkillcontextPlayerlinking = "catch"
	SkillcontextPlayerlinking_CATCH_NONE_HUMAN SkillcontextPlayerlinking = "catch-none-human"
	SkillcontextPlayerlinking_CATCH_FRIEND SkillcontextPlayerlinking = "catch-friend"
	SkillcontextPlayerlinking_INHALATION_CATCH SkillcontextPlayerlinking = "inhalation-catch"
	SkillcontextPlayerlinking_RANGE_CATCH SkillcontextPlayerlinking = "range-catch"
)

func (t *SkillcontextPlayerlinking) UnmarshalText(text []byte) error {
	*t = SkillcontextPlayerlinking(string(text))
	return nil
}


// SkillcontextPlayerlinkstage 枚举类型定义
type SkillcontextPlayerlinkstage string

const (
	SkillcontextPlayerlinkstage_NONE SkillcontextPlayerlinkstage = "none"
	SkillcontextPlayerlinkstage_STAGE_1 SkillcontextPlayerlinkstage = "stage-1"
	SkillcontextPlayerlinkstage_STAGE_2 SkillcontextPlayerlinkstage = "stage-2"
)

func (t *SkillcontextPlayerlinkstage) UnmarshalText(text []byte) error {
	*t = SkillcontextPlayerlinkstage(string(text))
	return nil
}


// SkillcontextEnemydistance 枚举类型定义
type SkillcontextEnemydistance string

const (
	SkillcontextEnemydistance_NONE SkillcontextEnemydistance = "none"
	SkillcontextEnemydistance_1 SkillcontextEnemydistance = "1"
	SkillcontextEnemydistance_2 SkillcontextEnemydistance = "2"
	SkillcontextEnemydistance_3 SkillcontextEnemydistance = "3"
	SkillcontextEnemydistance_4 SkillcontextEnemydistance = "4"
	SkillcontextEnemydistance_5 SkillcontextEnemydistance = "5"
	SkillcontextEnemydistance_6 SkillcontextEnemydistance = "6"
	SkillcontextEnemydistance_7 SkillcontextEnemydistance = "7"
	SkillcontextEnemydistance_8 SkillcontextEnemydistance = "8"
	SkillcontextEnemydistance_9 SkillcontextEnemydistance = "9"
	SkillcontextEnemydistance_10 SkillcontextEnemydistance = "10"
)

func (t *SkillcontextEnemydistance) UnmarshalText(text []byte) error {
	*t = SkillcontextEnemydistance(string(text))
	return nil
}


// SkillcontextEnemystate 枚举类型定义
type SkillcontextEnemystate string

const (
	SkillcontextEnemystate_NONE SkillcontextEnemystate = "none"
	SkillcontextEnemystate_IMPREGNABILITY SkillcontextEnemystate = "impregnability"
	SkillcontextEnemystate_SUMMONED SkillcontextEnemystate = "summoned"
	SkillcontextEnemystate_DEADBODY SkillcontextEnemystate = "deadbody"
	SkillcontextEnemystate_SPRINT SkillcontextEnemystate = "sprint"
	SkillcontextEnemystate_SPRINT_JUMP SkillcontextEnemystate = "sprint_jump"
	SkillcontextEnemystate_DRIFT SkillcontextEnemystate = "drift"
	SkillcontextEnemystate_GLIDE SkillcontextEnemystate = "glide"
	SkillcontextEnemystate_DIVING SkillcontextEnemystate = "diving"
	SkillcontextEnemystate_SWIM SkillcontextEnemystate = "swim"
	SkillcontextEnemystate_DEATH SkillcontextEnemystate = "death"
	SkillcontextEnemystate_BURROW SkillcontextEnemystate = "burrow"
	SkillcontextEnemystate_LINKED SkillcontextEnemystate = "linked"
	SkillcontextEnemystate_FALLING SkillcontextEnemystate = "falling"
	SkillcontextEnemystate_DOWN SkillcontextEnemystate = "down"
	SkillcontextEnemystate_MIDAIR_3 SkillcontextEnemystate = "midair_3"
	SkillcontextEnemystate_MIDAIR_2 SkillcontextEnemystate = "midair_2"
	SkillcontextEnemystate_MIDAIR_1 SkillcontextEnemystate = "midair_1"
	SkillcontextEnemystate_KNEEL SkillcontextEnemystate = "kneel"
	SkillcontextEnemystate_STUN SkillcontextEnemystate = "stun"
	SkillcontextEnemystate_BACK_180 SkillcontextEnemystate = "back_180"
	SkillcontextEnemystate_RUPTURE SkillcontextEnemystate = "rupture"
	SkillcontextEnemystate_DEFENCE SkillcontextEnemystate = "defence"
	SkillcontextEnemystate_BLOCK_MOVE SkillcontextEnemystate = "block_move"
	SkillcontextEnemystate_WILDFIRE_2 SkillcontextEnemystate = "wildfire_2"
)

func (t *SkillcontextEnemystate) UnmarshalText(text []byte) error {
	*t = SkillcontextEnemystate(string(text))
	return nil
}

