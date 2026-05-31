package game

import (
	"bnszs-data/models"
)

// ItemTransformRetryCost 模型
type ItemTransformRetryCost struct {
	models.Record
	Alias                          string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RequiredItemForInstantPayment  []string `bns:"required-item-for-instant-payment;repeat:5;max:0" json:"required-item-for-instant-payment" xml:"required-item-for-instant-payment,attr"`
	MileageRangeMax                []int16 `bns:"mileage-range-max;repeat:5;max:1000;default:0" json:"mileage-range-max" xml:"mileage-range-max,attr"`
}

// 指定表名
func (ItemTransformRetryCost) TableName() string {
	return "ItemTransformRetryCostData.xml"
}

// 指定版本
func (ItemTransformRetryCost) TableVersion() string {
	return "0.1"
}

