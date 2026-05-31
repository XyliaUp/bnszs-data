package game

import (
	"bnszs-data/models"
)

// Abnormalcamera 模型
type Abnormalcamera struct {
	models.Record
	IdleType       AbnormalcameraIdleType `bns:"idle-type;key:true;required:true;max:0" json:"idle-type" xml:"idle-type,attr"`
	CameraType     AbnormalcameraCameraType `bns:"camera-type;required:true;max:0" json:"camera-type" xml:"camera-type,attr"`
	LocationX      float32 `bns:"location-x;required:true;max:0" json:"location-x" xml:"location-x,attr"`
	LocationY      float32 `bns:"location-y;required:true;max:0" json:"location-y" xml:"location-y,attr"`
	LocationZ      float32 `bns:"location-z;required:true;max:0" json:"location-z" xml:"location-z,attr"`
	TargetX        float32 `bns:"target-x;required:true;max:0" json:"target-x" xml:"target-x,attr"`
	TargetY        float32 `bns:"target-y;required:true;max:0" json:"target-y" xml:"target-y,attr"`
	TargetZ        float32 `bns:"target-z;required:true;max:0" json:"target-z" xml:"target-z,attr"`
	EnterDuration  float32 `bns:"enter-duration;max:0;default:0" json:"enter-duration" xml:"enter-duration,attr"`
	LeaveSmooth    bool `bns:"leave-smooth;max:0;default:n" json:"leave-smooth" xml:"leave-smooth,attr"`
	LeaveDuration  float32 `bns:"leave-duration;max:0;default:0" json:"leave-duration" xml:"leave-duration,attr"`
	HeightFar      float32 `bns:"height-far;max:0;default:0" json:"height-far" xml:"height-far,attr"`
	HeightMiddle   float32 `bns:"height-middle;max:0;default:0" json:"height-middle" xml:"height-middle,attr"`
	HeightNear     float32 `bns:"height-near;max:0;default:0" json:"height-near" xml:"height-near,attr"`
}

// 指定表名
func (Abnormalcamera) TableName() string {
	return "AbnormalcameraData.xml"
}

// 指定版本
func (Abnormalcamera) TableVersion() string {
	return "0.3"
}


// AbnormalcameraIdleType 枚举类型定义
type AbnormalcameraIdleType string

const (
	AbnormalcameraIdleType_NORMAL AbnormalcameraIdleType = "normal"
	AbnormalcameraIdleType_DEAD AbnormalcameraIdleType = "dead"
	AbnormalcameraIdleType_DEAD_HIDE AbnormalcameraIdleType = "dead-hide"
	AbnormalcameraIdleType_DEAD_BACK AbnormalcameraIdleType = "dead-back"
	AbnormalcameraIdleType_DEAD_FRONT AbnormalcameraIdleType = "dead-front"
	AbnormalcameraIdleType_DEAD_SWIM_AREA AbnormalcameraIdleType = "dead-swim-area"
	AbnormalcameraIdleType_EXHAUSTION AbnormalcameraIdleType = "exhaustion"
	AbnormalcameraIdleType_MOUNT_LINKER AbnormalcameraIdleType = "mount-linker"
	AbnormalcameraIdleType_MOUNT_LINKEE AbnormalcameraIdleType = "mount-linkee"
	AbnormalcameraIdleType_INHALATION_LINKER AbnormalcameraIdleType = "inhalation_linker"
	AbnormalcameraIdleType_INHALATION_LINKEE AbnormalcameraIdleType = "inhalation_linkee"
	AbnormalcameraIdleType_STUN AbnormalcameraIdleType = "stun"
	AbnormalcameraIdleType_STAGGER AbnormalcameraIdleType = "stagger"
	AbnormalcameraIdleType_DOWN AbnormalcameraIdleType = "down"
	AbnormalcameraIdleType_BLOCK AbnormalcameraIdleType = "block"
	AbnormalcameraIdleType_AIR AbnormalcameraIdleType = "air"
	AbnormalcameraIdleType_AIR2 AbnormalcameraIdleType = "air2"
	AbnormalcameraIdleType_AIR3 AbnormalcameraIdleType = "air3"
	AbnormalcameraIdleType_KNEEL AbnormalcameraIdleType = "kneel"
	AbnormalcameraIdleType_MAGNETIC AbnormalcameraIdleType = "magnetic"
	AbnormalcameraIdleType_STIFF AbnormalcameraIdleType = "stiff"
	AbnormalcameraIdleType_FRONT_DOWN AbnormalcameraIdleType = "front_down"
	AbnormalcameraIdleType_BLOCK2 AbnormalcameraIdleType = "block2"
	AbnormalcameraIdleType_FLEE AbnormalcameraIdleType = "flee"
	AbnormalcameraIdleType_KNOCKBACK_STAND AbnormalcameraIdleType = "knockback-stand"
	AbnormalcameraIdleType_KNOCKBACK_KNEEL AbnormalcameraIdleType = "knockback-kneel"
	AbnormalcameraIdleType_KNOCKBACK_FRONTDOWN AbnormalcameraIdleType = "knockback-frontdown"
	AbnormalcameraIdleType_KNOCKBACK_DOWN AbnormalcameraIdleType = "knockback-down"
	AbnormalcameraIdleType_PICKING AbnormalcameraIdleType = "picking"
	AbnormalcameraIdleType_FAST_FREEZING AbnormalcameraIdleType = "fast-freezing"
	AbnormalcameraIdleType_IMPREGNABILITY AbnormalcameraIdleType = "impregnability"
	AbnormalcameraIdleType_HIDE AbnormalcameraIdleType = "hide"
	AbnormalcameraIdleType_BURROW AbnormalcameraIdleType = "burrow"
	AbnormalcameraIdleType_RESTORATION AbnormalcameraIdleType = "restoration"
	AbnormalcameraIdleType_BLOCK3 AbnormalcameraIdleType = "block3"
	AbnormalcameraIdleType_LANDING_SHOCK AbnormalcameraIdleType = "landing-shock"
	AbnormalcameraIdleType_CATCH AbnormalcameraIdleType = "catch"
	AbnormalcameraIdleType_CATCHED AbnormalcameraIdleType = "catched"
	AbnormalcameraIdleType_CATCH_NONE_HUMAN AbnormalcameraIdleType = "catch-none-human"
	AbnormalcameraIdleType_CATCHED_NONE_HUMAN AbnormalcameraIdleType = "catched-none-human"
	AbnormalcameraIdleType_CATCH_FRIEND AbnormalcameraIdleType = "catch-friend"
	AbnormalcameraIdleType_CATCHED_FRIEND AbnormalcameraIdleType = "catched-friend"
	AbnormalcameraIdleType_CATCH_INHALATION AbnormalcameraIdleType = "catch-inhalation"
	AbnormalcameraIdleType_CATCHED_INHALATION AbnormalcameraIdleType = "catched-inhalation"
	AbnormalcameraIdleType_NPC_BLOCK AbnormalcameraIdleType = "npc-block"
	AbnormalcameraIdleType_SIT_DOWN AbnormalcameraIdleType = "sit-down"
	AbnormalcameraIdleType_SILVER_WEP AbnormalcameraIdleType = "silver-wep"
	AbnormalcameraIdleType_IRONFOTESS AbnormalcameraIdleType = "ironfotess"
	AbnormalcameraIdleType_PRESENTATION_LINKE AbnormalcameraIdleType = "presentation-linke"
	AbnormalcameraIdleType_SPIDER_WEB AbnormalcameraIdleType = "spider-web"
	AbnormalcameraIdleType_STATE_SOCIAL AbnormalcameraIdleType = "state-social"
	AbnormalcameraIdleType_BLOCK4 AbnormalcameraIdleType = "block4"
	AbnormalcameraIdleType_DEAD_DUEL AbnormalcameraIdleType = "dead-duel"
)

func (t *AbnormalcameraIdleType) UnmarshalText(text []byte) error {
	*t = AbnormalcameraIdleType(string(text))
	return nil
}


// AbnormalcameraCameraType 枚举类型定义
type AbnormalcameraCameraType string

const (
	AbnormalcameraCameraType_FORCIBLY_POSE AbnormalcameraCameraType = "forcibly-pose"
	AbnormalcameraCameraType_ZOOM_NEAR_FAR AbnormalcameraCameraType = "zoom-near-far"
)

func (t *AbnormalcameraCameraType) UnmarshalText(text []byte) error {
	*t = AbnormalcameraCameraType(string(text))
	return nil
}

