package game

import (
	"bnszs-data/models"
)

// WeaponGemSlot 武器宝石槽模型
type WeaponGemSlot struct {
	models.Record
	Level                           int8     `json:"level" xml:"level,attr"`                                                               // level
	DeleteSlotConsumeItem           []string `json:"delete-slot-consume-item" xml:"delete-slot-consume-item,attr"`                         // delete-slot-consume-item (repeat="4", ref="item")
	DeleteSlotConsumeItemStackCount []int16  `json:"delete-slot-consume-item-stack-count" xml:"delete-slot-consume-item-stack-count,attr"` // delete-slot-consume-item-stack-count (repeat="4")
}

// TableName 指定表名
func (WeaponGemSlot) TableName() string {
	return "WeaponGemSlotData.xml"
}
