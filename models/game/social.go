package game

import (
	"bnszs-data/models"
)

// Social 模型
type Social struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Duration             string `bns:"duration;min:100;max:60000;default:1000" json:"duration" xml:"duration,attr"`
	BalloonText          string `bns:"balloon-text;max:0" json:"balloon-text" xml:"balloon-text,attr"`
	VoiceSync            bool `bns:"voice-sync;max:0;default:n" json:"voice-sync" xml:"voice-sync,attr"`
	Show                 string `bns:"show;max:256" json:"show" xml:"show,attr"`
	BalloonDuration      string `bns:"balloon-duration;min:-2147483647;max:10000;default:0" json:"balloon-duration" xml:"balloon-duration,attr"`
	KismetStartTime      string `bns:"kismet-start-time;max:60000;default:0" json:"kismet-start-time" xml:"kismet-start-time,attr"`
	Kismet               string `bns:"kismet;max:256" json:"kismet" xml:"kismet,attr"`
	Rotate               SocialRotate `bns:"rotate;max:0;default:keep" json:"rotate" xml:"rotate,attr"`
	SpawnCinematic       string `bns:"spawn-cinematic;max:0" json:"spawn-cinematic" xml:"spawn-cinematic,attr"`
	Message              string `bns:"message;max:0" json:"message" xml:"message,attr"`
	MessageTargetType    SocialMessageTargetType `bns:"message-target-type;max:0;default:none" json:"message-target-type" xml:"message-target-type,attr"`
	MessageContentsType  SocialMessageContentsType `bns:"message-contents-type;max:0;default:none" json:"message-contents-type" xml:"message-contents-type,attr"`
}

// 指定表名
func (Social) TableName() string {
	return "SocialData.xml"
}

// 指定版本
func (Social) TableVersion() string {
	return "0.25"
}


// SocialRotate 枚举类型定义
type SocialRotate string

const (
	SocialRotate_KEEP SocialRotate = "keep"
	SocialRotate_SERVER_YAW SocialRotate = "server-yaw"
	SocialRotate_TOPLAYER SocialRotate = "toplayer"
)

func (t *SocialRotate) UnmarshalText(text []byte) error {
	*t = SocialRotate(string(text))
	return nil
}


// SocialMessageTargetType 枚举类型定义
type SocialMessageTargetType string

const (
	SocialMessageTargetType_NONE SocialMessageTargetType = "none"
	SocialMessageTargetType_ACTIVATED_FACTION_1 SocialMessageTargetType = "activated-faction-1"
	SocialMessageTargetType_ACTIVATED_FACTION_2 SocialMessageTargetType = "activated-faction-2"
)

func (t *SocialMessageTargetType) UnmarshalText(text []byte) error {
	*t = SocialMessageTargetType(string(text))
	return nil
}


// SocialMessageContentsType 枚举类型定义
type SocialMessageContentsType string

const (
	SocialMessageContentsType_NONE SocialMessageContentsType = "none"
	SocialMessageContentsType_FACTION_STAGE_IN_VOLUME SocialMessageContentsType = "faction-stage-in-volume"
)

func (t *SocialMessageContentsType) UnmarshalText(text []byte) error {
	*t = SocialMessageContentsType(string(text))
	return nil
}

