package game

import (
	"bnszs-data/models"
)

// BadgeAppearance 模型
type BadgeAppearance struct {
	models.Record
	Alias               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ApperanceType       BadgeAppearanceApperanceType `bns:"apperance-type;max:0;default:Default" json:"apperance-type" xml:"apperance-type,attr"`
	ItemAlias           string `bns:"item-alias;max:0" json:"item-alias" xml:"item-alias,attr"`
	SetScore            []int32 `bns:"set-score;required:true;repeat:14;min:1;max:30000" json:"set-score" xml:"set-score,attr"`
	ApperanceBeginShow  []string `bns:"apperance-begin-show;repeat:14;max:256" json:"apperance-begin-show" xml:"apperance-begin-show,attr"`
	ApperanceEndShow    []string `bns:"apperance-end-show;repeat:14;max:256" json:"apperance-end-show" xml:"apperance-end-show,attr"`
}

// 指定表名
func (BadgeAppearance) TableName() string {
	return "BadgeAppearanceData.xml"
}

// 指定版本
func (BadgeAppearance) TableVersion() string {
	return "0.5"
}


// BadgeAppearanceApperanceType 枚举类型定义
type BadgeAppearanceApperanceType string

const (
	BadgeAppearanceApperanceType_DEFAULT BadgeAppearanceApperanceType = "Default"
	BadgeAppearanceApperanceType_ITEM BadgeAppearanceApperanceType = "Item"
)

func (t *BadgeAppearanceApperanceType) UnmarshalText(text []byte) error {
	*t = BadgeAppearanceApperanceType(string(text))
	return nil
}

