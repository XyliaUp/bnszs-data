package game

import (
	"bnszs-data/models"
)

// Ranking2EffectReward 模型
type Ranking2EffectReward struct {
	models.Record
	Id           int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	BuffEffect   string `bns:"buff-effect;max:0" json:"buff-effect" xml:"buff-effect,attr"`
	PartyEffect  string `bns:"party-effect;max:0" json:"party-effect" xml:"party-effect,attr"`
	ZoneEffect   string `bns:"zone-effect;max:0" json:"zone-effect" xml:"zone-effect,attr"`
	FxEffect     string `bns:"fx-effect;max:0" json:"fx-effect" xml:"fx-effect,attr"`
}

// 指定表名
func (Ranking2EffectReward) TableName() string {
	return "Ranking2EffectRewardData.xml"
}

// 指定版本
func (Ranking2EffectReward) TableVersion() string {
	return "1.0"
}

