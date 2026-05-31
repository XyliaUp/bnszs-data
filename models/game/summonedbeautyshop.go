package game

import (
	"bnszs-data/models"
)

// Summonedbeautyshop 模型
type Summonedbeautyshop struct {
	models.Record
	Alias       string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	BeautyItem  []string `bns:"beauty-item;repeat:120;max:0" json:"beauty-item" xml:"beauty-item,attr"`
	SellRate    int16 `bns:"sell-rate;required:true;min:1;max:10000" json:"sell-rate" xml:"sell-rate,attr"`
}

// 指定表名
func (Summonedbeautyshop) TableName() string {
	return "SummonedbeautyshopData.xml"
}

// 指定版本
func (Summonedbeautyshop) TableVersion() string {
	return "0.1"
}

