package game

import (
	"bnszs-data/models"
)

// Linkmoveanim 模型
type Linkmoveanim struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	PoseType            LinkmoveanimPoseType `bns:"pose-type;max:0" json:"pose-type" xml:"pose-type,attr"`
	DieAnim             string `bns:"die-anim;max:80" json:"die-anim" xml:"die-anim,attr"`
	DeadAbnomalIdle     LinkmoveanimDeadAbnomalIdle `bns:"dead-abnomal-idle;max:0" json:"dead-abnomal-idle" xml:"dead-abnomal-idle,attr"`
	ExhaustionAnim      string `bns:"exhaustion-anim;max:80" json:"exhaustion-anim" xml:"exhaustion-anim,attr"`
	UpperIdle           string `bns:"upper-idle;max:60" json:"upper-idle" xml:"upper-idle,attr"`
	LowerIdle           string `bns:"lower-idle;max:60" json:"lower-idle" xml:"lower-idle,attr"`
	UpperWalkFront      string `bns:"upper-walk-front;max:60" json:"upper-walk-front" xml:"upper-walk-front,attr"`
	LowerWalkFront      string `bns:"lower-walk-front;max:60" json:"lower-walk-front" xml:"lower-walk-front,attr"`
	UpperWalkBack       string `bns:"upper-walk-back;max:60" json:"upper-walk-back" xml:"upper-walk-back,attr"`
	LowerWalkBack       string `bns:"lower-walk-back;max:60" json:"lower-walk-back" xml:"lower-walk-back,attr"`
	UpperWalkLeft       string `bns:"upper-walk-left;max:60" json:"upper-walk-left" xml:"upper-walk-left,attr"`
	LowerWalkLeft       string `bns:"lower-walk-left;max:60" json:"lower-walk-left" xml:"lower-walk-left,attr"`
	UpperWalkRight      string `bns:"upper-walk-right;max:60" json:"upper-walk-right" xml:"upper-walk-right,attr"`
	LowerWalkRight      string `bns:"lower-walk-right;max:60" json:"lower-walk-right" xml:"lower-walk-right,attr"`
	UpperWalkLeftback   string `bns:"upper-walk-leftback;max:60" json:"upper-walk-leftback" xml:"upper-walk-leftback,attr"`
	LowerWalkLeftback   string `bns:"lower-walk-leftback;max:60" json:"lower-walk-leftback" xml:"lower-walk-leftback,attr"`
	UpperWalkRightback  string `bns:"upper-walk-rightback;max:60" json:"upper-walk-rightback" xml:"upper-walk-rightback,attr"`
	LowerWalkRightback  string `bns:"lower-walk-rightback;max:60" json:"lower-walk-rightback" xml:"lower-walk-rightback,attr"`
	UpperRunFront       string `bns:"upper-run-front;max:60" json:"upper-run-front" xml:"upper-run-front,attr"`
	LowerRunFront       string `bns:"lower-run-front;max:60" json:"lower-run-front" xml:"lower-run-front,attr"`
	UpperRunBack        string `bns:"upper-run-back;max:60" json:"upper-run-back" xml:"upper-run-back,attr"`
	LowerRunBack        string `bns:"lower-run-back;max:60" json:"lower-run-back" xml:"lower-run-back,attr"`
	UpperRunLeft        string `bns:"upper-run-left;max:60" json:"upper-run-left" xml:"upper-run-left,attr"`
	LowerRunLeft        string `bns:"lower-run-left;max:60" json:"lower-run-left" xml:"lower-run-left,attr"`
	UpperRunRight       string `bns:"upper-run-right;max:60" json:"upper-run-right" xml:"upper-run-right,attr"`
	LowerRunRight       string `bns:"lower-run-right;max:60" json:"lower-run-right" xml:"lower-run-right,attr"`
	UpperRunLeftback    string `bns:"upper-run-leftback;max:60" json:"upper-run-leftback" xml:"upper-run-leftback,attr"`
	LowerRunLeftback    string `bns:"lower-run-leftback;max:60" json:"lower-run-leftback" xml:"lower-run-leftback,attr"`
	UpperRunRightback   string `bns:"upper-run-rightback;max:60" json:"upper-run-rightback" xml:"upper-run-rightback,attr"`
	LowerRunRightback   string `bns:"lower-run-rightback;max:60" json:"lower-run-rightback" xml:"lower-run-rightback,attr"`
	UpperJumpFront      string `bns:"upper-jump-front;max:60" json:"upper-jump-front" xml:"upper-jump-front,attr"`
	LowerJumpFront      string `bns:"lower-jump-front;max:60" json:"lower-jump-front" xml:"lower-jump-front,attr"`
	UpperJumpLeft       string `bns:"upper-jump-left;max:60" json:"upper-jump-left" xml:"upper-jump-left,attr"`
	LowerJumpLeft       string `bns:"lower-jump-left;max:60" json:"lower-jump-left" xml:"lower-jump-left,attr"`
	UpperJumpRight      string `bns:"upper-jump-right;max:60" json:"upper-jump-right" xml:"upper-jump-right,attr"`
	LowerJumpRight      string `bns:"lower-jump-right;max:60" json:"lower-jump-right" xml:"lower-jump-right,attr"`
	UpperTurnLeft       string `bns:"upper-turn-left;max:60" json:"upper-turn-left" xml:"upper-turn-left,attr"`
	LowerTurnLeft       string `bns:"lower-turn-left;max:60" json:"lower-turn-left" xml:"lower-turn-left,attr"`
	UpperTurnRight      string `bns:"upper-turn-right;max:60" json:"upper-turn-right" xml:"upper-turn-right,attr"`
	LowerTurnRight      string `bns:"lower-turn-right;max:60" json:"lower-turn-right" xml:"lower-turn-right,attr"`
	UpperJtoi           string `bns:"upper-jtoi;max:60" json:"upper-jtoi" xml:"upper-jtoi,attr"`
	LowerJtoi           string `bns:"lower-jtoi;max:60" json:"lower-jtoi" xml:"lower-jtoi,attr"`
	UpperJtomfront      string `bns:"upper-jtomfront;max:60" json:"upper-jtomfront" xml:"upper-jtomfront,attr"`
	LowerJtomfront      string `bns:"lower-jtomfront;max:60" json:"lower-jtomfront" xml:"lower-jtomfront,attr"`
	UpperJtomleft       string `bns:"upper-jtomleft;max:60" json:"upper-jtomleft" xml:"upper-jtomleft,attr"`
	LowerJtomleft       string `bns:"lower-jtomleft;max:60" json:"lower-jtomleft" xml:"lower-jtomleft,attr"`
	UpperJtomright      string `bns:"upper-jtomright;max:60" json:"upper-jtomright" xml:"upper-jtomright,attr"`
	LowerJtomright      string `bns:"lower-jtomright;max:60" json:"lower-jtomright" xml:"lower-jtomright,attr"`
	UpperJtomback       string `bns:"upper-jtomback;max:60" json:"upper-jtomback" xml:"upper-jtomback,attr"`
	LowerJtomback       string `bns:"lower-jtomback;max:60" json:"lower-jtomback" xml:"lower-jtomback,attr"`
	UpperMtojfront      string `bns:"upper-mtojfront;max:60" json:"upper-mtojfront" xml:"upper-mtojfront,attr"`
	LowerMtojfront      string `bns:"lower-mtojfront;max:60" json:"lower-mtojfront" xml:"lower-mtojfront,attr"`
	UpperMtojleft       string `bns:"upper-mtojleft;max:60" json:"upper-mtojleft" xml:"upper-mtojleft,attr"`
	LowerMtojleft       string `bns:"lower-mtojleft;max:60" json:"lower-mtojleft" xml:"lower-mtojleft,attr"`
	UpperMtojright      string `bns:"upper-mtojright;max:60" json:"upper-mtojright" xml:"upper-mtojright,attr"`
	LowerMtojright      string `bns:"lower-mtojright;max:60" json:"lower-mtojright" xml:"lower-mtojright,attr"`
	UpperMtoi           string `bns:"upper-mtoi;max:60" json:"upper-mtoi" xml:"upper-mtoi,attr"`
	LowerMtoi           string `bns:"lower-mtoi;max:60" json:"lower-mtoi" xml:"lower-mtoi,attr"`
	UpperLtor           string `bns:"upper-ltor;max:60" json:"upper-ltor" xml:"upper-ltor,attr"`
	LowerLtor           string `bns:"lower-ltor;max:60" json:"lower-ltor" xml:"lower-ltor,attr"`
	UpperRtol           string `bns:"upper-rtol;max:60" json:"upper-rtol" xml:"upper-rtol,attr"`
	LowerRtol           string `bns:"lower-rtol;max:60" json:"lower-rtol" xml:"lower-rtol,attr"`
}

// 指定表名
func (Linkmoveanim) TableName() string {
	return "LinkmoveanimData.xml"
}

// 指定版本
func (Linkmoveanim) TableVersion() string {
	return "0.2"
}


// LinkmoveanimPoseType 枚举类型定义
type LinkmoveanimPoseType string

const (
	LinkmoveanimPoseType_STANDING LinkmoveanimPoseType = "standing"
	LinkmoveanimPoseType_DEAD LinkmoveanimPoseType = "dead"
	LinkmoveanimPoseType_DEAD_BACK LinkmoveanimPoseType = "dead-back"
	LinkmoveanimPoseType_DEAD_FRONT LinkmoveanimPoseType = "dead-front"
	LinkmoveanimPoseType_STAGGER LinkmoveanimPoseType = "stagger"
	LinkmoveanimPoseType_DOWN LinkmoveanimPoseType = "down"
	LinkmoveanimPoseType_FRONT_DOWN LinkmoveanimPoseType = "front_down"
	LinkmoveanimPoseType_AIR LinkmoveanimPoseType = "air"
	LinkmoveanimPoseType_AIR_BACK LinkmoveanimPoseType = "air-back"
	LinkmoveanimPoseType_KNEEL LinkmoveanimPoseType = "kneel"
	LinkmoveanimPoseType_BURROW LinkmoveanimPoseType = "burrow"
	LinkmoveanimPoseType_PICKING LinkmoveanimPoseType = "picking"
	LinkmoveanimPoseType_MOUNT_LINKER LinkmoveanimPoseType = "mount-linker"
	LinkmoveanimPoseType_MOUNT_LINKEE LinkmoveanimPoseType = "mount-linkee"
	LinkmoveanimPoseType_CATCH LinkmoveanimPoseType = "catch"
	LinkmoveanimPoseType_CATCHED LinkmoveanimPoseType = "catched"
	LinkmoveanimPoseType_CATCH_NONEHUMAN LinkmoveanimPoseType = "catch-nonehuman"
	LinkmoveanimPoseType_CATCHED_NONEHUMAN LinkmoveanimPoseType = "catched-nonehuman"
	LinkmoveanimPoseType_CATCH_FRIEND LinkmoveanimPoseType = "catch-friend"
	LinkmoveanimPoseType_CATCHED_FRIEND LinkmoveanimPoseType = "catched-friend"
	LinkmoveanimPoseType_HARDWALL LinkmoveanimPoseType = "hardwall"
	LinkmoveanimPoseType_IRONFOTESS LinkmoveanimPoseType = "ironfotess"
	LinkmoveanimPoseType_SIT LinkmoveanimPoseType = "sit"
	LinkmoveanimPoseType_BOMB_KNEEL LinkmoveanimPoseType = "bomb-kneel"
	LinkmoveanimPoseType_INHALATION_CATCH_SWORD LinkmoveanimPoseType = "inhalation-catch-sword"
	LinkmoveanimPoseType_INHALATION_CATCH_NONEHUMAN_SWORD LinkmoveanimPoseType = "inhalation-catch-nonehuman-sword"
)

func (t *LinkmoveanimPoseType) UnmarshalText(text []byte) error {
	*t = LinkmoveanimPoseType(string(text))
	return nil
}


// LinkmoveanimDeadAbnomalIdle 枚举类型定义
type LinkmoveanimDeadAbnomalIdle string

const (
	LinkmoveanimDeadAbnomalIdle_NORMAL LinkmoveanimDeadAbnomalIdle = "normal"
	LinkmoveanimDeadAbnomalIdle_DEAD LinkmoveanimDeadAbnomalIdle = "dead"
	LinkmoveanimDeadAbnomalIdle_DEAD_HIDE LinkmoveanimDeadAbnomalIdle = "dead-hide"
	LinkmoveanimDeadAbnomalIdle_DEAD_BACK LinkmoveanimDeadAbnomalIdle = "dead-back"
	LinkmoveanimDeadAbnomalIdle_DEAD_FRONT LinkmoveanimDeadAbnomalIdle = "dead-front"
	LinkmoveanimDeadAbnomalIdle_DEAD_SWIM_AREA LinkmoveanimDeadAbnomalIdle = "dead-swim-area"
	LinkmoveanimDeadAbnomalIdle_EXHAUSTION LinkmoveanimDeadAbnomalIdle = "exhaustion"
	LinkmoveanimDeadAbnomalIdle_MOUNT_LINKER LinkmoveanimDeadAbnomalIdle = "mount-linker"
	LinkmoveanimDeadAbnomalIdle_MOUNT_LINKEE LinkmoveanimDeadAbnomalIdle = "mount-linkee"
	LinkmoveanimDeadAbnomalIdle_INHALATION_LINKER LinkmoveanimDeadAbnomalIdle = "inhalation_linker"
	LinkmoveanimDeadAbnomalIdle_INHALATION_LINKEE LinkmoveanimDeadAbnomalIdle = "inhalation_linkee"
	LinkmoveanimDeadAbnomalIdle_STUN LinkmoveanimDeadAbnomalIdle = "stun"
	LinkmoveanimDeadAbnomalIdle_STAGGER LinkmoveanimDeadAbnomalIdle = "stagger"
	LinkmoveanimDeadAbnomalIdle_DOWN LinkmoveanimDeadAbnomalIdle = "down"
	LinkmoveanimDeadAbnomalIdle_BLOCK LinkmoveanimDeadAbnomalIdle = "block"
	LinkmoveanimDeadAbnomalIdle_AIR LinkmoveanimDeadAbnomalIdle = "air"
	LinkmoveanimDeadAbnomalIdle_AIR2 LinkmoveanimDeadAbnomalIdle = "air2"
	LinkmoveanimDeadAbnomalIdle_AIR3 LinkmoveanimDeadAbnomalIdle = "air3"
	LinkmoveanimDeadAbnomalIdle_KNEEL LinkmoveanimDeadAbnomalIdle = "kneel"
	LinkmoveanimDeadAbnomalIdle_MAGNETIC LinkmoveanimDeadAbnomalIdle = "magnetic"
	LinkmoveanimDeadAbnomalIdle_STIFF LinkmoveanimDeadAbnomalIdle = "stiff"
	LinkmoveanimDeadAbnomalIdle_FRONT_DOWN LinkmoveanimDeadAbnomalIdle = "front_down"
	LinkmoveanimDeadAbnomalIdle_BLOCK2 LinkmoveanimDeadAbnomalIdle = "block2"
	LinkmoveanimDeadAbnomalIdle_FLEE LinkmoveanimDeadAbnomalIdle = "flee"
	LinkmoveanimDeadAbnomalIdle_KNOCKBACK_STAND LinkmoveanimDeadAbnomalIdle = "knockback-stand"
	LinkmoveanimDeadAbnomalIdle_KNOCKBACK_KNEEL LinkmoveanimDeadAbnomalIdle = "knockback-kneel"
	LinkmoveanimDeadAbnomalIdle_KNOCKBACK_FRONTDOWN LinkmoveanimDeadAbnomalIdle = "knockback-frontdown"
	LinkmoveanimDeadAbnomalIdle_KNOCKBACK_DOWN LinkmoveanimDeadAbnomalIdle = "knockback-down"
	LinkmoveanimDeadAbnomalIdle_PICKING LinkmoveanimDeadAbnomalIdle = "picking"
	LinkmoveanimDeadAbnomalIdle_FAST_FREEZING LinkmoveanimDeadAbnomalIdle = "fast-freezing"
	LinkmoveanimDeadAbnomalIdle_IMPREGNABILITY LinkmoveanimDeadAbnomalIdle = "impregnability"
	LinkmoveanimDeadAbnomalIdle_HIDE LinkmoveanimDeadAbnomalIdle = "hide"
	LinkmoveanimDeadAbnomalIdle_BURROW LinkmoveanimDeadAbnomalIdle = "burrow"
	LinkmoveanimDeadAbnomalIdle_RESTORATION LinkmoveanimDeadAbnomalIdle = "restoration"
	LinkmoveanimDeadAbnomalIdle_BLOCK3 LinkmoveanimDeadAbnomalIdle = "block3"
	LinkmoveanimDeadAbnomalIdle_LANDING_SHOCK LinkmoveanimDeadAbnomalIdle = "landing-shock"
	LinkmoveanimDeadAbnomalIdle_CATCH LinkmoveanimDeadAbnomalIdle = "catch"
	LinkmoveanimDeadAbnomalIdle_CATCHED LinkmoveanimDeadAbnomalIdle = "catched"
	LinkmoveanimDeadAbnomalIdle_CATCH_NONE_HUMAN LinkmoveanimDeadAbnomalIdle = "catch-none-human"
	LinkmoveanimDeadAbnomalIdle_CATCHED_NONE_HUMAN LinkmoveanimDeadAbnomalIdle = "catched-none-human"
	LinkmoveanimDeadAbnomalIdle_CATCH_FRIEND LinkmoveanimDeadAbnomalIdle = "catch-friend"
	LinkmoveanimDeadAbnomalIdle_CATCHED_FRIEND LinkmoveanimDeadAbnomalIdle = "catched-friend"
	LinkmoveanimDeadAbnomalIdle_CATCH_INHALATION LinkmoveanimDeadAbnomalIdle = "catch-inhalation"
	LinkmoveanimDeadAbnomalIdle_CATCHED_INHALATION LinkmoveanimDeadAbnomalIdle = "catched-inhalation"
	LinkmoveanimDeadAbnomalIdle_NPC_BLOCK LinkmoveanimDeadAbnomalIdle = "npc-block"
	LinkmoveanimDeadAbnomalIdle_SIT_DOWN LinkmoveanimDeadAbnomalIdle = "sit-down"
	LinkmoveanimDeadAbnomalIdle_SILVER_WEP LinkmoveanimDeadAbnomalIdle = "silver-wep"
	LinkmoveanimDeadAbnomalIdle_IRONFOTESS LinkmoveanimDeadAbnomalIdle = "ironfotess"
	LinkmoveanimDeadAbnomalIdle_PRESENTATION_LINKE LinkmoveanimDeadAbnomalIdle = "presentation-linke"
	LinkmoveanimDeadAbnomalIdle_SPIDER_WEB LinkmoveanimDeadAbnomalIdle = "spider-web"
	LinkmoveanimDeadAbnomalIdle_STATE_SOCIAL LinkmoveanimDeadAbnomalIdle = "state-social"
	LinkmoveanimDeadAbnomalIdle_BLOCK4 LinkmoveanimDeadAbnomalIdle = "block4"
	LinkmoveanimDeadAbnomalIdle_DEAD_DUEL LinkmoveanimDeadAbnomalIdle = "dead-duel"
)

func (t *LinkmoveanimDeadAbnomalIdle) UnmarshalText(text []byte) error {
	*t = LinkmoveanimDeadAbnomalIdle(string(text))
	return nil
}

