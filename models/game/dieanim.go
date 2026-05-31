package game

import (
	"bnszs-data/models"
)

// Dieanim 模型
type Dieanim struct {
	models.Record
	IdleType  DieanimIdleType `bns:"idle-type;key:true;required:true;max:0" json:"idle-type" xml:"idle-type,attr"`
	DieAnim   string `bns:"die-anim;max:80" json:"die-anim" xml:"die-anim,attr"`
}

// 指定表名
func (Dieanim) TableName() string {
	return "DieanimData.xml"
}

// 指定版本
func (Dieanim) TableVersion() string {
	return "0.3"
}


// DieanimIdleType 枚举类型定义
type DieanimIdleType string

const (
	DieanimIdleType_NORMAL DieanimIdleType = "normal"
	DieanimIdleType_DEAD DieanimIdleType = "dead"
	DieanimIdleType_DEAD_HIDE DieanimIdleType = "dead-hide"
	DieanimIdleType_DEAD_BACK DieanimIdleType = "dead-back"
	DieanimIdleType_DEAD_FRONT DieanimIdleType = "dead-front"
	DieanimIdleType_DEAD_SWIM_AREA DieanimIdleType = "dead-swim-area"
	DieanimIdleType_EXHAUSTION DieanimIdleType = "exhaustion"
	DieanimIdleType_MOUNT_LINKER DieanimIdleType = "mount-linker"
	DieanimIdleType_MOUNT_LINKEE DieanimIdleType = "mount-linkee"
	DieanimIdleType_INHALATION_LINKER DieanimIdleType = "inhalation_linker"
	DieanimIdleType_INHALATION_LINKEE DieanimIdleType = "inhalation_linkee"
	DieanimIdleType_STUN DieanimIdleType = "stun"
	DieanimIdleType_STAGGER DieanimIdleType = "stagger"
	DieanimIdleType_DOWN DieanimIdleType = "down"
	DieanimIdleType_BLOCK DieanimIdleType = "block"
	DieanimIdleType_AIR DieanimIdleType = "air"
	DieanimIdleType_AIR2 DieanimIdleType = "air2"
	DieanimIdleType_AIR3 DieanimIdleType = "air3"
	DieanimIdleType_KNEEL DieanimIdleType = "kneel"
	DieanimIdleType_MAGNETIC DieanimIdleType = "magnetic"
	DieanimIdleType_STIFF DieanimIdleType = "stiff"
	DieanimIdleType_FRONT_DOWN DieanimIdleType = "front_down"
	DieanimIdleType_BLOCK2 DieanimIdleType = "block2"
	DieanimIdleType_FLEE DieanimIdleType = "flee"
	DieanimIdleType_KNOCKBACK_STAND DieanimIdleType = "knockback-stand"
	DieanimIdleType_KNOCKBACK_KNEEL DieanimIdleType = "knockback-kneel"
	DieanimIdleType_KNOCKBACK_FRONTDOWN DieanimIdleType = "knockback-frontdown"
	DieanimIdleType_KNOCKBACK_DOWN DieanimIdleType = "knockback-down"
	DieanimIdleType_PICKING DieanimIdleType = "picking"
	DieanimIdleType_FAST_FREEZING DieanimIdleType = "fast-freezing"
	DieanimIdleType_IMPREGNABILITY DieanimIdleType = "impregnability"
	DieanimIdleType_HIDE DieanimIdleType = "hide"
	DieanimIdleType_BURROW DieanimIdleType = "burrow"
	DieanimIdleType_RESTORATION DieanimIdleType = "restoration"
	DieanimIdleType_BLOCK3 DieanimIdleType = "block3"
	DieanimIdleType_LANDING_SHOCK DieanimIdleType = "landing-shock"
	DieanimIdleType_CATCH DieanimIdleType = "catch"
	DieanimIdleType_CATCHED DieanimIdleType = "catched"
	DieanimIdleType_CATCH_NONE_HUMAN DieanimIdleType = "catch-none-human"
	DieanimIdleType_CATCHED_NONE_HUMAN DieanimIdleType = "catched-none-human"
	DieanimIdleType_CATCH_FRIEND DieanimIdleType = "catch-friend"
	DieanimIdleType_CATCHED_FRIEND DieanimIdleType = "catched-friend"
	DieanimIdleType_CATCH_INHALATION DieanimIdleType = "catch-inhalation"
	DieanimIdleType_CATCHED_INHALATION DieanimIdleType = "catched-inhalation"
	DieanimIdleType_NPC_BLOCK DieanimIdleType = "npc-block"
	DieanimIdleType_SIT_DOWN DieanimIdleType = "sit-down"
	DieanimIdleType_SILVER_WEP DieanimIdleType = "silver-wep"
	DieanimIdleType_IRONFOTESS DieanimIdleType = "ironfotess"
	DieanimIdleType_PRESENTATION_LINKE DieanimIdleType = "presentation-linke"
	DieanimIdleType_SPIDER_WEB DieanimIdleType = "spider-web"
	DieanimIdleType_STATE_SOCIAL DieanimIdleType = "state-social"
	DieanimIdleType_BLOCK4 DieanimIdleType = "block4"
	DieanimIdleType_DEAD_DUEL DieanimIdleType = "dead-duel"
)

func (t *DieanimIdleType) UnmarshalText(text []byte) error {
	*t = DieanimIdleType(string(text))
	return nil
}

