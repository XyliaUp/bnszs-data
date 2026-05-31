package game

import (
	"bnszs-data/models"
)

// Attendance 模型
type Attendance struct {
	models.Record
	Id                                     int32 `bns:"id;key:true;required:true;min:-2147483647" json:"id" xml:"id,attr"`
	Alias                                  string `bns:"alias;required:true;max:70" json:"alias" xml:"alias,attr"`
	ServerType                             AttendanceServerType `bns:"server-type;max:0;default:none" json:"server-type" xml:"server-type,attr"`
	BackgroundTexture                      string `bns:"background-texture;required:true;max:100" json:"background-texture" xml:"background-texture,attr"`
	BackgroundSubTexture                   string `bns:"background-sub-texture;max:100" json:"background-sub-texture" xml:"background-sub-texture,attr"`
	BackgroundTextureWidth                 int16 `bns:"background-texture-width;required:true;min:16;max:2048" json:"background-texture-width" xml:"background-texture-width,attr"`
	BackgroundTextureHeight                int16 `bns:"background-texture-height;required:true;min:16;max:2048" json:"background-texture-height" xml:"background-texture-height,attr"`
	SlotIndex                              []int16 `bns:"slot-index;repeat:120;min:-32768;max:32767;default:0" json:"slot-index" xml:"slot-index,attr"`
	SlotOffsetX                            float32 `bns:"slot-offset-x;max:0;default:0" json:"slot-offset-x" xml:"slot-offset-x,attr"`
	SlotOffsetY                            float32 `bns:"slot-offset-y;max:0;default:0" json:"slot-offset-y" xml:"slot-offset-y,attr"`
	SlotColumnCount                        int16 `bns:"slot-column-count;min:-32768;max:32767;default:1" json:"slot-column-count" xml:"slot-column-count,attr"`
	SlotGapX                               float32 `bns:"slot-gap-x;max:0;default:0" json:"slot-gap-x" xml:"slot-gap-x,attr"`
	SlotGapY                               float32 `bns:"slot-gap-y;max:0;default:0" json:"slot-gap-y" xml:"slot-gap-y,attr"`
	PlayerUnitImageset                     string `bns:"player-unit-imageset;max:100" json:"player-unit-imageset" xml:"player-unit-imageset,attr"`
	PlayerUnitShowDuration                 float32 `bns:"player-unit-show-duration;max:0;default:0" json:"player-unit-show-duration" xml:"player-unit-show-duration,attr"`
	PlayerUnitHideDuration                 float32 `bns:"player-unit-hide-duration;max:0;default:0" json:"player-unit-hide-duration" xml:"player-unit-hide-duration,attr"`
	RewardAlphaAnimationShowDuration       float32 `bns:"reward-alpha-animation-show-duration;max:0;default:0" json:"reward-alpha-animation-show-duration" xml:"reward-alpha-animation-show-duration,attr"`
	RewardAlphaAnimationHideDuration       float32 `bns:"reward-alpha-animation-hide-duration;max:0;default:0" json:"reward-alpha-animation-hide-duration" xml:"reward-alpha-animation-hide-duration,attr"`
	RewardShowDuration                     float32 `bns:"reward-show-duration;max:0;default:0" json:"reward-show-duration" xml:"reward-show-duration,attr"`
	RewardHideDuration                     float32 `bns:"reward-hide-duration;max:0;default:0" json:"reward-hide-duration" xml:"reward-hide-duration,attr"`
	RewardShowSoundRef                     string `bns:"reward-show-sound-ref;max:100" json:"reward-show-sound-ref" xml:"reward-show-sound-ref,attr"`
	RewardShowIconForeParticleRef          string `bns:"reward-show-icon-fore-particle-ref;max:100" json:"reward-show-icon-fore-particle-ref" xml:"reward-show-icon-fore-particle-ref,attr"`
	RewardShowIconForeParticleScale        float32 `bns:"reward-show-icon-fore-particle-scale;max:0;default:0" json:"reward-show-icon-fore-particle-scale" xml:"reward-show-icon-fore-particle-scale,attr"`
	RewardShowIconBackParticleRef          string `bns:"reward-show-icon-back-particle-ref;max:100" json:"reward-show-icon-back-particle-ref" xml:"reward-show-icon-back-particle-ref,attr"`
	RewardShowIconBackParticleScale        float32 `bns:"reward-show-icon-back-particle-scale;max:0;default:0" json:"reward-show-icon-back-particle-scale" xml:"reward-show-icon-back-particle-scale,attr"`
	RewardChanceUiActionRef                string `bns:"reward-chance-ui-action-ref;max:100" json:"reward-chance-ui-action-ref" xml:"reward-chance-ui-action-ref,attr"`
	RewardChanceUiActionDuration           float32 `bns:"reward-chance-ui-action-duration;max:0;default:0" json:"reward-chance-ui-action-duration" xml:"reward-chance-ui-action-duration,attr"`
	RewardChanceResultIconParticleRef      string `bns:"reward-chance-result-icon-particle-ref;max:100" json:"reward-chance-result-icon-particle-ref" xml:"reward-chance-result-icon-particle-ref,attr"`
	RewardChanceResultShowDuration         float32 `bns:"reward-chance-result-show-duration;max:0;default:0" json:"reward-chance-result-show-duration" xml:"reward-chance-result-show-duration,attr"`
	RewardChanceResultSoundRef             string `bns:"reward-chance-result-sound-ref;max:100" json:"reward-chance-result-sound-ref" xml:"reward-chance-result-sound-ref,attr"`
	FinishRewardShowDuration               float32 `bns:"finish-reward-show-duration;max:0;default:0" json:"finish-reward-show-duration" xml:"finish-reward-show-duration,attr"`
	FinishRewardHideDuration               float32 `bns:"finish-reward-hide-duration;max:0;default:0" json:"finish-reward-hide-duration" xml:"finish-reward-hide-duration,attr"`
	FinishRewardShowSoundRef               string `bns:"finish-reward-show-sound-ref;max:100" json:"finish-reward-show-sound-ref" xml:"finish-reward-show-sound-ref,attr"`
	FinishRewardShowIconForeParticleRef    string `bns:"finish-reward-show-icon-fore-particle-ref;max:100" json:"finish-reward-show-icon-fore-particle-ref" xml:"finish-reward-show-icon-fore-particle-ref,attr"`
	FinishRewardShowIconForeParticleScale  float32 `bns:"finish-reward-show-icon-fore-particle-scale;max:0;default:0" json:"finish-reward-show-icon-fore-particle-scale" xml:"finish-reward-show-icon-fore-particle-scale,attr"`
	FinishRewardShowIconBackParticleRef    string `bns:"finish-reward-show-icon-back-particle-ref;max:100" json:"finish-reward-show-icon-back-particle-ref" xml:"finish-reward-show-icon-back-particle-ref,attr"`
	FinishRewardShowIconBackParticleScale  float32 `bns:"finish-reward-show-icon-back-particle-scale;max:0;default:0" json:"finish-reward-show-icon-back-particle-scale" xml:"finish-reward-show-icon-back-particle-scale,attr"`
	CanAttendParticleRef                   string `bns:"can-attend-particle-ref;max:100" json:"can-attend-particle-ref" xml:"can-attend-particle-ref,attr"`
	CanAttendParticleScale                 float32 `bns:"can-attend-particle-scale;max:0;default:0" json:"can-attend-particle-scale" xml:"can-attend-particle-scale,attr"`
	GoalIconFrontParticleRef               string `bns:"goal-icon-front-particle-ref;max:100" json:"goal-icon-front-particle-ref" xml:"goal-icon-front-particle-ref,attr"`
	GoalIconBackParticleRef                string `bns:"goal-icon-back-particle-ref;max:100" json:"goal-icon-back-particle-ref" xml:"goal-icon-back-particle-ref,attr"`
	BackgroundParticleRef                  string `bns:"background-particle-ref;max:100" json:"background-particle-ref" xml:"background-particle-ref,attr"`
	BackgroundParticleScale                float32 `bns:"background-particle-scale;max:0;default:0" json:"background-particle-scale" xml:"background-particle-scale,attr"`
	AttendanceBoardGame                    AttendanceBoardGame `bns:"board-game" json:"board-game" xml:"board-game"`
	AttendanceContinualBoardGame           AttendanceContinualBoardGame `bns:"continual-board-game" json:"continual-board-game" xml:"continual-board-game"`
}

// 指定表名
func (Attendance) TableName() string {
	return "AttendanceData.xml"
}

// 指定版本
func (Attendance) TableVersion() string {
	return "0.14"
}


// AttendanceServerType 枚举类型定义
type AttendanceServerType string

const (
	AttendanceServerType_NONE AttendanceServerType = "none"
	AttendanceServerType_NCK_NEO_GOLD AttendanceServerType = "nck_neo_gold"
)

func (t *AttendanceServerType) UnmarshalText(text []byte) error {
	*t = AttendanceServerType(string(text))
	return nil
}


// AttendanceBoardGame 子结构
type AttendanceBoardGame struct {
	DiceBoardBackgroundImageset   string `bns:"dice-board-background-imageset;max:100" json:"dice-board-background-imageset" xml:"dice-board-background-imageset,attr"`
	RollDice1ParticleRef          string `bns:"roll-dice-1-particle-ref;max:100" json:"roll-dice-1-particle-ref" xml:"roll-dice-1-particle-ref,attr"`
	RollDice2ParticleRef          string `bns:"roll-dice-2-particle-ref;max:100" json:"roll-dice-2-particle-ref" xml:"roll-dice-2-particle-ref,attr"`
	RollDice3ParticleRef          string `bns:"roll-dice-3-particle-ref;max:100" json:"roll-dice-3-particle-ref" xml:"roll-dice-3-particle-ref,attr"`
	RollDice4ParticleRef          string `bns:"roll-dice-4-particle-ref;max:100" json:"roll-dice-4-particle-ref" xml:"roll-dice-4-particle-ref,attr"`
	RollDice5ParticleRef          string `bns:"roll-dice-5-particle-ref;max:100" json:"roll-dice-5-particle-ref" xml:"roll-dice-5-particle-ref,attr"`
	RollDice6ParticleRef          string `bns:"roll-dice-6-particle-ref;max:100" json:"roll-dice-6-particle-ref" xml:"roll-dice-6-particle-ref,attr"`
	RollDice7ParticleRef          string `bns:"roll-dice-7-particle-ref;max:100" json:"roll-dice-7-particle-ref" xml:"roll-dice-7-particle-ref,attr"`
	RollDice8ParticleRef          string `bns:"roll-dice-8-particle-ref;max:100" json:"roll-dice-8-particle-ref" xml:"roll-dice-8-particle-ref,attr"`
	RollDice9ParticleRef          string `bns:"roll-dice-9-particle-ref;max:100" json:"roll-dice-9-particle-ref" xml:"roll-dice-9-particle-ref,attr"`
	RollDice10ParticleRef         string `bns:"roll-dice-10-particle-ref;max:100" json:"roll-dice-10-particle-ref" xml:"roll-dice-10-particle-ref,attr"`
	RollDiceParticleScale         float32 `bns:"roll-dice-particle-scale;max:0;default:0" json:"roll-dice-particle-scale" xml:"roll-dice-particle-scale,attr"`
	RollDiceParticleDuration      float32 `bns:"roll-dice-particle-duration;max:0;default:0" json:"roll-dice-particle-duration" xml:"roll-dice-particle-duration,attr"`
	RollDiceParticleOffsetX       float32 `bns:"roll-dice-particle-offset-x;max:0;default:0" json:"roll-dice-particle-offset-x" xml:"roll-dice-particle-offset-x,attr"`
	RollDiceParticleOffsetY       float32 `bns:"roll-dice-particle-offset-y;max:0;default:0" json:"roll-dice-particle-offset-y" xml:"roll-dice-particle-offset-y,attr"`
	RollDiceSoundRef              string `bns:"roll-dice-sound-ref;max:100" json:"roll-dice-sound-ref" xml:"roll-dice-sound-ref,attr"`
	RollDice1SoundRef             string `bns:"roll-dice-1-sound-ref;max:100" json:"roll-dice-1-sound-ref" xml:"roll-dice-1-sound-ref,attr"`
	RollDice2SoundRef             string `bns:"roll-dice-2-sound-ref;max:100" json:"roll-dice-2-sound-ref" xml:"roll-dice-2-sound-ref,attr"`
	RollDice3SoundRef             string `bns:"roll-dice-3-sound-ref;max:100" json:"roll-dice-3-sound-ref" xml:"roll-dice-3-sound-ref,attr"`
	RollDice4SoundRef             string `bns:"roll-dice-4-sound-ref;max:100" json:"roll-dice-4-sound-ref" xml:"roll-dice-4-sound-ref,attr"`
	RollDice5SoundRef             string `bns:"roll-dice-5-sound-ref;max:100" json:"roll-dice-5-sound-ref" xml:"roll-dice-5-sound-ref,attr"`
	RollDice6SoundRef             string `bns:"roll-dice-6-sound-ref;max:100" json:"roll-dice-6-sound-ref" xml:"roll-dice-6-sound-ref,attr"`
	RollDice7SoundRef             string `bns:"roll-dice-7-sound-ref;max:100" json:"roll-dice-7-sound-ref" xml:"roll-dice-7-sound-ref,attr"`
	RollDice8SoundRef             string `bns:"roll-dice-8-sound-ref;max:100" json:"roll-dice-8-sound-ref" xml:"roll-dice-8-sound-ref,attr"`
	RollDice9SoundRef             string `bns:"roll-dice-9-sound-ref;max:100" json:"roll-dice-9-sound-ref" xml:"roll-dice-9-sound-ref,attr"`
	RollDice10SoundRef            string `bns:"roll-dice-10-sound-ref;max:100" json:"roll-dice-10-sound-ref" xml:"roll-dice-10-sound-ref,attr"`
	ResultDice1ParticleRef        string `bns:"result-dice-1-particle-ref;max:100" json:"result-dice-1-particle-ref" xml:"result-dice-1-particle-ref,attr"`
	ResultDice2ParticleRef        string `bns:"result-dice-2-particle-ref;max:100" json:"result-dice-2-particle-ref" xml:"result-dice-2-particle-ref,attr"`
	ResultDice3ParticleRef        string `bns:"result-dice-3-particle-ref;max:100" json:"result-dice-3-particle-ref" xml:"result-dice-3-particle-ref,attr"`
	ResultDice4ParticleRef        string `bns:"result-dice-4-particle-ref;max:100" json:"result-dice-4-particle-ref" xml:"result-dice-4-particle-ref,attr"`
	ResultDice5ParticleRef        string `bns:"result-dice-5-particle-ref;max:100" json:"result-dice-5-particle-ref" xml:"result-dice-5-particle-ref,attr"`
	ResultDice6ParticleRef        string `bns:"result-dice-6-particle-ref;max:100" json:"result-dice-6-particle-ref" xml:"result-dice-6-particle-ref,attr"`
	ResultDice7ParticleRef        string `bns:"result-dice-7-particle-ref;max:100" json:"result-dice-7-particle-ref" xml:"result-dice-7-particle-ref,attr"`
	ResultDice8ParticleRef        string `bns:"result-dice-8-particle-ref;max:100" json:"result-dice-8-particle-ref" xml:"result-dice-8-particle-ref,attr"`
	ResultDice9ParticleRef        string `bns:"result-dice-9-particle-ref;max:100" json:"result-dice-9-particle-ref" xml:"result-dice-9-particle-ref,attr"`
	ResultDice10ParticleRef       string `bns:"result-dice-10-particle-ref;max:100" json:"result-dice-10-particle-ref" xml:"result-dice-10-particle-ref,attr"`
	ResultDiceParticleScale       float32 `bns:"result-dice-particle-scale;max:0;default:0" json:"result-dice-particle-scale" xml:"result-dice-particle-scale,attr"`
	ResultDiceParticleStartDelay  float32 `bns:"result-dice-particle-start-delay;max:0;default:0" json:"result-dice-particle-start-delay" xml:"result-dice-particle-start-delay,attr"`
	ResultDiceSoundRef            string `bns:"result-dice-sound-ref;max:100" json:"result-dice-sound-ref" xml:"result-dice-sound-ref,attr"`
	ResultDice1SoundRef           string `bns:"result-dice-1-sound-ref;max:100" json:"result-dice-1-sound-ref" xml:"result-dice-1-sound-ref,attr"`
	ResultDice2SoundRef           string `bns:"result-dice-2-sound-ref;max:100" json:"result-dice-2-sound-ref" xml:"result-dice-2-sound-ref,attr"`
	ResultDice3SoundRef           string `bns:"result-dice-3-sound-ref;max:100" json:"result-dice-3-sound-ref" xml:"result-dice-3-sound-ref,attr"`
	ResultDice4SoundRef           string `bns:"result-dice-4-sound-ref;max:100" json:"result-dice-4-sound-ref" xml:"result-dice-4-sound-ref,attr"`
	ResultDice5SoundRef           string `bns:"result-dice-5-sound-ref;max:100" json:"result-dice-5-sound-ref" xml:"result-dice-5-sound-ref,attr"`
	ResultDice6SoundRef           string `bns:"result-dice-6-sound-ref;max:100" json:"result-dice-6-sound-ref" xml:"result-dice-6-sound-ref,attr"`
	ResultDice7SoundRef           string `bns:"result-dice-7-sound-ref;max:100" json:"result-dice-7-sound-ref" xml:"result-dice-7-sound-ref,attr"`
	ResultDice8SoundRef           string `bns:"result-dice-8-sound-ref;max:100" json:"result-dice-8-sound-ref" xml:"result-dice-8-sound-ref,attr"`
	ResultDice9SoundRef           string `bns:"result-dice-9-sound-ref;max:100" json:"result-dice-9-sound-ref" xml:"result-dice-9-sound-ref,attr"`
	ResultDice10SoundRef          string `bns:"result-dice-10-sound-ref;max:100" json:"result-dice-10-sound-ref" xml:"result-dice-10-sound-ref,attr"`
	MoveParticleRef               string `bns:"move-particle-ref;max:100" json:"move-particle-ref" xml:"move-particle-ref,attr"`
	MoveParticleScale             float32 `bns:"move-particle-scale;max:0;default:0" json:"move-particle-scale" xml:"move-particle-scale,attr"`
	MoveParticleDuration          float32 `bns:"move-particle-duration;max:0;default:0" json:"move-particle-duration" xml:"move-particle-duration,attr"`
	MoveSoundRef                  string `bns:"move-sound-ref;max:100" json:"move-sound-ref" xml:"move-sound-ref,attr"`
	MoveStartDelay                float32 `bns:"move-start-delay;max:0;default:0" json:"move-start-delay" xml:"move-start-delay,attr"`
	MoveStartParticleRef          string `bns:"move-start-particle-ref;max:100" json:"move-start-particle-ref" xml:"move-start-particle-ref,attr"`
	MoveStartParticleScale        float32 `bns:"move-start-particle-scale;max:0;default:0" json:"move-start-particle-scale" xml:"move-start-particle-scale,attr"`
	MoveStartParticleDuration     float32 `bns:"move-start-particle-duration;max:0;default:0" json:"move-start-particle-duration" xml:"move-start-particle-duration,attr"`
	MoveStartSoundRef             string `bns:"move-start-sound-ref;max:100" json:"move-start-sound-ref" xml:"move-start-sound-ref,attr"`
	ArriveParticleRef             string `bns:"arrive-particle-ref;max:100" json:"arrive-particle-ref" xml:"arrive-particle-ref,attr"`
	ArriveParticleScale           float32 `bns:"arrive-particle-scale;max:0;default:0" json:"arrive-particle-scale" xml:"arrive-particle-scale,attr"`
	ArriveParticleDuration        float32 `bns:"arrive-particle-duration;max:0;default:0" json:"arrive-particle-duration" xml:"arrive-particle-duration,attr"`
	ArriveSoundRef                string `bns:"arrive-sound-ref;max:100" json:"arrive-sound-ref" xml:"arrive-sound-ref,attr"`
	ArriveGoalParticleRef         string `bns:"arrive-goal-particle-ref;max:100" json:"arrive-goal-particle-ref" xml:"arrive-goal-particle-ref,attr"`
	ArriveGoalParticleScale       float32 `bns:"arrive-goal-particle-scale;max:0;default:0" json:"arrive-goal-particle-scale" xml:"arrive-goal-particle-scale,attr"`
	ArriveGoalParticleDuration    float32 `bns:"arrive-goal-particle-duration;max:0;default:0" json:"arrive-goal-particle-duration" xml:"arrive-goal-particle-duration,attr"`
	ArriveGoalSoundRef            string `bns:"arrive-goal-sound-ref;max:100" json:"arrive-goal-sound-ref" xml:"arrive-goal-sound-ref,attr"`
	IconStartImageset             string `bns:"icon-start-imageset;max:100" json:"icon-start-imageset" xml:"icon-start-imageset,attr"`
	IconGoalImageset              string `bns:"icon-goal-imageset;max:100" json:"icon-goal-imageset" xml:"icon-goal-imageset,attr"`
	IconEmptyImageset             string `bns:"icon-empty-imageset;max:100" json:"icon-empty-imageset" xml:"icon-empty-imageset,attr"`
	IconEmptyPassedImageset       string `bns:"icon-empty-passed-imageset;max:100" json:"icon-empty-passed-imageset" xml:"icon-empty-passed-imageset,attr"`
	IconRewardAcquiredImageset    string `bns:"icon-reward-acquired-imageset;max:100" json:"icon-reward-acquired-imageset" xml:"icon-reward-acquired-imageset,attr"`
	IconRewardFailedImageset      string `bns:"icon-reward-failed-imageset;max:100" json:"icon-reward-failed-imageset" xml:"icon-reward-failed-imageset,attr"`
}

// AttendanceContinualBoardGame 子结构
type AttendanceContinualBoardGame struct {
	DiceBoardBackgroundImageset   string `bns:"dice-board-background-imageset;max:100" json:"dice-board-background-imageset" xml:"dice-board-background-imageset,attr"`
	RollDice1ParticleRef          string `bns:"roll-dice-1-particle-ref;max:100" json:"roll-dice-1-particle-ref" xml:"roll-dice-1-particle-ref,attr"`
	RollDice2ParticleRef          string `bns:"roll-dice-2-particle-ref;max:100" json:"roll-dice-2-particle-ref" xml:"roll-dice-2-particle-ref,attr"`
	RollDice3ParticleRef          string `bns:"roll-dice-3-particle-ref;max:100" json:"roll-dice-3-particle-ref" xml:"roll-dice-3-particle-ref,attr"`
	RollDice4ParticleRef          string `bns:"roll-dice-4-particle-ref;max:100" json:"roll-dice-4-particle-ref" xml:"roll-dice-4-particle-ref,attr"`
	RollDice5ParticleRef          string `bns:"roll-dice-5-particle-ref;max:100" json:"roll-dice-5-particle-ref" xml:"roll-dice-5-particle-ref,attr"`
	RollDice6ParticleRef          string `bns:"roll-dice-6-particle-ref;max:100" json:"roll-dice-6-particle-ref" xml:"roll-dice-6-particle-ref,attr"`
	RollDice7ParticleRef          string `bns:"roll-dice-7-particle-ref;max:100" json:"roll-dice-7-particle-ref" xml:"roll-dice-7-particle-ref,attr"`
	RollDice8ParticleRef          string `bns:"roll-dice-8-particle-ref;max:100" json:"roll-dice-8-particle-ref" xml:"roll-dice-8-particle-ref,attr"`
	RollDice9ParticleRef          string `bns:"roll-dice-9-particle-ref;max:100" json:"roll-dice-9-particle-ref" xml:"roll-dice-9-particle-ref,attr"`
	RollDice10ParticleRef         string `bns:"roll-dice-10-particle-ref;max:100" json:"roll-dice-10-particle-ref" xml:"roll-dice-10-particle-ref,attr"`
	RollDiceParticleScale         float32 `bns:"roll-dice-particle-scale;max:0;default:0" json:"roll-dice-particle-scale" xml:"roll-dice-particle-scale,attr"`
	RollDiceParticleDuration      float32 `bns:"roll-dice-particle-duration;max:0;default:0" json:"roll-dice-particle-duration" xml:"roll-dice-particle-duration,attr"`
	RollDiceParticleOffsetX       float32 `bns:"roll-dice-particle-offset-x;max:0;default:0" json:"roll-dice-particle-offset-x" xml:"roll-dice-particle-offset-x,attr"`
	RollDiceParticleOffsetY       float32 `bns:"roll-dice-particle-offset-y;max:0;default:0" json:"roll-dice-particle-offset-y" xml:"roll-dice-particle-offset-y,attr"`
	RollDice1SoundRef             string `bns:"roll-dice-1-sound-ref;max:100" json:"roll-dice-1-sound-ref" xml:"roll-dice-1-sound-ref,attr"`
	RollDice2SoundRef             string `bns:"roll-dice-2-sound-ref;max:100" json:"roll-dice-2-sound-ref" xml:"roll-dice-2-sound-ref,attr"`
	RollDice3SoundRef             string `bns:"roll-dice-3-sound-ref;max:100" json:"roll-dice-3-sound-ref" xml:"roll-dice-3-sound-ref,attr"`
	RollDice4SoundRef             string `bns:"roll-dice-4-sound-ref;max:100" json:"roll-dice-4-sound-ref" xml:"roll-dice-4-sound-ref,attr"`
	RollDice5SoundRef             string `bns:"roll-dice-5-sound-ref;max:100" json:"roll-dice-5-sound-ref" xml:"roll-dice-5-sound-ref,attr"`
	RollDice6SoundRef             string `bns:"roll-dice-6-sound-ref;max:100" json:"roll-dice-6-sound-ref" xml:"roll-dice-6-sound-ref,attr"`
	RollDice7SoundRef             string `bns:"roll-dice-7-sound-ref;max:100" json:"roll-dice-7-sound-ref" xml:"roll-dice-7-sound-ref,attr"`
	RollDice8SoundRef             string `bns:"roll-dice-8-sound-ref;max:100" json:"roll-dice-8-sound-ref" xml:"roll-dice-8-sound-ref,attr"`
	RollDice9SoundRef             string `bns:"roll-dice-9-sound-ref;max:100" json:"roll-dice-9-sound-ref" xml:"roll-dice-9-sound-ref,attr"`
	RollDice10SoundRef            string `bns:"roll-dice-10-sound-ref;max:100" json:"roll-dice-10-sound-ref" xml:"roll-dice-10-sound-ref,attr"`
	ResultDice1ParticleRef        string `bns:"result-dice-1-particle-ref;max:100" json:"result-dice-1-particle-ref" xml:"result-dice-1-particle-ref,attr"`
	ResultDice2ParticleRef        string `bns:"result-dice-2-particle-ref;max:100" json:"result-dice-2-particle-ref" xml:"result-dice-2-particle-ref,attr"`
	ResultDice3ParticleRef        string `bns:"result-dice-3-particle-ref;max:100" json:"result-dice-3-particle-ref" xml:"result-dice-3-particle-ref,attr"`
	ResultDice4ParticleRef        string `bns:"result-dice-4-particle-ref;max:100" json:"result-dice-4-particle-ref" xml:"result-dice-4-particle-ref,attr"`
	ResultDice5ParticleRef        string `bns:"result-dice-5-particle-ref;max:100" json:"result-dice-5-particle-ref" xml:"result-dice-5-particle-ref,attr"`
	ResultDice6ParticleRef        string `bns:"result-dice-6-particle-ref;max:100" json:"result-dice-6-particle-ref" xml:"result-dice-6-particle-ref,attr"`
	ResultDice7ParticleRef        string `bns:"result-dice-7-particle-ref;max:100" json:"result-dice-7-particle-ref" xml:"result-dice-7-particle-ref,attr"`
	ResultDice8ParticleRef        string `bns:"result-dice-8-particle-ref;max:100" json:"result-dice-8-particle-ref" xml:"result-dice-8-particle-ref,attr"`
	ResultDice9ParticleRef        string `bns:"result-dice-9-particle-ref;max:100" json:"result-dice-9-particle-ref" xml:"result-dice-9-particle-ref,attr"`
	ResultDice10ParticleRef       string `bns:"result-dice-10-particle-ref;max:100" json:"result-dice-10-particle-ref" xml:"result-dice-10-particle-ref,attr"`
	ResultDiceParticleScale       float32 `bns:"result-dice-particle-scale;max:0;default:0" json:"result-dice-particle-scale" xml:"result-dice-particle-scale,attr"`
	ResultDiceParticleStartDelay  float32 `bns:"result-dice-particle-start-delay;max:0;default:0" json:"result-dice-particle-start-delay" xml:"result-dice-particle-start-delay,attr"`
	ResultDice1SoundRef           string `bns:"result-dice-1-sound-ref;max:100" json:"result-dice-1-sound-ref" xml:"result-dice-1-sound-ref,attr"`
	ResultDice2SoundRef           string `bns:"result-dice-2-sound-ref;max:100" json:"result-dice-2-sound-ref" xml:"result-dice-2-sound-ref,attr"`
	ResultDice3SoundRef           string `bns:"result-dice-3-sound-ref;max:100" json:"result-dice-3-sound-ref" xml:"result-dice-3-sound-ref,attr"`
	ResultDice4SoundRef           string `bns:"result-dice-4-sound-ref;max:100" json:"result-dice-4-sound-ref" xml:"result-dice-4-sound-ref,attr"`
	ResultDice5SoundRef           string `bns:"result-dice-5-sound-ref;max:100" json:"result-dice-5-sound-ref" xml:"result-dice-5-sound-ref,attr"`
	ResultDice6SoundRef           string `bns:"result-dice-6-sound-ref;max:100" json:"result-dice-6-sound-ref" xml:"result-dice-6-sound-ref,attr"`
	ResultDice7SoundRef           string `bns:"result-dice-7-sound-ref;max:100" json:"result-dice-7-sound-ref" xml:"result-dice-7-sound-ref,attr"`
	ResultDice8SoundRef           string `bns:"result-dice-8-sound-ref;max:100" json:"result-dice-8-sound-ref" xml:"result-dice-8-sound-ref,attr"`
	ResultDice9SoundRef           string `bns:"result-dice-9-sound-ref;max:100" json:"result-dice-9-sound-ref" xml:"result-dice-9-sound-ref,attr"`
	ResultDice10SoundRef          string `bns:"result-dice-10-sound-ref;max:100" json:"result-dice-10-sound-ref" xml:"result-dice-10-sound-ref,attr"`
	MoveParticleRef               string `bns:"move-particle-ref;max:100" json:"move-particle-ref" xml:"move-particle-ref,attr"`
	MoveParticleScale             float32 `bns:"move-particle-scale;max:0;default:0" json:"move-particle-scale" xml:"move-particle-scale,attr"`
	MoveParticleDuration          float32 `bns:"move-particle-duration;max:0;default:0" json:"move-particle-duration" xml:"move-particle-duration,attr"`
	MoveSoundRef                  string `bns:"move-sound-ref;max:100" json:"move-sound-ref" xml:"move-sound-ref,attr"`
	MoveStartDelay                float32 `bns:"move-start-delay;max:0;default:0" json:"move-start-delay" xml:"move-start-delay,attr"`
	MoveStartParticleRef          string `bns:"move-start-particle-ref;max:100" json:"move-start-particle-ref" xml:"move-start-particle-ref,attr"`
	MoveStartParticleScale        float32 `bns:"move-start-particle-scale;max:0;default:0" json:"move-start-particle-scale" xml:"move-start-particle-scale,attr"`
	MoveStartParticleDuration     float32 `bns:"move-start-particle-duration;max:0;default:0" json:"move-start-particle-duration" xml:"move-start-particle-duration,attr"`
	MoveStartSoundRef             string `bns:"move-start-sound-ref;max:100" json:"move-start-sound-ref" xml:"move-start-sound-ref,attr"`
	ArriveParticleRef             string `bns:"arrive-particle-ref;max:100" json:"arrive-particle-ref" xml:"arrive-particle-ref,attr"`
	ArriveParticleScale           float32 `bns:"arrive-particle-scale;max:0;default:0" json:"arrive-particle-scale" xml:"arrive-particle-scale,attr"`
	ArriveParticleDuration        float32 `bns:"arrive-particle-duration;max:0;default:0" json:"arrive-particle-duration" xml:"arrive-particle-duration,attr"`
	ArriveSoundRef                string `bns:"arrive-sound-ref;max:100" json:"arrive-sound-ref" xml:"arrive-sound-ref,attr"`
	IconStartImageset             string `bns:"icon-start-imageset;max:100" json:"icon-start-imageset" xml:"icon-start-imageset,attr"`
	IconEmptyImageset             string `bns:"icon-empty-imageset;max:100" json:"icon-empty-imageset" xml:"icon-empty-imageset,attr"`
	IconEmptyPassedImageset       string `bns:"icon-empty-passed-imageset;max:100" json:"icon-empty-passed-imageset" xml:"icon-empty-passed-imageset,attr"`
	IconRewardAcquiredImageset    string `bns:"icon-reward-acquired-imageset;max:100" json:"icon-reward-acquired-imageset" xml:"icon-reward-acquired-imageset,attr"`
	IconRewardFailedImageset      string `bns:"icon-reward-failed-imageset;max:100" json:"icon-reward-failed-imageset" xml:"icon-reward-failed-imageset,attr"`
	IsCalendarStyle               bool `bns:"is-calendar-style;max:0;default:n" json:"is-calendar-style" xml:"is-calendar-style,attr"`
}
