package game

import (
	"bnszs-data/models"
)

// Skilldashattribute3 模型
type Skilldashattribute3 struct {
	models.Record
	Alias                               string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	DashType                            Skilldashattribute3DashType `bns:"dash-type;max:0;default:none" json:"dash-type" xml:"dash-type,attr"`
	DashMargin                          models.Distance `bns:"dash-margin;max:5000;default:0" json:"dash-margin" xml:"dash-margin,attr"`
	CalculateDashPositionIncludeRadius  bool `bns:"calculate-dash-position-include-radius;max:0;default:y" json:"calculate-dash-position-include-radius" xml:"calculate-dash-position-include-radius,attr"`
}

// 指定表名
func (Skilldashattribute3) TableName() string {
	return "Skilldashattribute3Data.xml"
}

// 指定版本
func (Skilldashattribute3) TableVersion() string {
	return "0.3"
}


// Skilldashattribute3DashType 枚举类型定义
type Skilldashattribute3DashType string

const (
	Skilldashattribute3DashType_NONE Skilldashattribute3DashType = "none"
	Skilldashattribute3DashType_DASH Skilldashattribute3DashType = "dash"
	Skilldashattribute3DashType_REAR_DASH Skilldashattribute3DashType = "rear-dash"
	Skilldashattribute3DashType_LEFT_DASH Skilldashattribute3DashType = "left-dash"
	Skilldashattribute3DashType_RIGHT_DASH Skilldashattribute3DashType = "right-dash"
	Skilldashattribute3DashType_ZERO_POINT_DASH Skilldashattribute3DashType = "zero-point-dash"
	Skilldashattribute3DashType_POSITION_DASH Skilldashattribute3DashType = "position-dash"
)

func (t *Skilldashattribute3DashType) UnmarshalText(text []byte) error {
	*t = Skilldashattribute3DashType(string(text))
	return nil
}

