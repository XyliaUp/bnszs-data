package game

import (
	"bnszs-data/models"
)

// Skillstyle 模型
type Skillstyle struct {
	models.Record
	Id                            int16 `bns:"id;key:true;required:true;min:-32768;max:32767" json:"id" xml:"id,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	SkillIconSymbolImageset       string `bns:"skill-icon-symbol-imageset;max:256" json:"skill-icon-symbol-imageset" xml:"skill-icon-symbol-imageset,attr"`
	SmallSkillIconSymbolImageset  string `bns:"small-skill-icon-symbol-imageset;max:256" json:"small-skill-icon-symbol-imageset" xml:"small-skill-icon-symbol-imageset,attr"`
	SkillTooltipSymbolImageset    string `bns:"skill-tooltip-symbol-imageset;max:256" json:"skill-tooltip-symbol-imageset" xml:"skill-tooltip-symbol-imageset,attr"`
	SkillTooltipSymbolText        string `bns:"skill-tooltip-symbol-text;max:0" json:"skill-tooltip-symbol-text" xml:"skill-tooltip-symbol-text,attr"`
}

// 指定表名
func (Skillstyle) TableName() string {
	return "SkillstyleData.xml"
}

// 指定版本
func (Skillstyle) TableVersion() string {
	return "0.2"
}

