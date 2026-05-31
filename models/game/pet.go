package game

import (
	"bnszs-data/models"
)

// Pet 模型
type Pet struct {
	models.Record
	Alias                   string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	MeshName                string `bns:"mesh-name;max:256" json:"mesh-name" xml:"mesh-name,attr"`
	MeshScale               float32 `bns:"mesh-scale;max:0;default:1.0" json:"mesh-scale" xml:"mesh-scale,attr"`
	MaterialName            []string `bns:"material-name;repeat:3;max:256" json:"material-name" xml:"material-name,attr"`
	AnimSetName             string `bns:"anim-set-name;max:256" json:"anim-set-name" xml:"anim-set-name,attr"`
	AnimTreeName            string `bns:"anim-tree-name;max:256" json:"anim-tree-name" xml:"anim-tree-name,attr"`
	CasterSpawnShow         string `bns:"caster-spawn-show;max:256" json:"caster-spawn-show" xml:"caster-spawn-show,attr"`
	CasterDespawnShow       string `bns:"caster-despawn-show;max:256" json:"caster-despawn-show" xml:"caster-despawn-show,attr"`
	IdleAnim                string `bns:"idle-anim;max:128" json:"idle-anim" xml:"idle-anim,attr"`
	CombatIdleAnim          string `bns:"combat-idle-anim;max:128" json:"combat-idle-anim" xml:"combat-idle-anim,attr"`
	SpawnShow               string `bns:"spawn-show;max:256" json:"spawn-show" xml:"spawn-show,attr"`
	EffectShow              string `bns:"effect-show;max:256" json:"effect-show" xml:"effect-show,attr"`
	DespawnShow             string `bns:"despawn-show;max:256" json:"despawn-show" xml:"despawn-show,attr"`
	FoodShow                string `bns:"food-show;max:256" json:"food-show" xml:"food-show,attr"`
	SoulGemSkillCastShow    string `bns:"soul-gem-skill-cast-show;max:256" json:"soul-gem-skill-cast-show" xml:"soul-gem-skill-cast-show,attr"`
	SoulGemSkillFinishShow  string `bns:"soul-gem-skill-finish-show;max:256" json:"soul-gem-skill-finish-show" xml:"soul-gem-skill-finish-show,attr"`
	SoulGemSkillId          []int32 `bns:"soul-gem-skill-id;repeat:30;min:-2147483647;default:0" json:"soul-gem-skill-id" xml:"soul-gem-skill-id,attr"`
}

// 指定表名
func (Pet) TableName() string {
	return "PetData.xml"
}

// 指定版本
func (Pet) TableVersion() string {
	return "0.9"
}

