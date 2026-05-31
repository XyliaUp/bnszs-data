package game

import (
	"bnszs-data/models"
)

// Store 模型
type Store struct {
	models.Record
	Id                 int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias              string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Faction            string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	SellRate           int16 `bns:"sell-rate;required:true;min:1;max:10000" json:"sell-rate" xml:"sell-rate,attr"`
	BuyRate            int16 `bns:"buy-rate;required:true;min:1;max:10000" json:"buy-rate" xml:"buy-rate,attr"`
	ResellRate         int16 `bns:"resell-rate;required:true;min:1;max:10000" json:"resell-rate" xml:"resell-rate,attr"`
	Item               []string `bns:"item;repeat:100;max:0" json:"item" xml:"item,attr"`
	FactionReputation  []int16 `bns:"faction-reputation;repeat:100;min:-32768;max:32767;default:0" json:"faction-reputation" xml:"faction-reputation,attr"`
	FactionLevel       []int16 `bns:"faction-level;repeat:100;min:-32768;max:32767;default:0" json:"faction-level" xml:"faction-level,attr"`
}

// 指定表名
func (Store) TableName() string {
	return "StoreData.xml"
}

// 指定版本
func (Store) TableVersion() string {
	return "0.8"
}

