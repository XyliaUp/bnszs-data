package game

import (
	"bnszs-data/models"
)

// Fielditem 模型
type Fielditem struct {
	models.Record
	Id                           int32 `bns:"id;key:true;required:true;min:-2147483647;max:65535" json:"id" xml:"id,attr"`
	Alias                        string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	RemainDuration               string `bns:"remain-duration;required:true" json:"remain-duration" xml:"remain-duration,attr"`
	PickupRadius                 models.Distance `bns:"pickup-radius;max:5000;default:0" json:"pickup-radius" xml:"pickup-radius,attr"`
	PickupDuration               string `bns:"pickup-duration;required:true" json:"pickup-duration" xml:"pickup-duration,attr"`
	PutdownDuration              string `bns:"putdown-duration;required:true" json:"putdown-duration" xml:"putdown-duration,attr"`
	EquipEffect                  []string `bns:"equip-effect;repeat:4;max:0" json:"equip-effect" xml:"equip-effect,attr"`
	NotChangeCreatePos           bool `bns:"not-change-create-pos;max:0;default:n" json:"not-change-create-pos" xml:"not-change-create-pos,attr"`
	ParryEvent                   FielditemParryEvent `bns:"parry-event;max:0;default:none" json:"parry-event" xml:"parry-event,attr"`
	AcquireQuest                 string `bns:"acquire-quest;max:0" json:"acquire-quest" xml:"acquire-quest,attr"`
	ForwardingTypes              FielditemForwardingTypes `bns:"forwarding-types;max:0" json:"forwarding-types" xml:"forwarding-types,attr"`
	Quests                       string `bns:"quests;max:0" json:"quests" xml:"quests,attr"`
	Missions                     int8 `bns:"missions;min:-128;max:127" json:"missions" xml:"missions,attr"`
	Cases                        int8 `bns:"cases;min:-128;max:127" json:"cases" xml:"cases,attr"`
	CaseSubtypes                 int16 `bns:"case-subtypes;min:-32768;max:32767" json:"case-subtypes" xml:"case-subtypes,attr"`
	UseCount                     int16 `bns:"use-count;min:1;max:10000;default:1" json:"use-count" xml:"use-count,attr"`
	UseSkill3                    []string `bns:"use-skill3;required:true;repeat:4;max:0" json:"use-skill3" xml:"use-skill3,attr"`
	ConsumeUseCount              []int16 `bns:"consume-use-count;repeat:4;min:1;max:10000;default:1" json:"consume-use-count" xml:"consume-use-count,attr"`
	ThrowSkill3                  string `bns:"throw-skill3;required:true;max:0" json:"throw-skill3" xml:"throw-skill3,attr"`
	InitActivated                bool `bns:"init-activated;max:0;default:n" json:"init-activated" xml:"init-activated,attr"`
	ExplosionTime                string `bns:"explosion-time;required:true" json:"explosion-time" xml:"explosion-time,attr"`
	TargetRadius                 models.Distance `bns:"target-radius;required:true;max:320000" json:"target-radius" xml:"target-radius,attr"`
	TargetDecal                  string `bns:"target-decal;max:256" json:"target-decal" xml:"target-decal,attr"`
	TargetState                  FielditemTargetState `bns:"target-state;max:0;default:all" json:"target-state" xml:"target-state,attr"`
	InvokeEffect                 []string `bns:"invoke-effect;repeat:4;max:0" json:"invoke-effect" xml:"invoke-effect,attr"`
	ChangeActivatorByKiller      bool `bns:"change-activator-by-killer;max:0;default:n" json:"change-activator-by-killer" xml:"change-activator-by-killer,attr"`
	TargetFirstFilter            []string `bns:"target-first-filter;repeat:4;max:0" json:"target-first-filter" xml:"target-first-filter,attr"`
	TargetSecondFilter           []string `bns:"target-second-filter;repeat:4;max:0" json:"target-second-filter" xml:"target-second-filter,attr"`
	FirstEffect                  []string `bns:"first-effect;repeat:4;max:0" json:"first-effect" xml:"first-effect,attr"`
	SecondEffect                 []string `bns:"second-effect;repeat:4;max:0" json:"second-effect" xml:"second-effect,attr"`
	ActivatedEffect              bool `bns:"activated-effect;max:0;default:n" json:"activated-effect" xml:"activated-effect,attr"`
	ActivateShow                 []string `bns:"activate-show;repeat:3;max:256" json:"activate-show" xml:"activate-show,attr"`
	ActivateParticle             string `bns:"activate-particle;max:256" json:"activate-particle" xml:"activate-particle,attr"`
	ActivateParticleDuration     string `bns:"activate-particle-duration;required:true" json:"activate-particle-duration" xml:"activate-particle-duration,attr"`
	ActivateParticleAttatchBone  string `bns:"activate-particle-attatch-bone;max:50" json:"activate-particle-attatch-bone" xml:"activate-particle-attatch-bone,attr"`
	ThrowTarget                  bool `bns:"throw-target;max:0;default:n" json:"throw-target" xml:"throw-target,attr"`
	Name2                        string `bns:"name2;max:0" json:"name2" xml:"name2,attr"`
	MeshId                       string `bns:"mesh-id;max:256" json:"mesh-id" xml:"mesh-id,attr"`
	MeshCol                      string `bns:"mesh-col;max:256" json:"mesh-col" xml:"mesh-col,attr"`
	AnimsetName                  string `bns:"animset-name;max:256" json:"animset-name" xml:"animset-name,attr"`
	Moveanim                     string `bns:"moveanim;max:0" json:"moveanim" xml:"moveanim,attr"`
	GrabBone                     string `bns:"grab-bone;max:50" json:"grab-bone" xml:"grab-bone,attr"`
	PickUp                       string `bns:"pick-up;max:60" json:"pick-up" xml:"pick-up,attr"`
	PutDown                      string `bns:"put-down;max:60" json:"put-down" xml:"put-down,attr"`
	ThrowItem                    string `bns:"throw-item;max:60" json:"throw-item" xml:"throw-item,attr"`
	AttachTime                   string `bns:"attach-time;max:10000;default:1000" json:"attach-time" xml:"attach-time,attr"`
	DetachTime                   string `bns:"detach-time;max:10000;default:1000" json:"detach-time" xml:"detach-time,attr"`
	ThrowDetachTime              string `bns:"throw-detach-time;max:10000;default:100" json:"throw-detach-time" xml:"throw-detach-time,attr"`
	ThrowBone                    string `bns:"throw-bone;max:50" json:"throw-bone" xml:"throw-bone,attr"`
	Randing                      bool `bns:"randing;max:0;default:n" json:"randing" xml:"randing,attr"`
	ThrowStraight                bool `bns:"throw-straight;max:0;default:n" json:"throw-straight" xml:"throw-straight,attr"`
	GadgetStay                   string `bns:"gadget-stay;max:60" json:"gadget-stay" xml:"gadget-stay,attr"`
	GadgetPickupIdle             string `bns:"gadget-pickup-idle;max:60" json:"gadget-pickup-idle" xml:"gadget-pickup-idle,attr"`
	GadgetPutdownStart           string `bns:"gadget-putdown-start;max:60" json:"gadget-putdown-start" xml:"gadget-putdown-start,attr"`
	GadgetPickupStart            string `bns:"gadget-pickup-start;max:60" json:"gadget-pickup-start" xml:"gadget-pickup-start,attr"`
	GadgetThrownStart            string `bns:"gadget-thrown-start;max:60" json:"gadget-thrown-start" xml:"gadget-thrown-start,attr"`
	GadgetThrownParticle         string `bns:"gadget-thrown-particle;max:60" json:"gadget-thrown-particle" xml:"gadget-thrown-particle,attr"`
	GadgetLanding                string `bns:"gadget-landing;max:60" json:"gadget-landing" xml:"gadget-landing,attr"`
	ActionName2                  string `bns:"action-name2;max:0" json:"action-name2" xml:"action-name2,attr"`
	ActionDesc2                  string `bns:"action-desc2;max:0" json:"action-desc2" xml:"action-desc2,attr"`
	DropActionName               string `bns:"drop-action-name;max:0" json:"drop-action-name" xml:"drop-action-name,attr"`
	DropActionDesc               string `bns:"drop-action-desc;max:0" json:"drop-action-desc" xml:"drop-action-desc,attr"`
	Description2                 string `bns:"description2;max:0" json:"description2" xml:"description2,attr"`
	GadgetDropanim               string `bns:"gadget-dropanim;max:60" json:"gadget-dropanim" xml:"gadget-dropanim,attr"`
	GadgetPutdownShow            string `bns:"gadget-putdown-show;max:256" json:"gadget-putdown-show" xml:"gadget-putdown-show,attr"`
	ThrowPresentation            bool `bns:"throw-presentation;max:0;default:y" json:"throw-presentation" xml:"throw-presentation,attr"`
	Prefix                       string `bns:"prefix;max:60" json:"prefix" xml:"prefix,attr"`
	GadgetDecomposeShowdata      string `bns:"gadget-decompose-showdata;max:256" json:"gadget-decompose-showdata" xml:"gadget-decompose-showdata,attr"`
	GadgetConsumeShowdata        string `bns:"gadget-consume-showdata;max:256" json:"gadget-consume-showdata" xml:"gadget-consume-showdata,attr"`
	GadgetConsumeInHandShowdata  string `bns:"gadget-consume-in-hand-showdata;max:256" json:"gadget-consume-in-hand-showdata" xml:"gadget-consume-in-hand-showdata,attr"`
	GhostMode                    bool `bns:"ghost-mode;max:0;default:n" json:"ghost-mode" xml:"ghost-mode,attr"`
}

// 指定表名
func (Fielditem) TableName() string {
	return "FielditemData.xml"
}

// 指定版本
func (Fielditem) TableVersion() string {
	return "1.0"
}


// FielditemParryEvent 枚举类型定义
type FielditemParryEvent string

const (
	FielditemParryEvent_NONE FielditemParryEvent = "none"
	FielditemParryEvent_DECREASE_USE_COUNT FielditemParryEvent = "decrease-use-count"
)

func (t *FielditemParryEvent) UnmarshalText(text []byte) error {
	*t = FielditemParryEvent(string(text))
	return nil
}


// FielditemForwardingTypes 枚举类型定义
type FielditemForwardingTypes string

const (
	FielditemForwardingTypes_PROGRESS_MISSION FielditemForwardingTypes = "progress-mission"
	FielditemForwardingTypes_ACQUIRE_QUEST FielditemForwardingTypes = "acquire-quest"
	FielditemForwardingTypes_SKILL_TARGET FielditemForwardingTypes = "skill-target"
	FielditemForwardingTypes_MISSION_STEP_ROLLBACK FielditemForwardingTypes = "mission-step-rollback"
)

func (t *FielditemForwardingTypes) UnmarshalText(text []byte) error {
	*t = FielditemForwardingTypes(string(text))
	return nil
}


// FielditemTargetState 枚举类型定义
type FielditemTargetState string

const (
	FielditemTargetState_ALL FielditemTargetState = "all"
	FielditemTargetState_FRIEND FielditemTargetState = "friend"
	FielditemTargetState_ENEMY FielditemTargetState = "enemy"
	FielditemTargetState_MY_PARTY FielditemTargetState = "my-party"
	FielditemTargetState_MY_TEAM FielditemTargetState = "my-team"
)

func (t *FielditemTargetState) UnmarshalText(text []byte) error {
	*t = FielditemTargetState(string(text))
	return nil
}

