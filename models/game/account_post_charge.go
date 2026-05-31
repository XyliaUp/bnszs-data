package game

import (
	"bnszs-data/models"
)

// AccountPostCharge 模型
type AccountPostCharge struct {
	models.Record
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ChargeMoney       int32 `bns:"charge-money;max:10000000;default:0" json:"charge-money" xml:"charge-money,attr"`
	ChargeItem        []string `bns:"charge-item;repeat:2;max:0" json:"charge-item" xml:"charge-item,attr"`
	ChargeItemAmount  []int32 `bns:"charge-item-amount;repeat:2;max:100;default:0" json:"charge-item-amount" xml:"charge-item-amount,attr"`
}

// 指定表名
func (AccountPostCharge) TableName() string {
	return "AccountPostChargeData.xml"
}

// 指定版本
func (AccountPostCharge) TableVersion() string {
	return "0.1"
}

