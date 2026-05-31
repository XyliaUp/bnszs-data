package game

import (
	"bnszs-data/models"
)

// Skillsystematizationgroup 模型
type Skillsystematizationgroup struct {
	models.Record
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Name                 string `bns:"name;max:70" json:"name" xml:"name,attr"`
	Name2                string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Description          string `bns:"description;max:0" json:"description" xml:"description,attr"`
	SortNo               int8 `bns:"sort-no;min:-128;max:127;default:0" json:"sort-no" xml:"sort-no,attr"`
	UseBookmark          bool `bns:"use-bookmark;max:0;default:n" json:"use-bookmark" xml:"use-bookmark,attr"`
	BookmarkDescription  string `bns:"bookmark-description;max:0" json:"bookmark-description" xml:"bookmark-description,attr"`
	CategoryIconText     []string `bns:"category-icon-text;repeat:2;max:100" json:"category-icon-text" xml:"category-icon-text,attr"`
	TrainIconText        []string `bns:"train-icon-text;repeat:2;max:100" json:"train-icon-text" xml:"train-icon-text,attr"`
	IconTexture          string `bns:"icon-texture;max:0" json:"icon-texture" xml:"icon-texture,attr"`
	IconIndex            int16 `bns:"icon-index;min:-32768;max:32767;default:0" json:"icon-index" xml:"icon-index,attr"`
	TooltipDescription   string `bns:"tooltip-description;max:0" json:"tooltip-description" xml:"tooltip-description,attr"`
}

// 指定表名
func (Skillsystematizationgroup) TableName() string {
	return "SkillsystematizationgroupData.xml"
}

// 指定版本
func (Skillsystematizationgroup) TableVersion() string {
	return "0.3"
}

