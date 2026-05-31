package game

import (
	"bnszs-data/models"
)

// Summonedmoveanim 模型
type Summonedmoveanim struct {
	models.Record
	Weapon              SummonedmoveanimWeapon `bns:"weapon;key:true;required:true;max:0" json:"weapon" xml:"weapon,attr"`
	CombatPose          SummonedmoveanimCombatPose `bns:"combat-pose;key:true;required:true;max:0" json:"combat-pose" xml:"combat-pose,attr"`
	Stance              models.StanceSeq `bns:"stance;key:true;required:true;max:0" json:"stance" xml:"stance,attr"`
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
	PulloutWeapon       string `bns:"pullout-weapon;max:60" json:"pullout-weapon" xml:"pullout-weapon,attr"`
	PutinWeapon         string `bns:"putin-weapon;max:60" json:"putin-weapon" xml:"putin-weapon,attr"`
	PutinBareHand       string `bns:"putin-bare-hand;max:60" json:"putin-bare-hand" xml:"putin-bare-hand,attr"`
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
func (Summonedmoveanim) TableName() string {
	return "SummonedmoveanimData.xml"
}

// 指定版本
func (Summonedmoveanim) TableVersion() string {
	return "0.1"
}


// SummonedmoveanimWeapon 枚举类型定义
type SummonedmoveanimWeapon string

const (
	SummonedmoveanimWeapon_NONE SummonedmoveanimWeapon = "none"
	SummonedmoveanimWeapon_BARE_HAND SummonedmoveanimWeapon = "bare-hand"
	SummonedmoveanimWeapon_SWORD SummonedmoveanimWeapon = "sword"
	SummonedmoveanimWeapon_GAUNTLET SummonedmoveanimWeapon = "gauntlet"
	SummonedmoveanimWeapon_AURA_BANGLE SummonedmoveanimWeapon = "aura-bangle"
	SummonedmoveanimWeapon_PISTOL SummonedmoveanimWeapon = "pistol"
	SummonedmoveanimWeapon_RIFLE SummonedmoveanimWeapon = "rifle"
	SummonedmoveanimWeapon_TWO_HANDED_AXE SummonedmoveanimWeapon = "two-handed-axe"
	SummonedmoveanimWeapon_BOW SummonedmoveanimWeapon = "bow"
	SummonedmoveanimWeapon_STAFF SummonedmoveanimWeapon = "staff"
	SummonedmoveanimWeapon_DAGGER SummonedmoveanimWeapon = "dagger"
	SummonedmoveanimWeapon_PET_1 SummonedmoveanimWeapon = "pet-1"
	SummonedmoveanimWeapon_PET_2 SummonedmoveanimWeapon = "pet-2"
	SummonedmoveanimWeapon_GUN SummonedmoveanimWeapon = "gun"
	SummonedmoveanimWeapon_GREAT_SWORD SummonedmoveanimWeapon = "great-sword"
	SummonedmoveanimWeapon_LONG_BOW SummonedmoveanimWeapon = "long-bow"
	SummonedmoveanimWeapon_SPEAR SummonedmoveanimWeapon = "spear"
	SummonedmoveanimWeapon_ORB SummonedmoveanimWeapon = "orb"
	SummonedmoveanimWeapon_DUAL_BLADE SummonedmoveanimWeapon = "dual-blade"
	SummonedmoveanimWeapon_INSTRUMENT SummonedmoveanimWeapon = "instrument"
)

func (t *SummonedmoveanimWeapon) UnmarshalText(text []byte) error {
	*t = SummonedmoveanimWeapon(string(text))
	return nil
}


// SummonedmoveanimCombatPose 枚举类型定义
type SummonedmoveanimCombatPose string

const (
	SummonedmoveanimCombatPose_NONE SummonedmoveanimCombatPose = "none"
	SummonedmoveanimCombatPose_PEACE SummonedmoveanimCombatPose = "peace"
	SummonedmoveanimCombatPose_COMBAT_NONTARGET SummonedmoveanimCombatPose = "combat-nontarget"
	SummonedmoveanimCombatPose_COMBAT_TARGET SummonedmoveanimCombatPose = "combat-target"
)

func (t *SummonedmoveanimCombatPose) UnmarshalText(text []byte) error {
	*t = SummonedmoveanimCombatPose(string(text))
	return nil
}

