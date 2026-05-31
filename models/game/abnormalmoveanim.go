package game

import (
	"bnszs-data/models"
)

// Abnormalmoveanim 模型
type Abnormalmoveanim struct {
	models.Record
	IdleType            AbnormalmoveanimIdleType `bns:"idle-type;key:true;required:true;max:0" json:"idle-type" xml:"idle-type,attr"`
	PoseType            AbnormalmoveanimPoseType `bns:"pose-type;max:0;default:standing" json:"pose-type" xml:"pose-type,attr"`
	DieAnim             string `bns:"die-anim;max:256" json:"die-anim" xml:"die-anim,attr"`
	ExhaustionAnim      string `bns:"exhaustion-anim;max:256" json:"exhaustion-anim" xml:"exhaustion-anim,attr"`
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
func (Abnormalmoveanim) TableName() string {
	return "AbnormalmoveanimData.xml"
}

// 指定版本
func (Abnormalmoveanim) TableVersion() string {
	return "0.40"
}


// AbnormalmoveanimIdleType 枚举类型定义
type AbnormalmoveanimIdleType string

const (
	AbnormalmoveanimIdleType_NORMAL AbnormalmoveanimIdleType = "normal"
	AbnormalmoveanimIdleType_DEAD AbnormalmoveanimIdleType = "dead"
	AbnormalmoveanimIdleType_DEAD_HIDE AbnormalmoveanimIdleType = "dead-hide"
	AbnormalmoveanimIdleType_DEAD_BACK AbnormalmoveanimIdleType = "dead-back"
	AbnormalmoveanimIdleType_DEAD_FRONT AbnormalmoveanimIdleType = "dead-front"
	AbnormalmoveanimIdleType_DEAD_SWIM_AREA AbnormalmoveanimIdleType = "dead-swim-area"
	AbnormalmoveanimIdleType_EXHAUSTION AbnormalmoveanimIdleType = "exhaustion"
	AbnormalmoveanimIdleType_MOUNT_LINKER AbnormalmoveanimIdleType = "mount-linker"
	AbnormalmoveanimIdleType_MOUNT_LINKEE AbnormalmoveanimIdleType = "mount-linkee"
	AbnormalmoveanimIdleType_INHALATION_LINKER AbnormalmoveanimIdleType = "inhalation_linker"
	AbnormalmoveanimIdleType_INHALATION_LINKEE AbnormalmoveanimIdleType = "inhalation_linkee"
	AbnormalmoveanimIdleType_STUN AbnormalmoveanimIdleType = "stun"
	AbnormalmoveanimIdleType_STAGGER AbnormalmoveanimIdleType = "stagger"
	AbnormalmoveanimIdleType_DOWN AbnormalmoveanimIdleType = "down"
	AbnormalmoveanimIdleType_BLOCK AbnormalmoveanimIdleType = "block"
	AbnormalmoveanimIdleType_AIR AbnormalmoveanimIdleType = "air"
	AbnormalmoveanimIdleType_AIR2 AbnormalmoveanimIdleType = "air2"
	AbnormalmoveanimIdleType_AIR3 AbnormalmoveanimIdleType = "air3"
	AbnormalmoveanimIdleType_KNEEL AbnormalmoveanimIdleType = "kneel"
	AbnormalmoveanimIdleType_MAGNETIC AbnormalmoveanimIdleType = "magnetic"
	AbnormalmoveanimIdleType_STIFF AbnormalmoveanimIdleType = "stiff"
	AbnormalmoveanimIdleType_FRONT_DOWN AbnormalmoveanimIdleType = "front_down"
	AbnormalmoveanimIdleType_BLOCK2 AbnormalmoveanimIdleType = "block2"
	AbnormalmoveanimIdleType_FLEE AbnormalmoveanimIdleType = "flee"
	AbnormalmoveanimIdleType_KNOCKBACK_STAND AbnormalmoveanimIdleType = "knockback-stand"
	AbnormalmoveanimIdleType_KNOCKBACK_KNEEL AbnormalmoveanimIdleType = "knockback-kneel"
	AbnormalmoveanimIdleType_KNOCKBACK_FRONTDOWN AbnormalmoveanimIdleType = "knockback-frontdown"
	AbnormalmoveanimIdleType_KNOCKBACK_DOWN AbnormalmoveanimIdleType = "knockback-down"
	AbnormalmoveanimIdleType_PICKING AbnormalmoveanimIdleType = "picking"
	AbnormalmoveanimIdleType_FAST_FREEZING AbnormalmoveanimIdleType = "fast-freezing"
	AbnormalmoveanimIdleType_IMPREGNABILITY AbnormalmoveanimIdleType = "impregnability"
	AbnormalmoveanimIdleType_HIDE AbnormalmoveanimIdleType = "hide"
	AbnormalmoveanimIdleType_BURROW AbnormalmoveanimIdleType = "burrow"
	AbnormalmoveanimIdleType_RESTORATION AbnormalmoveanimIdleType = "restoration"
	AbnormalmoveanimIdleType_BLOCK3 AbnormalmoveanimIdleType = "block3"
	AbnormalmoveanimIdleType_LANDING_SHOCK AbnormalmoveanimIdleType = "landing-shock"
	AbnormalmoveanimIdleType_CATCH AbnormalmoveanimIdleType = "catch"
	AbnormalmoveanimIdleType_CATCHED AbnormalmoveanimIdleType = "catched"
	AbnormalmoveanimIdleType_CATCH_NONE_HUMAN AbnormalmoveanimIdleType = "catch-none-human"
	AbnormalmoveanimIdleType_CATCHED_NONE_HUMAN AbnormalmoveanimIdleType = "catched-none-human"
	AbnormalmoveanimIdleType_CATCH_FRIEND AbnormalmoveanimIdleType = "catch-friend"
	AbnormalmoveanimIdleType_CATCHED_FRIEND AbnormalmoveanimIdleType = "catched-friend"
	AbnormalmoveanimIdleType_CATCH_INHALATION AbnormalmoveanimIdleType = "catch-inhalation"
	AbnormalmoveanimIdleType_CATCHED_INHALATION AbnormalmoveanimIdleType = "catched-inhalation"
	AbnormalmoveanimIdleType_NPC_BLOCK AbnormalmoveanimIdleType = "npc-block"
	AbnormalmoveanimIdleType_SIT_DOWN AbnormalmoveanimIdleType = "sit-down"
	AbnormalmoveanimIdleType_SILVER_WEP AbnormalmoveanimIdleType = "silver-wep"
	AbnormalmoveanimIdleType_IRONFOTESS AbnormalmoveanimIdleType = "ironfotess"
	AbnormalmoveanimIdleType_PRESENTATION_LINKE AbnormalmoveanimIdleType = "presentation-linke"
	AbnormalmoveanimIdleType_SPIDER_WEB AbnormalmoveanimIdleType = "spider-web"
	AbnormalmoveanimIdleType_STATE_SOCIAL AbnormalmoveanimIdleType = "state-social"
	AbnormalmoveanimIdleType_BLOCK4 AbnormalmoveanimIdleType = "block4"
	AbnormalmoveanimIdleType_DEAD_DUEL AbnormalmoveanimIdleType = "dead-duel"
)

func (t *AbnormalmoveanimIdleType) UnmarshalText(text []byte) error {
	*t = AbnormalmoveanimIdleType(string(text))
	return nil
}


// AbnormalmoveanimPoseType 枚举类型定义
type AbnormalmoveanimPoseType string

const (
	AbnormalmoveanimPoseType_STANDING AbnormalmoveanimPoseType = "standing"
	AbnormalmoveanimPoseType_DEAD AbnormalmoveanimPoseType = "dead"
	AbnormalmoveanimPoseType_DEAD_BACK AbnormalmoveanimPoseType = "dead-back"
	AbnormalmoveanimPoseType_DEAD_FRONT AbnormalmoveanimPoseType = "dead-front"
	AbnormalmoveanimPoseType_STAGGER AbnormalmoveanimPoseType = "stagger"
	AbnormalmoveanimPoseType_DOWN AbnormalmoveanimPoseType = "down"
	AbnormalmoveanimPoseType_FRONT_DOWN AbnormalmoveanimPoseType = "front_down"
	AbnormalmoveanimPoseType_AIR AbnormalmoveanimPoseType = "air"
	AbnormalmoveanimPoseType_AIR_BACK AbnormalmoveanimPoseType = "air-back"
	AbnormalmoveanimPoseType_KNEEL AbnormalmoveanimPoseType = "kneel"
	AbnormalmoveanimPoseType_BURROW AbnormalmoveanimPoseType = "burrow"
	AbnormalmoveanimPoseType_PICKING AbnormalmoveanimPoseType = "picking"
	AbnormalmoveanimPoseType_MOUNT_LINKER AbnormalmoveanimPoseType = "mount-linker"
	AbnormalmoveanimPoseType_MOUNT_LINKEE AbnormalmoveanimPoseType = "mount-linkee"
	AbnormalmoveanimPoseType_CATCH AbnormalmoveanimPoseType = "catch"
	AbnormalmoveanimPoseType_CATCHED AbnormalmoveanimPoseType = "catched"
	AbnormalmoveanimPoseType_CATCH_NONEHUMAN AbnormalmoveanimPoseType = "catch-nonehuman"
	AbnormalmoveanimPoseType_CATCHED_NONEHUMAN AbnormalmoveanimPoseType = "catched-nonehuman"
	AbnormalmoveanimPoseType_CATCH_FRIEND AbnormalmoveanimPoseType = "catch-friend"
	AbnormalmoveanimPoseType_CATCHED_FRIEND AbnormalmoveanimPoseType = "catched-friend"
	AbnormalmoveanimPoseType_HARDWALL AbnormalmoveanimPoseType = "hardwall"
	AbnormalmoveanimPoseType_IRONFOTESS AbnormalmoveanimPoseType = "ironfotess"
	AbnormalmoveanimPoseType_SIT AbnormalmoveanimPoseType = "sit"
	AbnormalmoveanimPoseType_BOMB_KNEEL AbnormalmoveanimPoseType = "bomb-kneel"
	AbnormalmoveanimPoseType_INHALATION_CATCH_SWORD AbnormalmoveanimPoseType = "inhalation-catch-sword"
	AbnormalmoveanimPoseType_INHALATION_CATCH_NONEHUMAN_SWORD AbnormalmoveanimPoseType = "inhalation-catch-nonehuman-sword"
)

func (t *AbnormalmoveanimPoseType) UnmarshalText(text []byte) error {
	*t = AbnormalmoveanimPoseType(string(text))
	return nil
}

