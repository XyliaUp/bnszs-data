package game

import (
	"bnszs-data/models"
)

// Commonanim 模型
type Commonanim struct {
	models.Record
	AnimType  CommonanimAnimType `bns:"anim-type;key:true;required:true;max:0" json:"anim-type" xml:"anim-type,attr"`
	AnimName  string `bns:"anim-name;max:128" json:"anim-name" xml:"anim-name,attr"`
}

// 指定表名
func (Commonanim) TableName() string {
	return "CommonanimData.xml"
}

// 指定版本
func (Commonanim) TableVersion() string {
	return "0.5"
}


// CommonanimAnimType 枚举类型定义
type CommonanimAnimType string

const (
	CommonanimAnimType_DEAD CommonanimAnimType = "dead"
	CommonanimAnimType_DIE CommonanimAnimType = "die"
	CommonanimAnimType_LOOT CommonanimAnimType = "loot"
	CommonanimAnimType_MOUNT_LINKER CommonanimAnimType = "mount_linker"
	CommonanimAnimType_MOUNT_LINKEE CommonanimAnimType = "mount_linkee"
	CommonanimAnimType_INHALATION_LINKER CommonanimAnimType = "inhalation_linker"
	CommonanimAnimType_INHALATION_LINKEE CommonanimAnimType = "inhalation_linkee"
)

func (t *CommonanimAnimType) UnmarshalText(text []byte) error {
	*t = CommonanimAnimType(string(text))
	return nil
}

