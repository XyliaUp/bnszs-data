package game

import (
	"bnszs-data/models"
)

// Store2 模型
type Store2 struct {
	models.Record
	Id                int64 `bns:"id;key:true;required:true;min:-9223372036854775807;max:9223372036854775807" json:"id" xml:"id,attr"`
	Alias             string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	Publisher         Store2Publisher `bns:"publisher;max:0;default:none" json:"publisher" xml:"publisher,attr"`
	Name2             string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	Icon              models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	NoneSelectedIcon  models.Icon `bns:"none-selected-icon;max:32767" json:"none-selected-icon" xml:"none-selected-icon,attr"`
	Faction           string `bns:"faction;max:0" json:"faction" xml:"faction,attr"`
	Item              []string `bns:"item;repeat:127;max:0" json:"item" xml:"item,attr"`
	BuyPrice          []string `bns:"buy-price;repeat:127;max:0" json:"buy-price" xml:"buy-price,attr"`
}

// 指定表名
func (Store2) TableName() string {
	return "Store2Data.xml"
}

// 指定版本
func (Store2) TableVersion() string {
	return "2.0"
}


// Store2Publisher 枚举类型定义
type Store2Publisher string

const (
	Store2Publisher_NONE Store2Publisher = "NONE"
	Store2Publisher_NCK Store2Publisher = "NCK"
	Store2Publisher_NCA Store2Publisher = "NCA"
	Store2Publisher_NCJ Store2Publisher = "NCJ"
	Store2Publisher_NCT Store2Publisher = "NCT"
	Store2Publisher_INV Store2Publisher = "INV"
	Store2Publisher_TX Store2Publisher = "TX"
	Store2Publisher_NCK_NEO_GOLD Store2Publisher = "NCK_NEO_GOLD"
)

func (t *Store2Publisher) UnmarshalText(text []byte) error {
	*t = Store2Publisher(string(text))
	return nil
}

