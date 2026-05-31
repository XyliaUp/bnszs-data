package game

import (
	"bnszs-data/models"
)

// WorldGroup 模型
type WorldGroup struct {
	models.Record
	Id                 int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	World              []int16 `bns:"world;repeat:10;min:-32768;max:32767;default:0" json:"world" xml:"world,attr"`
	LobbyDesc          string `bns:"lobby-desc;max:0" json:"lobby-desc" xml:"lobby-desc,attr"`
	PlatformType       WorldGroupPlatformType `bns:"platform-type;required:true;max:0;default:normal" json:"platform-type" xml:"platform-type,attr"`
	ContentsType       WorldGroupContentsType `bns:"contents-type;required:true;max:0;default:normal" json:"contents-type" xml:"contents-type,attr"`
	DataPublisherType  string `bns:"data-publisher-type;max:70" json:"data-publisher-type" xml:"data-publisher-type,attr"`
}

// 指定表名
func (WorldGroup) TableName() string {
	return "WorldGroupData.xml"
}

// 指定版本
func (WorldGroup) TableVersion() string {
	return "1.4"
}


// WorldGroupPlatformType 枚举类型定义
type WorldGroupPlatformType string

const (
	WorldGroupPlatformType_NORMAL WorldGroupPlatformType = "normal"
	WorldGroupPlatformType_STEAM WorldGroupPlatformType = "steam"
)

func (t *WorldGroupPlatformType) UnmarshalText(text []byte) error {
	*t = WorldGroupPlatformType(string(text))
	return nil
}


// WorldGroupContentsType 枚举类型定义
type WorldGroupContentsType string

const (
	WorldGroupContentsType_NORMAL WorldGroupContentsType = "normal"
	WorldGroupContentsType_GOLD_SPECIALIZED WorldGroupContentsType = "gold-specialized"
)

func (t *WorldGroupContentsType) UnmarshalText(text []byte) error {
	*t = WorldGroupContentsType(string(text))
	return nil
}

