package game

import (
	"bnszs-data/models"
)

// Guilduniformpreset 模型
type Guilduniformpreset struct {
	models.Record
	Index        int32 `bns:"index;key:true;required:true;min:-2147483647" json:"index" xml:"index,attr"`
	PresetType   GuilduniformpresetPresetType `bns:"preset-type;max:0;default:none" json:"preset-type" xml:"preset-type,attr"`
	Preset       string `bns:"preset;max:0" json:"preset" xml:"preset,attr"`
	Name         string `bns:"name;max:0" json:"name" xml:"name,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Desc         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	Order        int32 `bns:"order;required:true;min:-2147483647" json:"order" xml:"order,attr"`
}

// 指定表名
func (Guilduniformpreset) TableName() string {
	return "GuilduniformpresetData.xml"
}

// 指定版本
func (Guilduniformpreset) TableVersion() string {
	return "0.2"
}


// GuilduniformpresetPresetType 枚举类型定义
type GuilduniformpresetPresetType string

const (
	GuilduniformpresetPresetType_NONE GuilduniformpresetPresetType = "none"
	GuilduniformpresetPresetType_COSTUME GuilduniformpresetPresetType = "costume"
	GuilduniformpresetPresetType_FACE GuilduniformpresetPresetType = "face"
	GuilduniformpresetPresetType_HEAD GuilduniformpresetPresetType = "head"
)

func (t *GuilduniformpresetPresetType) UnmarshalText(text []byte) error {
	*t = GuilduniformpresetPresetType(string(text))
	return nil
}

