package game

import (
	"bnszs-data/models"
)

// EnergyPoint 模型
type EnergyPoint struct {
	models.Record
	Id                              int8 `bns:"id;key:true;required:true;min:1;max:1" json:"id" xml:"id,attr"`
	EnableEnergyPoint               bool `bns:"enable-energy-point;required:true;max:0" json:"enable-energy-point" xml:"enable-energy-point,attr"`
	RatioOfPointToExp               int16 `bns:"ratio-of-point-to-exp;min:1;max:10000;default:100" json:"ratio-of-point-to-exp" xml:"ratio-of-point-to-exp,attr"`
	AcquiredMaxEnergyPoint          int32 `bns:"acquired-max-energy-point;required:true;max:2000000" json:"acquired-max-energy-point" xml:"acquired-max-energy-point,attr"`
	AcquiredMaxEnergyMultiplePoint  int32 `bns:"acquired-max-energy-multiple-point;required:true;max:2000000" json:"acquired-max-energy-multiple-point" xml:"acquired-max-energy-multiple-point,attr"`
	MultipleValue                   []int8 `bns:"multiple-value;repeat:8;max:63;default:0" json:"multiple-value" xml:"multiple-value,attr"`
	MultipleValueHidden             int64 `bns:"multiple-value-hidden;min:-9223372036854775807;max:9223372036854775807" json:"multiple-value-hidden" xml:"multiple-value-hidden,attr"`
	AdditionalEffect                string `bns:"additional-effect;max:0" json:"additional-effect" xml:"additional-effect,attr"`
	ResetHour                       int8 `bns:"reset-hour;max:23;default:0" json:"reset-hour" xml:"reset-hour,attr"`
	RewardCount                     int8 `bns:"reward-count;required:true;min:1;max:127" json:"reward-count" xml:"reward-count,attr"`
	Reward                          []string `bns:"reward;repeat:127;max:0" json:"reward" xml:"reward,attr"`
	GoodsstoreSearchItem            string `bns:"goodsstore-search-item;max:0" json:"goodsstore-search-item" xml:"goodsstore-search-item,attr"`
}

// 指定表名
func (EnergyPoint) TableName() string {
	return "EnergyPointData.xml"
}

// 指定版本
func (EnergyPoint) TableVersion() string {
	return "0.2"
}

