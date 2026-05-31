package game

import (
	"bnszs-data/models"
)

// Guilduniformregistrationquota 模型
type Guilduniformregistrationquota struct {
	models.Record
	IncreaseStep      int8 `bns:"increase-step;key:true;required:true;min:1;max:3" json:"increase-step" xml:"increase-step,attr"`
	PaymentItem       string `bns:"payment-item;max:0" json:"payment-item" xml:"payment-item,attr"`
	PaymentItemCount  int32 `bns:"payment-item-count;default:0" json:"payment-item-count" xml:"payment-item-count,attr"`
}

// 指定表名
func (Guilduniformregistrationquota) TableName() string {
	return "GuilduniformregistrationquotaData.xml"
}

// 指定版本
func (Guilduniformregistrationquota) TableVersion() string {
	return "0.2"
}

