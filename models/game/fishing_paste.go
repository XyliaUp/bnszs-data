package game

import (
	"bnszs-data/models"
)

// FishingPaste 模型
type FishingPaste struct {
	models.Record
	Id              int16 `bns:"id;key:true;required:true;min:1;max:32767" json:"id" xml:"id,attr"`
	Alias           string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Item            string `bns:"item;required:true;max:0" json:"item" xml:"item,attr"`
	UseAutoFishing  bool `bns:"use-auto-fishing;max:0;default:n" json:"use-auto-fishing" xml:"use-auto-fishing,attr"`
}

// 指定表名
func (FishingPaste) TableName() string {
	return "FishingPasteData.xml"
}

// 指定版本
func (FishingPaste) TableVersion() string {
	return "0.4"
}

