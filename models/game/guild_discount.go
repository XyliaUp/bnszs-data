package game

import (
	"bnszs-data/models"
)

// GuildDiscount 模型
type GuildDiscount struct {
	models.Record
	Alias                                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ItemGrowth                            int8 `bns:"item-growth;max:100;default:0" json:"item-growth" xml:"item-growth,attr"`
	ItemAwakening                         int8 `bns:"item-awakening;max:100;default:0" json:"item-awakening" xml:"item-awakening,attr"`
	WeaponTranform                        int8 `bns:"weapon-tranform;max:100;default:0" json:"weapon-tranform" xml:"weapon-tranform,attr"`
	AccessoryTranform                     int8 `bns:"accessory-tranform;max:100;default:0" json:"accessory-tranform" xml:"accessory-tranform,attr"`
	WeaponGemTranform                     int8 `bns:"weapon-gem-tranform;max:100;default:0" json:"weapon-gem-tranform" xml:"weapon-gem-tranform,attr"`
	PetGemTranform                        int8 `bns:"pet-gem-tranform;max:100;default:0" json:"pet-gem-tranform" xml:"pet-gem-tranform,attr"`
	PostChargeDiscountRate                int8 `bns:"post-charge-discount-rate;max:100;default:0" json:"post-charge-discount-rate" xml:"post-charge-discount-rate,attr"`
	PostChargeDiscountMax                 int32 `bns:"post-charge-discount-max;max:2000000000;default:0" json:"post-charge-discount-max" xml:"post-charge-discount-max,attr"`
	DetachWeaponGemMoneyCostDiscountRate  int8 `bns:"detach-weapon-gem-money-cost-discount-rate;max:100;default:0" json:"detach-weapon-gem-money-cost-discount-rate" xml:"detach-weapon-gem-money-cost-discount-rate,attr"`
	PurifyItemDiscountRate                int8 `bns:"purify-item-discount-rate;max:100;default:0" json:"purify-item-discount-rate" xml:"purify-item-discount-rate,attr"`
	ItemImprove                           int8 `bns:"item-improve;max:100;default:0" json:"item-improve" xml:"item-improve,attr"`
}

// 指定表名
func (GuildDiscount) TableName() string {
	return "GuildDiscountData.xml"
}

// 指定版本
func (GuildDiscount) TableVersion() string {
	return "2.0"
}

