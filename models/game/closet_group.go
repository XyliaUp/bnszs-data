package game

import (
	"bnszs-data/models"
)

// ClosetGroup 模型
type ClosetGroup struct {
	models.Record
	Id                             int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Category                       ClosetGroupCategory `bns:"category;max:0;default:none" json:"category" xml:"category,attr"`
	SortNo                         int16 `bns:"sort-no;min:-32768;max:32767;default:0" json:"sort-no" xml:"sort-no,attr"`
	ChargeOfItemForInstantPayment  string `bns:"charge-of-item-for-instant-payment;max:0" json:"charge-of-item-for-instant-payment" xml:"charge-of-item-for-instant-payment,attr"`
	ItemToBePaid                   string `bns:"item-to-be-paid;max:0" json:"item-to-be-paid" xml:"item-to-be-paid,attr"`
	CheckEquipCharacteristics      bool `bns:"check-equip-characteristics;max:0;default:true" json:"check-equip-characteristics" xml:"check-equip-characteristics,attr"`
}

// 指定表名
func (ClosetGroup) TableName() string {
	return "ClosetGroupData.xml"
}

// 指定版本
func (ClosetGroup) TableVersion() string {
	return "2.1"
}


// ClosetGroupCategory 枚举类型定义
type ClosetGroupCategory string

const (
	ClosetGroupCategory_NONE ClosetGroupCategory = "none"
	ClosetGroupCategory_CUSTOM ClosetGroupCategory = "custom"
	ClosetGroupCategory_JERYOUNG ClosetGroupCategory = "jeryoung"
	ClosetGroupCategory_DAESANAK ClosetGroupCategory = "daesanak"
	ClosetGroupCategory_SUWAL ClosetGroupCategory = "suwal"
	ClosetGroupCategory_BAEKCHUNG ClosetGroupCategory = "baekchung"
	ClosetGroupCategory_GEONWON ClosetGroupCategory = "geonwon"
	ClosetGroupCategory_SEOROCK ClosetGroupCategory = "seorock"
	ClosetGroupCategory_SEONGYE ClosetGroupCategory = "seongye"
	ClosetGroupCategory_NORTHLAND_EAST ClosetGroupCategory = "northland-east"
	ClosetGroupCategory_NPC_TRADE ClosetGroupCategory = "npc-trade"
	ClosetGroupCategory_TRANSFORM ClosetGroupCategory = "transform"
	ClosetGroupCategory_EVENT ClosetGroupCategory = "event"
	ClosetGroupCategory_SHOP ClosetGroupCategory = "shop"
	ClosetGroupCategory_FACTION ClosetGroupCategory = "faction"
	ClosetGroupCategory_ETC ClosetGroupCategory = "etc"
	ClosetGroupCategory_CASHSHOP ClosetGroupCategory = "cashshop"
	ClosetGroupCategory_INGAMESHOP ClosetGroupCategory = "ingameshop"
	ClosetGroupCategory_YONGYUENSHOP ClosetGroupCategory = "yongyuenshop"
	ClosetGroupCategory_FASHIONISTA ClosetGroupCategory = "fashionista"
	ClosetGroupCategory_UNUSABLE ClosetGroupCategory = "unusable"
)

func (t *ClosetGroupCategory) UnmarshalText(text []byte) error {
	*t = ClosetGroupCategory(string(text))
	return nil
}

