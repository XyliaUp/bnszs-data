package game

import (
	"bnszs-data/models"
)

// Weapongemslot 模型
type Weapongemslot struct {
	models.Record
	Level                            int8 `bns:"level;key:true;required:true;min:3;max:7" json:"level" xml:"level,attr"`
	DeleteSlotConsumeItem            []string `bns:"delete-slot-consume-item;repeat:4;max:0" json:"delete-slot-consume-item" xml:"delete-slot-consume-item,attr"`
	DeleteSlotConsumeItemStackCount  []int16 `bns:"delete-slot-consume-item-stack-count;repeat:4;max:1000;default:0" json:"delete-slot-consume-item-stack-count" xml:"delete-slot-consume-item-stack-count,attr"`
}

// 指定表名
func (Weapongemslot) TableName() string {
	return "WeapongemslotData.xml"
}

// 指定版本
func (Weapongemslot) TableVersion() string {
	return "0.2"
}

