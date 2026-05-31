package game

import (
	"bnszs-data/models"
)

// ContentsReset 模型
type ContentsReset struct {
	models.Record
	Id                   int32 `bns:"id;key:true;required:true;min:1" json:"id" xml:"id,attr"`
	Alias                string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ResetTarget          string `bns:"reset-target;required:true;max:0" json:"reset-target" xml:"reset-target,attr"`
	ResetMoney           int32 `bns:"reset-money;default:0" json:"reset-money" xml:"reset-money,attr"`
	ResetItem            []string `bns:"reset-item;repeat:4;max:0" json:"reset-item" xml:"reset-item,attr"`
	ResetItemCount       []int8 `bns:"reset-item-count;repeat:4;max:127;default:0" json:"reset-item-count" xml:"reset-item-count,attr"`
	Quota                string `bns:"quota;max:0" json:"quota" xml:"quota,attr"`
	MaxUnbindCount       int8 `bns:"max-unbind-count;max:100;default:0" json:"max-unbind-count" xml:"max-unbind-count,attr"`
	QuotaRechargeAmount  int64 `bns:"quota-recharge-amount;min:-9223372036854775807;max:9223372036854775807;default:0" json:"quota-recharge-amount" xml:"quota-recharge-amount,attr"`
}

// 指定表名
func (ContentsReset) TableName() string {
	return "ContentsResetData.xml"
}

// 指定版本
func (ContentsReset) TableVersion() string {
	return "4.0"
}

