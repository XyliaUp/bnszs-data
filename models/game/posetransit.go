package game

import (
	"bnszs-data/models"
)

// Posetransit 模型
type Posetransit struct {
	models.Record
	BeforePose      PosetransitBeforePose `bns:"before-pose;key:true;required:true;max:0" json:"before-pose" xml:"before-pose,attr"`
	AfterPose       PosetransitAfterPose `bns:"after-pose;key:true;required:true;max:0" json:"after-pose" xml:"after-pose,attr"`
	TransitTime     string `bns:"transit-time;max:100000;default:500" json:"transit-time" xml:"transit-time,attr"`
	TransitAnimSeq  string `bns:"transit-anim-seq;max:60" json:"transit-anim-seq" xml:"transit-anim-seq,attr"`
	FadeIn          float32 `bns:"fade-in;max:0;default:0" json:"fade-in" xml:"fade-in,attr"`
	FadeOut         float32 `bns:"fade-out;max:0;default:0" json:"fade-out" xml:"fade-out,attr"`
	MovingBlend     float32 `bns:"moving-blend;max:0;default:0" json:"moving-blend" xml:"moving-blend,attr"`
}

// 指定表名
func (Posetransit) TableName() string {
	return "PosetransitData.xml"
}

// 指定版本
func (Posetransit) TableVersion() string {
	return "0.7"
}


// PosetransitBeforePose 枚举类型定义
type PosetransitBeforePose string

const (
	PosetransitBeforePose_STANDING PosetransitBeforePose = "standing"
	PosetransitBeforePose_DEAD PosetransitBeforePose = "dead"
	PosetransitBeforePose_DEAD_BACK PosetransitBeforePose = "dead-back"
	PosetransitBeforePose_DEAD_FRONT PosetransitBeforePose = "dead-front"
	PosetransitBeforePose_STAGGER PosetransitBeforePose = "stagger"
	PosetransitBeforePose_DOWN PosetransitBeforePose = "down"
	PosetransitBeforePose_FRONT_DOWN PosetransitBeforePose = "front_down"
	PosetransitBeforePose_AIR PosetransitBeforePose = "air"
	PosetransitBeforePose_AIR_BACK PosetransitBeforePose = "air-back"
	PosetransitBeforePose_KNEEL PosetransitBeforePose = "kneel"
	PosetransitBeforePose_BURROW PosetransitBeforePose = "burrow"
	PosetransitBeforePose_PICKING PosetransitBeforePose = "picking"
	PosetransitBeforePose_MOUNT_LINKER PosetransitBeforePose = "mount-linker"
	PosetransitBeforePose_MOUNT_LINKEE PosetransitBeforePose = "mount-linkee"
	PosetransitBeforePose_CATCH PosetransitBeforePose = "catch"
	PosetransitBeforePose_CATCHED PosetransitBeforePose = "catched"
	PosetransitBeforePose_CATCH_NONEHUMAN PosetransitBeforePose = "catch-nonehuman"
	PosetransitBeforePose_CATCHED_NONEHUMAN PosetransitBeforePose = "catched-nonehuman"
	PosetransitBeforePose_CATCH_FRIEND PosetransitBeforePose = "catch-friend"
	PosetransitBeforePose_CATCHED_FRIEND PosetransitBeforePose = "catched-friend"
	PosetransitBeforePose_HARDWALL PosetransitBeforePose = "hardwall"
	PosetransitBeforePose_IRONFOTESS PosetransitBeforePose = "ironfotess"
	PosetransitBeforePose_SIT PosetransitBeforePose = "sit"
	PosetransitBeforePose_BOMB_KNEEL PosetransitBeforePose = "bomb-kneel"
	PosetransitBeforePose_INHALATION_CATCH_SWORD PosetransitBeforePose = "inhalation-catch-sword"
	PosetransitBeforePose_INHALATION_CATCH_NONEHUMAN_SWORD PosetransitBeforePose = "inhalation-catch-nonehuman-sword"
)

func (t *PosetransitBeforePose) UnmarshalText(text []byte) error {
	*t = PosetransitBeforePose(string(text))
	return nil
}


// PosetransitAfterPose 枚举类型定义
type PosetransitAfterPose string

const (
	PosetransitAfterPose_STANDING PosetransitAfterPose = "standing"
	PosetransitAfterPose_DEAD PosetransitAfterPose = "dead"
	PosetransitAfterPose_DEAD_BACK PosetransitAfterPose = "dead-back"
	PosetransitAfterPose_DEAD_FRONT PosetransitAfterPose = "dead-front"
	PosetransitAfterPose_STAGGER PosetransitAfterPose = "stagger"
	PosetransitAfterPose_DOWN PosetransitAfterPose = "down"
	PosetransitAfterPose_FRONT_DOWN PosetransitAfterPose = "front_down"
	PosetransitAfterPose_AIR PosetransitAfterPose = "air"
	PosetransitAfterPose_AIR_BACK PosetransitAfterPose = "air-back"
	PosetransitAfterPose_KNEEL PosetransitAfterPose = "kneel"
	PosetransitAfterPose_BURROW PosetransitAfterPose = "burrow"
	PosetransitAfterPose_PICKING PosetransitAfterPose = "picking"
	PosetransitAfterPose_MOUNT_LINKER PosetransitAfterPose = "mount-linker"
	PosetransitAfterPose_MOUNT_LINKEE PosetransitAfterPose = "mount-linkee"
	PosetransitAfterPose_CATCH PosetransitAfterPose = "catch"
	PosetransitAfterPose_CATCHED PosetransitAfterPose = "catched"
	PosetransitAfterPose_CATCH_NONEHUMAN PosetransitAfterPose = "catch-nonehuman"
	PosetransitAfterPose_CATCHED_NONEHUMAN PosetransitAfterPose = "catched-nonehuman"
	PosetransitAfterPose_CATCH_FRIEND PosetransitAfterPose = "catch-friend"
	PosetransitAfterPose_CATCHED_FRIEND PosetransitAfterPose = "catched-friend"
	PosetransitAfterPose_HARDWALL PosetransitAfterPose = "hardwall"
	PosetransitAfterPose_IRONFOTESS PosetransitAfterPose = "ironfotess"
	PosetransitAfterPose_SIT PosetransitAfterPose = "sit"
	PosetransitAfterPose_BOMB_KNEEL PosetransitAfterPose = "bomb-kneel"
	PosetransitAfterPose_INHALATION_CATCH_SWORD PosetransitAfterPose = "inhalation-catch-sword"
	PosetransitAfterPose_INHALATION_CATCH_NONEHUMAN_SWORD PosetransitAfterPose = "inhalation-catch-nonehuman-sword"
)

func (t *PosetransitAfterPose) UnmarshalText(text []byte) error {
	*t = PosetransitAfterPose(string(text))
	return nil
}

