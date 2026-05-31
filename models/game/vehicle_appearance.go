package game

import (
	"bnszs-data/models"
)

// VehicleAppearance 模型
type VehicleAppearance struct {
	models.Record
	Alias                       string `bns:"alias;required:true;max:128" json:"alias" xml:"alias,attr"`
	AnimSetName                 string `bns:"anim-set-name;max:256" json:"anim-set-name" xml:"anim-set-name,attr"`
	RiderAnimSetName            string `bns:"rider-anim-set-name;max:256" json:"rider-anim-set-name" xml:"rider-anim-set-name,attr"`
	AnimTreeName                string `bns:"anim-tree-name;max:256" json:"anim-tree-name" xml:"anim-tree-name,attr"`
	MeshName                    string `bns:"mesh-name;max:256" json:"mesh-name" xml:"mesh-name,attr"`
	MaterialName                []string `bns:"material-name;repeat:5;max:256" json:"material-name" xml:"material-name,attr"`
	PhysicAsset                 string `bns:"physic-asset;max:256" json:"physic-asset" xml:"physic-asset,attr"`
	RideShowName                string `bns:"ride-show-name;max:256" json:"ride-show-name" xml:"ride-show-name,attr"`
	GetoffShowName              string `bns:"getoff-show-name;max:256" json:"getoff-show-name" xml:"getoff-show-name,attr"`
	CancelShowName              string `bns:"cancel-show-name;max:256" json:"cancel-show-name" xml:"cancel-show-name,attr"`
	MoveVehicleIdle             string `bns:"move-vehicle-idle;max:60" json:"move-vehicle-idle" xml:"move-vehicle-idle,attr"`
	AttachRiderBone             string `bns:"attach-rider-bone;max:60" json:"attach-rider-bone" xml:"attach-rider-bone,attr"`
	AttachVehicleSocket         string `bns:"attach-vehicle-socket;max:60" json:"attach-vehicle-socket" xml:"attach-vehicle-socket,attr"`
	StandIdle                   string `bns:"stand-idle;max:0" json:"stand-idle" xml:"stand-idle,attr"`
	EffectShow                  string `bns:"effect-show;max:256" json:"effect-show" xml:"effect-show,attr"`
	FootPrintType               VehicleAppearanceFootPrintType `bns:"foot-print-type;max:0;default:none" json:"foot-print-type" xml:"foot-print-type,attr"`
	PreviewMeshZoomOutValue     float32 `bns:"preview-mesh-zoom-out-value;max:0;default:2" json:"preview-mesh-zoom-out-value" xml:"preview-mesh-zoom-out-value,attr"`
	PreviewMeshLightBrightness  float32 `bns:"preview-mesh-light-brightness;max:0;default:60" json:"preview-mesh-light-brightness" xml:"preview-mesh-light-brightness,attr"`
}

// 指定表名
func (VehicleAppearance) TableName() string {
	return "VehicleAppearanceData.xml"
}

// 指定版本
func (VehicleAppearance) TableVersion() string {
	return "0.8"
}


// VehicleAppearanceFootPrintType 枚举类型定义
type VehicleAppearanceFootPrintType string

const (
	VehicleAppearanceFootPrintType_NONE VehicleAppearanceFootPrintType = "none"
	VehicleAppearanceFootPrintType_TWO_LEGGED VehicleAppearanceFootPrintType = "two-legged"
	VehicleAppearanceFootPrintType_FOUR_LEGGED VehicleAppearanceFootPrintType = "four-legged"
)

func (t *VehicleAppearanceFootPrintType) UnmarshalText(text []byte) error {
	*t = VehicleAppearanceFootPrintType(string(text))
	return nil
}

