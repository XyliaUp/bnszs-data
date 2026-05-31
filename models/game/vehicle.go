package game

import (
	"bnszs-data/models"
)

// Vehicle 模型
type Vehicle struct {
	models.Record
	Id                    int32 `bns:"id;key:true;required:true;min:-2147483647;max:30000" json:"id" xml:"id,attr"`
	Alias                 string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	VehicleSpeed          int16 `bns:"vehicle-speed;required:true;max:1000" json:"vehicle-speed" xml:"vehicle-speed,attr"`
	SprintSpeed           int32 `bns:"sprint-speed;required:true;min:-2147483647" json:"sprint-speed" xml:"sprint-speed,attr"`
	GlideSpeed            int32 `bns:"glide-speed;required:true;min:-2147483647" json:"glide-speed" xml:"glide-speed,attr"`
	BoostSpeed            int32 `bns:"boost-speed;required:true;min:-2147483647" json:"boost-speed" xml:"boost-speed,attr"`
	TurnRate              int32 `bns:"turn-rate;required:true;min:-2147483647" json:"turn-rate" xml:"turn-rate,attr"`
	JumpHeight            int32 `bns:"jump-height;required:true;min:-2147483647" json:"jump-height" xml:"jump-height,attr"`
	JumpRunHeight         int32 `bns:"jump-run-height;required:true;min:-2147483647" json:"jump-run-height" xml:"jump-run-height,attr"`
	JumpSprintHeight      int32 `bns:"jump-sprint-height;required:true;min:-2147483647" json:"jump-sprint-height" xml:"jump-sprint-height,attr"`
	RidingActionDuration  int32 `bns:"riding-action-duration;required:true;min:-2147483647" json:"riding-action-duration" xml:"riding-action-duration,attr"`
	Appearance            string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
	ContextScript         string `bns:"context-script;max:0" json:"context-script" xml:"context-script,attr"`
	DisableMoveType       VehicleDisableMoveType `bns:"disable-move-type;repeat:8;max:0;default:none" json:"disable-move-type" xml:"disable-move-type,attr"`
	Group                 int32 `bns:"group;min:-2147483647;default:0" json:"group" xml:"group,attr"`
	Level                 int32 `bns:"level;min:-2147483647;default:0" json:"level" xml:"level,attr"`
	Item                  string `bns:"item;max:0" json:"item" xml:"item,attr"`
}

// 指定表名
func (Vehicle) TableName() string {
	return "VehicleData.xml"
}

// 指定版本
func (Vehicle) TableVersion() string {
	return "4.0"
}


// VehicleDisableMoveType 枚举类型定义
type VehicleDisableMoveType string

const (
	VehicleDisableMoveType_HYPER VehicleDisableMoveType = "hyper"
	VehicleDisableMoveType_SPRINT VehicleDisableMoveType = "sprint"
	VehicleDisableMoveType_DRIFT VehicleDisableMoveType = "drift"
	VehicleDisableMoveType_BOOST VehicleDisableMoveType = "boost"
	VehicleDisableMoveType_DIVE VehicleDisableMoveType = "dive"
	VehicleDisableMoveType_WALL_MOVE VehicleDisableMoveType = "wall-move"
	VehicleDisableMoveType_EVENT_JUMP VehicleDisableMoveType = "event-jump"
	VehicleDisableMoveType_ROCKET_JUMP VehicleDisableMoveType = "rocket-jump"
	VehicleDisableMoveType_GLIDE VehicleDisableMoveType = "glide"
	VehicleDisableMoveType_NONE VehicleDisableMoveType = "none"
)

func (t *VehicleDisableMoveType) UnmarshalText(text []byte) error {
	*t = VehicleDisableMoveType(string(text))
	return nil
}

