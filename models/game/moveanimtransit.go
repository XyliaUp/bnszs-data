package game

import (
	"bnszs-data/models"
)

// Moveanimtransit 模型
type Moveanimtransit struct {
	models.Record
	BeforeIdle      MoveanimtransitBeforeIdle `bns:"before-idle;key:true;required:true;max:0" json:"before-idle" xml:"before-idle,attr"`
	AfterIdle       MoveanimtransitAfterIdle `bns:"after-idle;key:true;required:true;max:0" json:"after-idle" xml:"after-idle,attr"`
	TransitAnimSeq  string `bns:"transit-anim-seq;max:60" json:"transit-anim-seq" xml:"transit-anim-seq,attr"`
}

// 指定表名
func (Moveanimtransit) TableName() string {
	return "MoveanimtransitData.xml"
}

// 指定版本
func (Moveanimtransit) TableVersion() string {
	return "0.3"
}


// MoveanimtransitBeforeIdle 枚举类型定义
type MoveanimtransitBeforeIdle string

const (
	MoveanimtransitBeforeIdle_NORMAL MoveanimtransitBeforeIdle = "normal"
	MoveanimtransitBeforeIdle_DEAD MoveanimtransitBeforeIdle = "dead"
	MoveanimtransitBeforeIdle_DEAD_HIDE MoveanimtransitBeforeIdle = "dead-hide"
	MoveanimtransitBeforeIdle_DEAD_BACK MoveanimtransitBeforeIdle = "dead-back"
	MoveanimtransitBeforeIdle_DEAD_FRONT MoveanimtransitBeforeIdle = "dead-front"
	MoveanimtransitBeforeIdle_DEAD_SWIM_AREA MoveanimtransitBeforeIdle = "dead-swim-area"
	MoveanimtransitBeforeIdle_EXHAUSTION MoveanimtransitBeforeIdle = "exhaustion"
	MoveanimtransitBeforeIdle_MOUNT_LINKER MoveanimtransitBeforeIdle = "mount-linker"
	MoveanimtransitBeforeIdle_MOUNT_LINKEE MoveanimtransitBeforeIdle = "mount-linkee"
	MoveanimtransitBeforeIdle_INHALATION_LINKER MoveanimtransitBeforeIdle = "inhalation_linker"
	MoveanimtransitBeforeIdle_INHALATION_LINKEE MoveanimtransitBeforeIdle = "inhalation_linkee"
	MoveanimtransitBeforeIdle_STUN MoveanimtransitBeforeIdle = "stun"
	MoveanimtransitBeforeIdle_STAGGER MoveanimtransitBeforeIdle = "stagger"
	MoveanimtransitBeforeIdle_DOWN MoveanimtransitBeforeIdle = "down"
	MoveanimtransitBeforeIdle_BLOCK MoveanimtransitBeforeIdle = "block"
	MoveanimtransitBeforeIdle_AIR MoveanimtransitBeforeIdle = "air"
	MoveanimtransitBeforeIdle_AIR2 MoveanimtransitBeforeIdle = "air2"
	MoveanimtransitBeforeIdle_AIR3 MoveanimtransitBeforeIdle = "air3"
	MoveanimtransitBeforeIdle_KNEEL MoveanimtransitBeforeIdle = "kneel"
	MoveanimtransitBeforeIdle_MAGNETIC MoveanimtransitBeforeIdle = "magnetic"
	MoveanimtransitBeforeIdle_STIFF MoveanimtransitBeforeIdle = "stiff"
	MoveanimtransitBeforeIdle_FRONT_DOWN MoveanimtransitBeforeIdle = "front_down"
	MoveanimtransitBeforeIdle_BLOCK2 MoveanimtransitBeforeIdle = "block2"
	MoveanimtransitBeforeIdle_FLEE MoveanimtransitBeforeIdle = "flee"
	MoveanimtransitBeforeIdle_KNOCKBACK_STAND MoveanimtransitBeforeIdle = "knockback-stand"
	MoveanimtransitBeforeIdle_KNOCKBACK_KNEEL MoveanimtransitBeforeIdle = "knockback-kneel"
	MoveanimtransitBeforeIdle_KNOCKBACK_FRONTDOWN MoveanimtransitBeforeIdle = "knockback-frontdown"
	MoveanimtransitBeforeIdle_KNOCKBACK_DOWN MoveanimtransitBeforeIdle = "knockback-down"
	MoveanimtransitBeforeIdle_PICKING MoveanimtransitBeforeIdle = "picking"
	MoveanimtransitBeforeIdle_FAST_FREEZING MoveanimtransitBeforeIdle = "fast-freezing"
	MoveanimtransitBeforeIdle_IMPREGNABILITY MoveanimtransitBeforeIdle = "impregnability"
	MoveanimtransitBeforeIdle_HIDE MoveanimtransitBeforeIdle = "hide"
	MoveanimtransitBeforeIdle_BURROW MoveanimtransitBeforeIdle = "burrow"
	MoveanimtransitBeforeIdle_RESTORATION MoveanimtransitBeforeIdle = "restoration"
	MoveanimtransitBeforeIdle_BLOCK3 MoveanimtransitBeforeIdle = "block3"
	MoveanimtransitBeforeIdle_LANDING_SHOCK MoveanimtransitBeforeIdle = "landing-shock"
	MoveanimtransitBeforeIdle_CATCH MoveanimtransitBeforeIdle = "catch"
	MoveanimtransitBeforeIdle_CATCHED MoveanimtransitBeforeIdle = "catched"
	MoveanimtransitBeforeIdle_CATCH_NONE_HUMAN MoveanimtransitBeforeIdle = "catch-none-human"
	MoveanimtransitBeforeIdle_CATCHED_NONE_HUMAN MoveanimtransitBeforeIdle = "catched-none-human"
	MoveanimtransitBeforeIdle_CATCH_FRIEND MoveanimtransitBeforeIdle = "catch-friend"
	MoveanimtransitBeforeIdle_CATCHED_FRIEND MoveanimtransitBeforeIdle = "catched-friend"
	MoveanimtransitBeforeIdle_CATCH_INHALATION MoveanimtransitBeforeIdle = "catch-inhalation"
	MoveanimtransitBeforeIdle_CATCHED_INHALATION MoveanimtransitBeforeIdle = "catched-inhalation"
	MoveanimtransitBeforeIdle_NPC_BLOCK MoveanimtransitBeforeIdle = "npc-block"
	MoveanimtransitBeforeIdle_SIT_DOWN MoveanimtransitBeforeIdle = "sit-down"
	MoveanimtransitBeforeIdle_SILVER_WEP MoveanimtransitBeforeIdle = "silver-wep"
	MoveanimtransitBeforeIdle_IRONFOTESS MoveanimtransitBeforeIdle = "ironfotess"
	MoveanimtransitBeforeIdle_PRESENTATION_LINKE MoveanimtransitBeforeIdle = "presentation-linke"
	MoveanimtransitBeforeIdle_SPIDER_WEB MoveanimtransitBeforeIdle = "spider-web"
	MoveanimtransitBeforeIdle_STATE_SOCIAL MoveanimtransitBeforeIdle = "state-social"
	MoveanimtransitBeforeIdle_BLOCK4 MoveanimtransitBeforeIdle = "block4"
	MoveanimtransitBeforeIdle_DEAD_DUEL MoveanimtransitBeforeIdle = "dead-duel"
)

func (t *MoveanimtransitBeforeIdle) UnmarshalText(text []byte) error {
	*t = MoveanimtransitBeforeIdle(string(text))
	return nil
}


// MoveanimtransitAfterIdle 枚举类型定义
type MoveanimtransitAfterIdle string

const (
	MoveanimtransitAfterIdle_NORMAL MoveanimtransitAfterIdle = "normal"
	MoveanimtransitAfterIdle_DEAD MoveanimtransitAfterIdle = "dead"
	MoveanimtransitAfterIdle_DEAD_HIDE MoveanimtransitAfterIdle = "dead-hide"
	MoveanimtransitAfterIdle_DEAD_BACK MoveanimtransitAfterIdle = "dead-back"
	MoveanimtransitAfterIdle_DEAD_FRONT MoveanimtransitAfterIdle = "dead-front"
	MoveanimtransitAfterIdle_DEAD_SWIM_AREA MoveanimtransitAfterIdle = "dead-swim-area"
	MoveanimtransitAfterIdle_EXHAUSTION MoveanimtransitAfterIdle = "exhaustion"
	MoveanimtransitAfterIdle_MOUNT_LINKER MoveanimtransitAfterIdle = "mount-linker"
	MoveanimtransitAfterIdle_MOUNT_LINKEE MoveanimtransitAfterIdle = "mount-linkee"
	MoveanimtransitAfterIdle_INHALATION_LINKER MoveanimtransitAfterIdle = "inhalation_linker"
	MoveanimtransitAfterIdle_INHALATION_LINKEE MoveanimtransitAfterIdle = "inhalation_linkee"
	MoveanimtransitAfterIdle_STUN MoveanimtransitAfterIdle = "stun"
	MoveanimtransitAfterIdle_STAGGER MoveanimtransitAfterIdle = "stagger"
	MoveanimtransitAfterIdle_DOWN MoveanimtransitAfterIdle = "down"
	MoveanimtransitAfterIdle_BLOCK MoveanimtransitAfterIdle = "block"
	MoveanimtransitAfterIdle_AIR MoveanimtransitAfterIdle = "air"
	MoveanimtransitAfterIdle_AIR2 MoveanimtransitAfterIdle = "air2"
	MoveanimtransitAfterIdle_AIR3 MoveanimtransitAfterIdle = "air3"
	MoveanimtransitAfterIdle_KNEEL MoveanimtransitAfterIdle = "kneel"
	MoveanimtransitAfterIdle_MAGNETIC MoveanimtransitAfterIdle = "magnetic"
	MoveanimtransitAfterIdle_STIFF MoveanimtransitAfterIdle = "stiff"
	MoveanimtransitAfterIdle_FRONT_DOWN MoveanimtransitAfterIdle = "front_down"
	MoveanimtransitAfterIdle_BLOCK2 MoveanimtransitAfterIdle = "block2"
	MoveanimtransitAfterIdle_FLEE MoveanimtransitAfterIdle = "flee"
	MoveanimtransitAfterIdle_KNOCKBACK_STAND MoveanimtransitAfterIdle = "knockback-stand"
	MoveanimtransitAfterIdle_KNOCKBACK_KNEEL MoveanimtransitAfterIdle = "knockback-kneel"
	MoveanimtransitAfterIdle_KNOCKBACK_FRONTDOWN MoveanimtransitAfterIdle = "knockback-frontdown"
	MoveanimtransitAfterIdle_KNOCKBACK_DOWN MoveanimtransitAfterIdle = "knockback-down"
	MoveanimtransitAfterIdle_PICKING MoveanimtransitAfterIdle = "picking"
	MoveanimtransitAfterIdle_FAST_FREEZING MoveanimtransitAfterIdle = "fast-freezing"
	MoveanimtransitAfterIdle_IMPREGNABILITY MoveanimtransitAfterIdle = "impregnability"
	MoveanimtransitAfterIdle_HIDE MoveanimtransitAfterIdle = "hide"
	MoveanimtransitAfterIdle_BURROW MoveanimtransitAfterIdle = "burrow"
	MoveanimtransitAfterIdle_RESTORATION MoveanimtransitAfterIdle = "restoration"
	MoveanimtransitAfterIdle_BLOCK3 MoveanimtransitAfterIdle = "block3"
	MoveanimtransitAfterIdle_LANDING_SHOCK MoveanimtransitAfterIdle = "landing-shock"
	MoveanimtransitAfterIdle_CATCH MoveanimtransitAfterIdle = "catch"
	MoveanimtransitAfterIdle_CATCHED MoveanimtransitAfterIdle = "catched"
	MoveanimtransitAfterIdle_CATCH_NONE_HUMAN MoveanimtransitAfterIdle = "catch-none-human"
	MoveanimtransitAfterIdle_CATCHED_NONE_HUMAN MoveanimtransitAfterIdle = "catched-none-human"
	MoveanimtransitAfterIdle_CATCH_FRIEND MoveanimtransitAfterIdle = "catch-friend"
	MoveanimtransitAfterIdle_CATCHED_FRIEND MoveanimtransitAfterIdle = "catched-friend"
	MoveanimtransitAfterIdle_CATCH_INHALATION MoveanimtransitAfterIdle = "catch-inhalation"
	MoveanimtransitAfterIdle_CATCHED_INHALATION MoveanimtransitAfterIdle = "catched-inhalation"
	MoveanimtransitAfterIdle_NPC_BLOCK MoveanimtransitAfterIdle = "npc-block"
	MoveanimtransitAfterIdle_SIT_DOWN MoveanimtransitAfterIdle = "sit-down"
	MoveanimtransitAfterIdle_SILVER_WEP MoveanimtransitAfterIdle = "silver-wep"
	MoveanimtransitAfterIdle_IRONFOTESS MoveanimtransitAfterIdle = "ironfotess"
	MoveanimtransitAfterIdle_PRESENTATION_LINKE MoveanimtransitAfterIdle = "presentation-linke"
	MoveanimtransitAfterIdle_SPIDER_WEB MoveanimtransitAfterIdle = "spider-web"
	MoveanimtransitAfterIdle_STATE_SOCIAL MoveanimtransitAfterIdle = "state-social"
	MoveanimtransitAfterIdle_BLOCK4 MoveanimtransitAfterIdle = "block4"
	MoveanimtransitAfterIdle_DEAD_DUEL MoveanimtransitAfterIdle = "dead-duel"
)

func (t *MoveanimtransitAfterIdle) UnmarshalText(text []byte) error {
	*t = MoveanimtransitAfterIdle(string(text))
	return nil
}

