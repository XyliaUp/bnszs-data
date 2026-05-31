package game

import (
	"bnszs-data/models"
)

// Soulmaskset 模型
type Soulmaskset struct {
	models.Record
	SoulMaskId1                   int8 `bns:"soul-mask-id-1;key:true;required:true;max:127" json:"soul-mask-id-1" xml:"soul-mask-id-1,attr"`
	SoulMaskId2                   int8 `bns:"soul-mask-id-2;key:true;required:true;max:127" json:"soul-mask-id-2" xml:"soul-mask-id-2,attr"`
	Alias                         string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RunSpeed                      int16 `bns:"run-speed;min:109;max:200;default:109" json:"run-speed" xml:"run-speed,attr"`
	UseVehicle                    bool `bns:"use-vehicle;required:true;max:0" json:"use-vehicle" xml:"use-vehicle,attr"`
	SoulmaskType                  SoulmasksetSoulmaskType `bns:"soulmask-type;max:0;default:normal" json:"soulmask-type" xml:"soulmask-type,attr"`
	KunMesh                       string `bns:"kun-mesh;max:256" json:"kun-mesh" xml:"kun-mesh,attr"`
	GonMaleMesh                   string `bns:"gon-male-mesh;max:256" json:"gon-male-mesh" xml:"gon-male-mesh,attr"`
	GonFemaleMesh                 string `bns:"gon-female-mesh;max:256" json:"gon-female-mesh" xml:"gon-female-mesh,attr"`
	LynMaleMesh                   string `bns:"lyn-male-mesh;max:256" json:"lyn-male-mesh" xml:"lyn-male-mesh,attr"`
	LynFemaleMesh                 string `bns:"lyn-female-mesh;max:256" json:"lyn-female-mesh" xml:"lyn-female-mesh,attr"`
	JinMaleMesh                   string `bns:"jin-male-mesh;max:256" json:"jin-male-mesh" xml:"jin-male-mesh,attr"`
	JinFemaleMesh                 string `bns:"jin-female-mesh;max:256" json:"jin-female-mesh" xml:"jin-female-mesh,attr"`
	KunMeshCol                    []string `bns:"kun-mesh-col;repeat:3;max:256" json:"kun-mesh-col" xml:"kun-mesh-col,attr"`
	GonMaleMeshCol                []string `bns:"gon-male-mesh-col;repeat:3;max:256" json:"gon-male-mesh-col" xml:"gon-male-mesh-col,attr"`
	GonFemaleMeshCol              []string `bns:"gon-female-mesh-col;repeat:3;max:256" json:"gon-female-mesh-col" xml:"gon-female-mesh-col,attr"`
	LynMaleMeshCol                []string `bns:"lyn-male-mesh-col;repeat:3;max:256" json:"lyn-male-mesh-col" xml:"lyn-male-mesh-col,attr"`
	LynFemaleMeshCol              []string `bns:"lyn-female-mesh-col;repeat:3;max:256" json:"lyn-female-mesh-col" xml:"lyn-female-mesh-col,attr"`
	JinMaleMeshCol                []string `bns:"jin-male-mesh-col;repeat:3;max:256" json:"jin-male-mesh-col" xml:"jin-male-mesh-col,attr"`
	JinFemaleMeshCol              []string `bns:"jin-female-mesh-col;repeat:3;max:256" json:"jin-female-mesh-col" xml:"jin-female-mesh-col,attr"`
	KunAccessoryMesh              string `bns:"kun-accessory-mesh;max:256" json:"kun-accessory-mesh" xml:"kun-accessory-mesh,attr"`
	GonMaleAccessoryMesh          string `bns:"gon-male-accessory-mesh;max:256" json:"gon-male-accessory-mesh" xml:"gon-male-accessory-mesh,attr"`
	GonFemaleAccessoryMesh        string `bns:"gon-female-accessory-mesh;max:256" json:"gon-female-accessory-mesh" xml:"gon-female-accessory-mesh,attr"`
	LynMaleAccessoryMesh          string `bns:"lyn-male-accessory-mesh;max:256" json:"lyn-male-accessory-mesh" xml:"lyn-male-accessory-mesh,attr"`
	LynFemaleAccessoryMesh        string `bns:"lyn-female-accessory-mesh;max:256" json:"lyn-female-accessory-mesh" xml:"lyn-female-accessory-mesh,attr"`
	JinMaleAccessoryMesh          string `bns:"jin-male-accessory-mesh;max:256" json:"jin-male-accessory-mesh" xml:"jin-male-accessory-mesh,attr"`
	JinFemaleAccessoryMesh        string `bns:"jin-female-accessory-mesh;max:256" json:"jin-female-accessory-mesh" xml:"jin-female-accessory-mesh,attr"`
	KunAccessoryMeshCol           []string `bns:"kun-accessory-mesh-col;repeat:3;max:256" json:"kun-accessory-mesh-col" xml:"kun-accessory-mesh-col,attr"`
	GonMaleAccessoryMeshCol       []string `bns:"gon-male-accessory-mesh-col;repeat:3;max:256" json:"gon-male-accessory-mesh-col" xml:"gon-male-accessory-mesh-col,attr"`
	GonFemaleAccessoryMeshCol     []string `bns:"gon-female-accessory-mesh-col;repeat:3;max:256" json:"gon-female-accessory-mesh-col" xml:"gon-female-accessory-mesh-col,attr"`
	LynMaleAccessoryMeshCol       []string `bns:"lyn-male-accessory-mesh-col;repeat:3;max:256" json:"lyn-male-accessory-mesh-col" xml:"lyn-male-accessory-mesh-col,attr"`
	LynFemaleAccessoryMeshCol     []string `bns:"lyn-female-accessory-mesh-col;repeat:3;max:256" json:"lyn-female-accessory-mesh-col" xml:"lyn-female-accessory-mesh-col,attr"`
	JinMaleAccessoryMeshCol       []string `bns:"jin-male-accessory-mesh-col;repeat:3;max:256" json:"jin-male-accessory-mesh-col" xml:"jin-male-accessory-mesh-col,attr"`
	JinFemaleAccessoryMeshCol     []string `bns:"jin-female-accessory-mesh-col;repeat:3;max:256" json:"jin-female-accessory-mesh-col" xml:"jin-female-accessory-mesh-col,attr"`
	IsAccessorySkelHair           bool `bns:"is-accessory-skel-hair;max:0;default:n" json:"is-accessory-skel-hair" xml:"is-accessory-skel-hair,attr"`
	ContextScript                 string `bns:"context-script;max:0" json:"context-script" xml:"context-script,attr"`
	TransformAppearance           string `bns:"transform-appearance;max:0" json:"transform-appearance" xml:"transform-appearance,attr"`
	TransformAnimset              string `bns:"transform-animset;max:256" json:"transform-animset" xml:"transform-animset,attr"`
	TransformEquipHandAppearance  string `bns:"transform-equip_hand_appearance;max:0" json:"transform-equip_hand_appearance" xml:"transform-equip_hand_appearance,attr"`
	TransformJob                  models.JobSeq `bns:"transform-job;max:0;default:job-none" json:"transform-job" xml:"transform-job,attr"`
	TransformWeaponType           SoulmasksetTransformWeaponType `bns:"transform-weapon-type;max:0;default:none" json:"transform-weapon-type" xml:"transform-weapon-type,attr"`
	TransformStance               models.StanceSeq `bns:"transform-stance;max:0;default:stance-none" json:"transform-stance" xml:"transform-stance,attr"`
	UiShowJobTargetIndicator      bool `bns:"ui-show-job-target-indicator;max:0;default:n" json:"ui-show-job-target-indicator" xml:"ui-show-job-target-indicator,attr"`
	UiShowJobStyleGauge           bool `bns:"ui-show-job-style-gauge;max:0;default:n" json:"ui-show-job-style-gauge" xml:"ui-show-job-style-gauge,attr"`
	TransformAppearanceJin        string `bns:"transform-appearance-jin;max:0" json:"transform-appearance-jin" xml:"transform-appearance-jin,attr"`
	TransformAppearanceGon        string `bns:"transform-appearance-gon;max:0" json:"transform-appearance-gon" xml:"transform-appearance-gon,attr"`
	TransformAppearanceKun        string `bns:"transform-appearance-kun;max:0" json:"transform-appearance-kun" xml:"transform-appearance-kun,attr"`
	IsRaceTransformAppearance     bool `bns:"is-race-transform-appearance;max:0;default:n" json:"is-race-transform-appearance" xml:"is-race-transform-appearance,attr"`
	IsUseGrocery                  bool `bns:"is-use-grocery;max:0;default:y" json:"is-use-grocery" xml:"is-use-grocery,attr"`
	IsUseEquipedSkill             bool `bns:"is-use-equiped-skill;max:0;default:y" json:"is-use-equiped-skill" xml:"is-use-equiped-skill,attr"`
	IsShowPet                     bool `bns:"is-show-pet;max:0;default:y" json:"is-show-pet" xml:"is-show-pet,attr"`
	IsUseEnv                      bool `bns:"is-use-env;max:0;default:y" json:"is-use-env" xml:"is-use-env,attr"`
	IsUseFieldItem                bool `bns:"is-use-field-item;max:0;default:y" json:"is-use-field-item" xml:"is-use-field-item,attr"`
	HideHair                      bool `bns:"hide-hair;max:0;default:n" json:"hide-hair" xml:"hide-hair,attr"`
}

// 指定表名
func (Soulmaskset) TableName() string {
	return "SoulmasksetData.xml"
}

// 指定版本
func (Soulmaskset) TableVersion() string {
	return "0.7"
}


// SoulmasksetSoulmaskType 枚举类型定义
type SoulmasksetSoulmaskType string

const (
	SoulmasksetSoulmaskType_NORMAL SoulmasksetSoulmaskType = "normal"
	SoulmasksetSoulmaskType_TRANSFORM SoulmasksetSoulmaskType = "transform"
)

func (t *SoulmasksetSoulmaskType) UnmarshalText(text []byte) error {
	*t = SoulmasksetSoulmaskType(string(text))
	return nil
}


// SoulmasksetTransformWeaponType 枚举类型定义
type SoulmasksetTransformWeaponType string

const (
	SoulmasksetTransformWeaponType_NONE SoulmasksetTransformWeaponType = "none"
	SoulmasksetTransformWeaponType_BARE_HAND SoulmasksetTransformWeaponType = "bare-hand"
	SoulmasksetTransformWeaponType_SWORD SoulmasksetTransformWeaponType = "sword"
	SoulmasksetTransformWeaponType_GAUNTLET SoulmasksetTransformWeaponType = "gauntlet"
	SoulmasksetTransformWeaponType_AURA_BANGLE SoulmasksetTransformWeaponType = "aura-bangle"
	SoulmasksetTransformWeaponType_PISTOL SoulmasksetTransformWeaponType = "pistol"
	SoulmasksetTransformWeaponType_RIFLE SoulmasksetTransformWeaponType = "rifle"
	SoulmasksetTransformWeaponType_TWO_HANDED_AXE SoulmasksetTransformWeaponType = "two-handed-axe"
	SoulmasksetTransformWeaponType_BOW SoulmasksetTransformWeaponType = "bow"
	SoulmasksetTransformWeaponType_STAFF SoulmasksetTransformWeaponType = "staff"
	SoulmasksetTransformWeaponType_DAGGER SoulmasksetTransformWeaponType = "dagger"
	SoulmasksetTransformWeaponType_PET_1 SoulmasksetTransformWeaponType = "pet-1"
	SoulmasksetTransformWeaponType_PET_2 SoulmasksetTransformWeaponType = "pet-2"
	SoulmasksetTransformWeaponType_GUN SoulmasksetTransformWeaponType = "gun"
	SoulmasksetTransformWeaponType_GREAT_SWORD SoulmasksetTransformWeaponType = "great-sword"
	SoulmasksetTransformWeaponType_LONG_BOW SoulmasksetTransformWeaponType = "long-bow"
	SoulmasksetTransformWeaponType_SPEAR SoulmasksetTransformWeaponType = "spear"
	SoulmasksetTransformWeaponType_ORB SoulmasksetTransformWeaponType = "orb"
	SoulmasksetTransformWeaponType_DUAL_BLADE SoulmasksetTransformWeaponType = "dual-blade"
	SoulmasksetTransformWeaponType_INSTRUMENT SoulmasksetTransformWeaponType = "instrument"
)

func (t *SoulmasksetTransformWeaponType) UnmarshalText(text []byte) error {
	*t = SoulmasksetTransformWeaponType(string(text))
	return nil
}

