package game

import (
	"bnszs-data/models"
)

// WeaponTempered 模型
type WeaponTempered struct {
	models.Record
	WeaponType  WeaponTemperedWeaponType `bns:"weapon-type;key:true;required:true;max:0" json:"weapon-type" xml:"weapon-type,attr"`
	Level       int8 `bns:"level;key:true;required:true;min:1;max:20" json:"level" xml:"level,attr"`
	Show        string `bns:"show;max:100" json:"show" xml:"show,attr"`
}

// 指定表名
func (WeaponTempered) TableName() string {
	return "WeaponTemperedData.xml"
}

// 指定版本
func (WeaponTempered) TableVersion() string {
	return "1.0"
}


// WeaponTemperedWeaponType 枚举类型定义
type WeaponTemperedWeaponType string

const (
	WeaponTemperedWeaponType_NONE WeaponTemperedWeaponType = "none"
	WeaponTemperedWeaponType_BARE_HAND WeaponTemperedWeaponType = "bare-hand"
	WeaponTemperedWeaponType_SWORD WeaponTemperedWeaponType = "sword"
	WeaponTemperedWeaponType_GAUNTLET WeaponTemperedWeaponType = "gauntlet"
	WeaponTemperedWeaponType_AURA_BANGLE WeaponTemperedWeaponType = "aura-bangle"
	WeaponTemperedWeaponType_PISTOL WeaponTemperedWeaponType = "pistol"
	WeaponTemperedWeaponType_RIFLE WeaponTemperedWeaponType = "rifle"
	WeaponTemperedWeaponType_TWO_HANDED_AXE WeaponTemperedWeaponType = "two-handed-axe"
	WeaponTemperedWeaponType_BOW WeaponTemperedWeaponType = "bow"
	WeaponTemperedWeaponType_STAFF WeaponTemperedWeaponType = "staff"
	WeaponTemperedWeaponType_DAGGER WeaponTemperedWeaponType = "dagger"
	WeaponTemperedWeaponType_PET_1 WeaponTemperedWeaponType = "pet-1"
	WeaponTemperedWeaponType_PET_2 WeaponTemperedWeaponType = "pet-2"
	WeaponTemperedWeaponType_GUN WeaponTemperedWeaponType = "gun"
	WeaponTemperedWeaponType_GREAT_SWORD WeaponTemperedWeaponType = "great-sword"
	WeaponTemperedWeaponType_LONG_BOW WeaponTemperedWeaponType = "long-bow"
	WeaponTemperedWeaponType_SPEAR WeaponTemperedWeaponType = "spear"
	WeaponTemperedWeaponType_ORB WeaponTemperedWeaponType = "orb"
	WeaponTemperedWeaponType_DUAL_BLADE WeaponTemperedWeaponType = "dual-blade"
	WeaponTemperedWeaponType_INSTRUMENT WeaponTemperedWeaponType = "instrument"
)

func (t *WeaponTemperedWeaponType) UnmarshalText(text []byte) error {
	*t = WeaponTemperedWeaponType(string(text))
	return nil
}

