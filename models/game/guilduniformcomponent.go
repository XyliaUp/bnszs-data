package game

import (
	"bnszs-data/models"
)

// Guilduniformcomponent 模型
type Guilduniformcomponent struct {
	models.Record
	ParamType           int32 `bns:"param-type;key:true;required:true;min:-2147483647" json:"param-type" xml:"param-type,attr"`
	ParamValue          int32 `bns:"param-value;key:true;required:true;min:-2147483647" json:"param-value" xml:"param-value,attr"`
	ParamTypeCategory   GuilduniformcomponentParamTypeCategory `bns:"param-type-category;max:0" json:"param-type-category" xml:"param-type-category,attr"`
	Name                string `bns:"name;max:0" json:"name" xml:"name,attr"`
	IconTexture         string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex           int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Desc                string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	Order               int32 `bns:"order;required:true;min:-2147483647" json:"order" xml:"order,attr"`
	RequiredGuildLevel  int8 `bns:"required-guild-level;min:1;max:50;default:1" json:"required-guild-level" xml:"required-guild-level,attr"`
	Usable              bool `bns:"usable;max:0;default:y" json:"usable" xml:"usable,attr"`
	RecipeId            string `bns:"recipe-id;required:true;max:0" json:"recipe-id" xml:"recipe-id,attr"`
}

// 指定表名
func (Guilduniformcomponent) TableName() string {
	return "GuilduniformcomponentData.xml"
}

// 指定版本
func (Guilduniformcomponent) TableVersion() string {
	return "0.8"
}


// GuilduniformcomponentParamTypeCategory 枚举类型定义
type GuilduniformcomponentParamTypeCategory string

const (
	GuilduniformcomponentParamTypeCategory_NONE GuilduniformcomponentParamTypeCategory = "none"
	GuilduniformcomponentParamTypeCategory_STYLE GuilduniformcomponentParamTypeCategory = "style"
	GuilduniformcomponentParamTypeCategory_TOP GuilduniformcomponentParamTypeCategory = "top"
	GuilduniformcomponentParamTypeCategory_BOTTOMS GuilduniformcomponentParamTypeCategory = "bottoms"
	GuilduniformcomponentParamTypeCategory_POINT_COLOR GuilduniformcomponentParamTypeCategory = "point-color"
	GuilduniformcomponentParamTypeCategory_FACE GuilduniformcomponentParamTypeCategory = "face"
	GuilduniformcomponentParamTypeCategory_HEAD GuilduniformcomponentParamTypeCategory = "head"
)

func (t *GuilduniformcomponentParamTypeCategory) UnmarshalText(text []byte) error {
	*t = GuilduniformcomponentParamTypeCategory(string(text))
	return nil
}

