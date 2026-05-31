package game

import (
	"bnszs-data/models"
)

// Guildbenefit 模型
type Guildbenefit struct {
	models.Record
	BenefitId    int16 `bns:"benefit-id;key:true;required:true;min:1;max:3000" json:"benefit-id" xml:"benefit-id,attr"`
	Duration     int32 `bns:"duration;key:true;max:94608000;default:0" json:"duration" xml:"duration,attr"`
	BenefitType  GuildbenefitBenefitType `bns:"benefit-type;max:0" json:"benefit-type" xml:"benefit-type,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name2        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Desc         string `bns:"desc;max:0" json:"desc" xml:"desc,attr"`
	IconTexture  string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex    int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	Order        int16 `bns:"order;required:true;min:-32768;max:32767" json:"order" xml:"order,attr"`
	GuildLevel   int16 `bns:"guild-level;max:255;default:0" json:"guild-level" xml:"guild-level,attr"`
	Money        int32 `bns:"money;max:20000000000;default:0" json:"money" xml:"money,attr"`
	Item         []string `bns:"item;repeat:5;max:0" json:"item" xml:"item,attr"`
	ItemCount    []int32 `bns:"item-count;repeat:5;min:-2147483647;default:0" json:"item-count" xml:"item-count,attr"`
	GuildPoint   int32 `bns:"guild-point;max:20000000000;default:0" json:"guild-point" xml:"guild-point,attr"`
}

// 指定表名
func (Guildbenefit) TableName() string {
	return "GuildbenefitData.xml"
}

// 指定版本
func (Guildbenefit) TableVersion() string {
	return "0.4"
}


// GuildbenefitBenefitType 枚举类型定义
type GuildbenefitBenefitType string

const (
	GuildbenefitBenefitType_NONE GuildbenefitBenefitType = "none"
	GuildbenefitBenefitType_ABILITY_SET GuildbenefitBenefitType = "ability-set"
	GuildbenefitBenefitType_REWARD_SET GuildbenefitBenefitType = "reward-set"
)

func (t *GuildbenefitBenefitType) UnmarshalText(text []byte) error {
	*t = GuildbenefitBenefitType(string(text))
	return nil
}

