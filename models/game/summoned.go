package game

import (
	"bnszs-data/models"
)

// Summoned 模型
type Summoned struct {
	models.Record
	Id                                int64 `bns:"id;required:true;max:65500" json:"id" xml:"id,attr"`
	Race                              models.RaceSeq `bns:"race;key:true;max:0;default:race-none" json:"race" xml:"race,attr"`
	Sex                               models.SexSeq `bns:"sex;max:0;default:sex-none" json:"sex" xml:"sex,attr"`
	Job                               models.JobSeq `bns:"job;key:true;max:0;default:job-none" json:"job" xml:"job,attr"`
	SummonedType                      SummonedSummonedType `bns:"summoned-type;max:0;default:normal" json:"summoned-type" xml:"summoned-type,attr"`
	BrainType                         SummonedBrainType `bns:"brain-type;max:0;default:normal" json:"brain-type" xml:"brain-type,attr"`
	CombatFollowDistance              models.Distance `bns:"combat-follow-distance;min:200;max:32767;default:200" json:"combat-follow-distance" xml:"combat-follow-distance,attr"`
	FarEventDistance                  models.Distance `bns:"far-event-distance;max:32767;default:0" json:"far-event-distance" xml:"far-event-distance,attr"`
	FarEventActionType                SummonedFarEventActionType `bns:"far-event-action-type;max:0;default:none" json:"far-event-action-type" xml:"far-event-action-type,attr"`
	Radius                            models.Distance `bns:"radius;max:5000;default:0" json:"radius" xml:"radius,attr"`
	TraceMasterSkillTarget            bool `bns:"trace-master-skill-target;max:0;default:n" json:"trace-master-skill-target" xml:"trace-master-skill-target,attr"`
	SummonedSequence                  string `bns:"summoned-sequence;required:true;max:0" json:"summoned-sequence" xml:"summoned-sequence,attr"`
	SeqSkill                          []int32 `bns:"seq-skill;repeat:30;min:-2147483647;default:0" json:"seq-skill" xml:"seq-skill,attr"`
	SpawnSkillId                      int32 `bns:"spawn-skill-id;min:-2147483647;default:0" json:"spawn-skill-id" xml:"spawn-skill-id,attr"`
	ImmuneSkillAttribute              SummonedImmuneSkillAttribute `bns:"immune-skill-attribute;repeat:4;max:0;default:none" json:"immune-skill-attribute" xml:"immune-skill-attribute,attr"`
	ImmuneEffectAttribute             SummonedImmuneEffectAttribute `bns:"immune-effect-attribute;repeat:8;max:0;default:none" json:"immune-effect-attribute" xml:"immune-effect-attribute,attr"`
	Stance                            models.StanceSeq `bns:"stance;max:0;default:소환수-follow" json:"stance" xml:"stance,attr"`
	LifetimeDuration                  string `bns:"lifetime-duration;max:120000;default:0" json:"lifetime-duration" xml:"lifetime-duration,attr"`
	MaxSpeedNearMaster                models.Velocity `bns:"max-speed-near-master;max:8000;default:0" json:"max-speed-near-master" xml:"max-speed-near-master,attr"`
	MinDistanceToLerpSpeed            models.Distance `bns:"min-distance-to-lerp-speed;min:50;max:32767;default:50" json:"min-distance-to-lerp-speed" xml:"min-distance-to-lerp-speed,attr"`
	MaxDistanceToLerpSpeed            models.Distance `bns:"max-distance-to-lerp-speed;min:50;max:32767;default:50" json:"max-distance-to-lerp-speed" xml:"max-distance-to-lerp-speed,attr"`
	Speed                             models.Velocity `bns:"speed;max:8000;default:0" json:"speed" xml:"speed,attr"`
	UseCustomizedAppearance           bool `bns:"use-customized-appearance;max:0;default:n" json:"use-customized-appearance" xml:"use-customized-appearance,attr"`
	Appearance                        string `bns:"appearance;max:0" json:"appearance" xml:"appearance,attr"`
	Animset                           string `bns:"animset;max:256" json:"animset" xml:"animset,attr"`
	SpawnSocial                       string `bns:"spawn-social;max:0" json:"spawn-social" xml:"spawn-social,attr"`
	RespawnInSocial                   string `bns:"respawn-in-social;max:0" json:"respawn-in-social" xml:"respawn-in-social,attr"`
	RespawnOutSocial                  string `bns:"respawn-out-social;max:0" json:"respawn-out-social" xml:"respawn-out-social,attr"`
	SpawnShow                         string `bns:"spawn-show;max:256" json:"spawn-show" xml:"spawn-show,attr"`
	DespawnShow                       string `bns:"despawn-show;max:256" json:"despawn-show" xml:"despawn-show,attr"`
	CombatSidePlayerContinuanceShow   string `bns:"combat-side-player-continuance-show;max:256" json:"combat-side-player-continuance-show" xml:"combat-side-player-continuance-show,attr"`
	CombatSideFriendContinuanceShow   string `bns:"combat-side-friend-continuance-show;max:256" json:"combat-side-friend-continuance-show" xml:"combat-side-friend-continuance-show,attr"`
	CombatSideEnemyContinuanceShow    string `bns:"combat-side-enemy-continuance-show;max:256" json:"combat-side-enemy-continuance-show" xml:"combat-side-enemy-continuance-show,attr"`
	Icon                              models.Icon `bns:"icon;max:32767" json:"icon" xml:"icon,attr"`
	UiShowBuffList                    bool `bns:"ui-show-buff-list;max:0;default:y" json:"ui-show-buff-list" xml:"ui-show-buff-list,attr"`
	UiShowNameplate                   bool `bns:"ui-show-nameplate;max:0;default:y" json:"ui-show-nameplate" xml:"ui-show-nameplate,attr"`
	UiShowSummonedStat                bool `bns:"ui-show-summoned-stat;max:0;default:y" json:"ui-show-summoned-stat" xml:"ui-show-summoned-stat,attr"`
	UiEnablePcTooltip                 bool `bns:"ui-enable-pc-tooltip;max:0;default:y" json:"ui-enable-pc-tooltip" xml:"ui-enable-pc-tooltip,attr"`
	MapunitWidth                      float32 `bns:"mapunit-width;max:0;default:0.0" json:"mapunit-width" xml:"mapunit-width,attr"`
	MapunitHeight                     float32 `bns:"mapunit-height;max:0;default:0.0" json:"mapunit-height" xml:"mapunit-height,attr"`
	MapunitImageset                   string `bns:"mapunit-imageset;max:256" json:"mapunit-imageset" xml:"mapunit-imageset,attr"`
	MapunitOutsightWidth              float32 `bns:"mapunit-outsight-width;max:0;default:0.0" json:"mapunit-outsight-width" xml:"mapunit-outsight-width,attr"`
	MapunitOutsightHeight             float32 `bns:"mapunit-outsight-height;max:0;default:0.0" json:"mapunit-outsight-height" xml:"mapunit-outsight-height,attr"`
	MapunitOutsightImageset           string `bns:"mapunit-outsight-imageset;max:256" json:"mapunit-outsight-imageset" xml:"mapunit-outsight-imageset,attr"`
	FixedName                         string `bns:"fixed-name;max:0" json:"fixed-name" xml:"fixed-name,attr"`
	NameplateTitleStateNormal         string `bns:"nameplate-title-state-normal;max:0" json:"nameplate-title-state-normal" xml:"nameplate-title-state-normal,attr"`
	NameplateTitleStateDuelOtherTeam  string `bns:"nameplate-title-state-duel-other-team;max:0" json:"nameplate-title-state-duel-other-team" xml:"nameplate-title-state-duel-other-team,attr"`
	NameplateNameStateAnonymity       string `bns:"nameplate-name-state-anonymity;max:0" json:"nameplate-name-state-anonymity" xml:"nameplate-name-state-anonymity,attr"`
	NameplateNameStateDuelOtherTeam   string `bns:"nameplate-name-state-duel-other-team;max:0" json:"nameplate-name-state-duel-other-team" xml:"nameplate-name-state-duel-other-team,attr"`
	TermSequenceRangeSimCheck         float32 `bns:"term-sequence-range-sim-check;max:0;default:0.5" json:"term-sequence-range-sim-check" xml:"term-sequence-range-sim-check,attr"`
}

// 指定表名
func (Summoned) TableName() string {
	return "SummonedData.xml"
}

// 指定版本
func (Summoned) TableVersion() string {
	return "0.6"
}


// SummonedSummonedType 枚举类型定义
type SummonedSummonedType string

const (
	SummonedSummonedType_NORMAL SummonedSummonedType = "normal"
	SummonedSummonedType_ETHEREAL SummonedSummonedType = "ethereal"
)

func (t *SummonedSummonedType) UnmarshalText(text []byte) error {
	*t = SummonedSummonedType(string(text))
	return nil
}


// SummonedBrainType 枚举类型定义
type SummonedBrainType string

const (
	SummonedBrainType_NORMAL SummonedBrainType = "normal"
	SummonedBrainType_COMBAT_FOLLOW SummonedBrainType = "combat-follow"
	SummonedBrainType_FIXED SummonedBrainType = "fixed"
)

func (t *SummonedBrainType) UnmarshalText(text []byte) error {
	*t = SummonedBrainType(string(text))
	return nil
}


// SummonedFarEventActionType 枚举类型定义
type SummonedFarEventActionType string

const (
	SummonedFarEventActionType_NONE SummonedFarEventActionType = "none"
	SummonedFarEventActionType_RECALL SummonedFarEventActionType = "recall"
	SummonedFarEventActionType_DESPAWN SummonedFarEventActionType = "despawn"
)

func (t *SummonedFarEventActionType) UnmarshalText(text []byte) error {
	*t = SummonedFarEventActionType(string(text))
	return nil
}


// SummonedImmuneSkillAttribute 枚举类型定义
type SummonedImmuneSkillAttribute string

const (
	SummonedImmuneSkillAttribute_NONE SummonedImmuneSkillAttribute = "none"
	SummonedImmuneSkillAttribute_막기 SummonedImmuneSkillAttribute = "막기"
	SummonedImmuneSkillAttribute_반격 SummonedImmuneSkillAttribute = "반격"
	SummonedImmuneSkillAttribute_튕기기 SummonedImmuneSkillAttribute = "튕기기"
	SummonedImmuneSkillAttribute_방어행동 SummonedImmuneSkillAttribute = "방어행동"
	SummonedImmuneSkillAttribute_대쉬 SummonedImmuneSkillAttribute = "대쉬"
	SummonedImmuneSkillAttribute_이동 SummonedImmuneSkillAttribute = "이동"
	SummonedImmuneSkillAttribute_회피 SummonedImmuneSkillAttribute = "회피"
	SummonedImmuneSkillAttribute_다운 SummonedImmuneSkillAttribute = "다운"
	SummonedImmuneSkillAttribute_넉백 SummonedImmuneSkillAttribute = "넉백"
	SummonedImmuneSkillAttribute_기절 SummonedImmuneSkillAttribute = "기절"
	SummonedImmuneSkillAttribute_그로기 SummonedImmuneSkillAttribute = "그로기"
	SummonedImmuneSkillAttribute_공중 SummonedImmuneSkillAttribute = "공중"
	SummonedImmuneSkillAttribute_행동불가 SummonedImmuneSkillAttribute = "행동불가"
	SummonedImmuneSkillAttribute_이동불가 SummonedImmuneSkillAttribute = "이동불가"
	SummonedImmuneSkillAttribute_다운대응 SummonedImmuneSkillAttribute = "다운대응"
	SummonedImmuneSkillAttribute_막기조건 SummonedImmuneSkillAttribute = "막기조건"
	SummonedImmuneSkillAttribute_회피조건 SummonedImmuneSkillAttribute = "회피조건"
	SummonedImmuneSkillAttribute_치명타조건 SummonedImmuneSkillAttribute = "치명타조건"
	SummonedImmuneSkillAttribute_연계기 SummonedImmuneSkillAttribute = "연계기"
	SummonedImmuneSkillAttribute_스탠스 SummonedImmuneSkillAttribute = "스탠스"
	SummonedImmuneSkillAttribute_회복 SummonedImmuneSkillAttribute = "회복"
	SummonedImmuneSkillAttribute_게이지회복 SummonedImmuneSkillAttribute = "게이지회복"
	SummonedImmuneSkillAttribute_부활 SummonedImmuneSkillAttribute = "부활"
	SummonedImmuneSkillAttribute_지원 SummonedImmuneSkillAttribute = "지원"
	SummonedImmuneSkillAttribute_즉시시전 SummonedImmuneSkillAttribute = "즉시시전"
	SummonedImmuneSkillAttribute_캐스팅 SummonedImmuneSkillAttribute = "캐스팅"
	SummonedImmuneSkillAttribute_가드브레이크 SummonedImmuneSkillAttribute = "가드브레이크"
	SummonedImmuneSkillAttribute_발사체 SummonedImmuneSkillAttribute = "발사체"
	SummonedImmuneSkillAttribute_발사체2 SummonedImmuneSkillAttribute = "발사체2"
	SummonedImmuneSkillAttribute_제압 SummonedImmuneSkillAttribute = "제압"
	SummonedImmuneSkillAttribute_관절기 SummonedImmuneSkillAttribute = "관절기"
	SummonedImmuneSkillAttribute_장악 SummonedImmuneSkillAttribute = "장악"
	SummonedImmuneSkillAttribute_비인간장악 SummonedImmuneSkillAttribute = "비인간장악"
	SummonedImmuneSkillAttribute_흡공 SummonedImmuneSkillAttribute = "흡공"
	SummonedImmuneSkillAttribute_제압대응 SummonedImmuneSkillAttribute = "제압대응"
	SummonedImmuneSkillAttribute_장악대응 SummonedImmuneSkillAttribute = "장악대응"
	SummonedImmuneSkillAttribute_흡공대응 SummonedImmuneSkillAttribute = "흡공대응"
	SummonedImmuneSkillAttribute_해제 SummonedImmuneSkillAttribute = "해제"
	SummonedImmuneSkillAttribute_독 SummonedImmuneSkillAttribute = "독"
	SummonedImmuneSkillAttribute_쿨타임 SummonedImmuneSkillAttribute = "쿨타임"
	SummonedImmuneSkillAttribute_불 SummonedImmuneSkillAttribute = "불"
	SummonedImmuneSkillAttribute_얼음 SummonedImmuneSkillAttribute = "얼음"
	SummonedImmuneSkillAttribute_전기 SummonedImmuneSkillAttribute = "전기"
	SummonedImmuneSkillAttribute_기공 SummonedImmuneSkillAttribute = "기공"
	SummonedImmuneSkillAttribute_트리거 SummonedImmuneSkillAttribute = "트리거"
	SummonedImmuneSkillAttribute_워프 SummonedImmuneSkillAttribute = "워프"
	SummonedImmuneSkillAttribute_근거리 SummonedImmuneSkillAttribute = "근거리"
	SummonedImmuneSkillAttribute_원거리 SummonedImmuneSkillAttribute = "원거리"
	SummonedImmuneSkillAttribute_광역 SummonedImmuneSkillAttribute = "광역"
	SummonedImmuneSkillAttribute_이동가능 SummonedImmuneSkillAttribute = "이동가능"
	SummonedImmuneSkillAttribute_데미지존 SummonedImmuneSkillAttribute = "데미지존"
	SummonedImmuneSkillAttribute_상태면역 SummonedImmuneSkillAttribute = "상태면역"
	SummonedImmuneSkillAttribute_위치바꾸기 SummonedImmuneSkillAttribute = "위치바꾸기"
	SummonedImmuneSkillAttribute_은사 SummonedImmuneSkillAttribute = "은사"
	SummonedImmuneSkillAttribute_도발 SummonedImmuneSkillAttribute = "도발"
)

func (t *SummonedImmuneSkillAttribute) UnmarshalText(text []byte) error {
	*t = SummonedImmuneSkillAttribute(string(text))
	return nil
}


// SummonedImmuneEffectAttribute 枚举类型定义
type SummonedImmuneEffectAttribute string

const (
	SummonedImmuneEffectAttribute_NONE SummonedImmuneEffectAttribute = "none"
	SummonedImmuneEffectAttribute_회복 SummonedImmuneEffectAttribute = "회복"
	SummonedImmuneEffectAttribute_진드기 SummonedImmuneEffectAttribute = "진드기"
	SummonedImmuneEffectAttribute_불 SummonedImmuneEffectAttribute = "불"
	SummonedImmuneEffectAttribute_은사 SummonedImmuneEffectAttribute = "은사"
	SummonedImmuneEffectAttribute_거미줄 SummonedImmuneEffectAttribute = "거미줄"
	SummonedImmuneEffectAttribute_독 SummonedImmuneEffectAttribute = "독"
	SummonedImmuneEffectAttribute_은신 SummonedImmuneEffectAttribute = "은신"
	SummonedImmuneEffectAttribute_투명 SummonedImmuneEffectAttribute = "투명"
	SummonedImmuneEffectAttribute_광기 SummonedImmuneEffectAttribute = "광기"
	SummonedImmuneEffectAttribute_얼음감옥 SummonedImmuneEffectAttribute = "얼음감옥"
	SummonedImmuneEffectAttribute_독나방 SummonedImmuneEffectAttribute = "독나방"
	SummonedImmuneEffectAttribute_가젯드랍 SummonedImmuneEffectAttribute = "가젯드랍"
	SummonedImmuneEffectAttribute_다운 SummonedImmuneEffectAttribute = "다운"
	SummonedImmuneEffectAttribute_넉백대시 SummonedImmuneEffectAttribute = "넉백대시"
	SummonedImmuneEffectAttribute_방어불가 SummonedImmuneEffectAttribute = "방어불가"
	SummonedImmuneEffectAttribute_도발 SummonedImmuneEffectAttribute = "도발"
	SummonedImmuneEffectAttribute_도망 SummonedImmuneEffectAttribute = "도망"
	SummonedImmuneEffectAttribute_이동불가 SummonedImmuneEffectAttribute = "이동불가"
	SummonedImmuneEffectAttribute_대시불가 SummonedImmuneEffectAttribute = "대시불가"
	SummonedImmuneEffectAttribute_감속 SummonedImmuneEffectAttribute = "감속"
	SummonedImmuneEffectAttribute_기절 SummonedImmuneEffectAttribute = "기절"
	SummonedImmuneEffectAttribute_얼어붙음 SummonedImmuneEffectAttribute = "얼어붙음"
	SummonedImmuneEffectAttribute_행동불가 SummonedImmuneEffectAttribute = "행동불가"
	SummonedImmuneEffectAttribute_출혈 SummonedImmuneEffectAttribute = "출혈"
	SummonedImmuneEffectAttribute_치유 SummonedImmuneEffectAttribute = "치유"
	SummonedImmuneEffectAttribute_얼음 SummonedImmuneEffectAttribute = "얼음"
	SummonedImmuneEffectAttribute_맹독 SummonedImmuneEffectAttribute = "맹독"
	SummonedImmuneEffectAttribute_막기 SummonedImmuneEffectAttribute = "막기"
	SummonedImmuneEffectAttribute_속박 SummonedImmuneEffectAttribute = "속박"
	SummonedImmuneEffectAttribute_제압 SummonedImmuneEffectAttribute = "제압"
	SummonedImmuneEffectAttribute_위치바꾸기 SummonedImmuneEffectAttribute = "위치바꾸기"
	SummonedImmuneEffectAttribute_장악연계 SummonedImmuneEffectAttribute = "장악연계"
	SummonedImmuneEffectAttribute_무적 SummonedImmuneEffectAttribute = "무적"
	SummonedImmuneEffectAttribute_멍해짐 SummonedImmuneEffectAttribute = "멍해짐"
	SummonedImmuneEffectAttribute_앞차기 SummonedImmuneEffectAttribute = "앞차기"
	SummonedImmuneEffectAttribute_혼절 SummonedImmuneEffectAttribute = "혼절"
	SummonedImmuneEffectAttribute_광폭해짐 SummonedImmuneEffectAttribute = "광폭해짐"
	SummonedImmuneEffectAttribute_공중 SummonedImmuneEffectAttribute = "공중"
	SummonedImmuneEffectAttribute_그로기 SummonedImmuneEffectAttribute = "그로기"
	SummonedImmuneEffectAttribute_난무 SummonedImmuneEffectAttribute = "난무"
	SummonedImmuneEffectAttribute_넉백 SummonedImmuneEffectAttribute = "넉백"
	SummonedImmuneEffectAttribute_흡공 SummonedImmuneEffectAttribute = "흡공"
	SummonedImmuneEffectAttribute_퀘스트_1 SummonedImmuneEffectAttribute = "퀘스트-1"
	SummonedImmuneEffectAttribute_퀘스트_2 SummonedImmuneEffectAttribute = "퀘스트-2"
	SummonedImmuneEffectAttribute_퀘스트_3 SummonedImmuneEffectAttribute = "퀘스트-3"
	SummonedImmuneEffectAttribute_퀘스트_4 SummonedImmuneEffectAttribute = "퀘스트-4"
	SummonedImmuneEffectAttribute_퀘스트_5 SummonedImmuneEffectAttribute = "퀘스트-5"
	SummonedImmuneEffectAttribute_대상공중 SummonedImmuneEffectAttribute = "대상공중"
	SummonedImmuneEffectAttribute_보스_1 SummonedImmuneEffectAttribute = "보스-1"
	SummonedImmuneEffectAttribute_보스_2 SummonedImmuneEffectAttribute = "보스-2"
	SummonedImmuneEffectAttribute_보스_3 SummonedImmuneEffectAttribute = "보스-3"
	SummonedImmuneEffectAttribute_보스대쉬 SummonedImmuneEffectAttribute = "보스대쉬"
	SummonedImmuneEffectAttribute_그림자 SummonedImmuneEffectAttribute = "그림자"
	SummonedImmuneEffectAttribute_중첩불가1 SummonedImmuneEffectAttribute = "중첩불가1"
	SummonedImmuneEffectAttribute_중첩불가2 SummonedImmuneEffectAttribute = "중첩불가2"
	SummonedImmuneEffectAttribute_조건만족 SummonedImmuneEffectAttribute = "조건만족"
	SummonedImmuneEffectAttribute_소환사독 SummonedImmuneEffectAttribute = "소환사독"
	SummonedImmuneEffectAttribute_탱킹장판 SummonedImmuneEffectAttribute = "탱킹장판"
	SummonedImmuneEffectAttribute_검막 SummonedImmuneEffectAttribute = "검막"
	SummonedImmuneEffectAttribute_비트 SummonedImmuneEffectAttribute = "비트"
	SummonedImmuneEffectAttribute_홍옥 SummonedImmuneEffectAttribute = "홍옥"
	SummonedImmuneEffectAttribute_녹주석 SummonedImmuneEffectAttribute = "녹주석"
	SummonedImmuneEffectAttribute_보스저항_1 SummonedImmuneEffectAttribute = "보스저항-1"
	SummonedImmuneEffectAttribute_보스저항_2 SummonedImmuneEffectAttribute = "보스저항-2"
	SummonedImmuneEffectAttribute_보스저항_3 SummonedImmuneEffectAttribute = "보스저항-3"
	SummonedImmuneEffectAttribute_보스저항_4 SummonedImmuneEffectAttribute = "보스저항-4"
	SummonedImmuneEffectAttribute_보스저항_5 SummonedImmuneEffectAttribute = "보스저항-5"
	SummonedImmuneEffectAttribute_낙인저항_1 SummonedImmuneEffectAttribute = "낙인저항-1"
	SummonedImmuneEffectAttribute_낙인저항_2 SummonedImmuneEffectAttribute = "낙인저항-2"
	SummonedImmuneEffectAttribute_낙인저항_3 SummonedImmuneEffectAttribute = "낙인저항-3"
	SummonedImmuneEffectAttribute_낙인저항_4 SummonedImmuneEffectAttribute = "낙인저항-4"
	SummonedImmuneEffectAttribute_마성_1 SummonedImmuneEffectAttribute = "마성-1"
	SummonedImmuneEffectAttribute_마성_2 SummonedImmuneEffectAttribute = "마성-2"
	SummonedImmuneEffectAttribute_마성_3 SummonedImmuneEffectAttribute = "마성-3"
	SummonedImmuneEffectAttribute_마성_4 SummonedImmuneEffectAttribute = "마성-4"
	SummonedImmuneEffectAttribute_주술체 SummonedImmuneEffectAttribute = "주술체"
	SummonedImmuneEffectAttribute_소울 SummonedImmuneEffectAttribute = "소울"
	SummonedImmuneEffectAttribute_부적 SummonedImmuneEffectAttribute = "부적"
	SummonedImmuneEffectAttribute_환마 SummonedImmuneEffectAttribute = "환마"
	SummonedImmuneEffectAttribute_반사 SummonedImmuneEffectAttribute = "반사"
	SummonedImmuneEffectAttribute_NPC_1 SummonedImmuneEffectAttribute = "NPC-1"
	SummonedImmuneEffectAttribute_NPC_2 SummonedImmuneEffectAttribute = "NPC-2"
	SummonedImmuneEffectAttribute_NPC_3 SummonedImmuneEffectAttribute = "NPC-3"
	SummonedImmuneEffectAttribute_NPC_4 SummonedImmuneEffectAttribute = "NPC-4"
	SummonedImmuneEffectAttribute_NPC_5 SummonedImmuneEffectAttribute = "NPC-5"
	SummonedImmuneEffectAttribute_NPC_6 SummonedImmuneEffectAttribute = "NPC-6"
	SummonedImmuneEffectAttribute_NPC_7 SummonedImmuneEffectAttribute = "NPC-7"
	SummonedImmuneEffectAttribute_NPC_8 SummonedImmuneEffectAttribute = "NPC-8"
	SummonedImmuneEffectAttribute_NPC_9 SummonedImmuneEffectAttribute = "NPC-9"
	SummonedImmuneEffectAttribute_NPC_10 SummonedImmuneEffectAttribute = "NPC-10"
	SummonedImmuneEffectAttribute_낙인저항_5 SummonedImmuneEffectAttribute = "낙인저항-5"
	SummonedImmuneEffectAttribute_낙인저항_6 SummonedImmuneEffectAttribute = "낙인저항-6"
	SummonedImmuneEffectAttribute_낙인저항_7 SummonedImmuneEffectAttribute = "낙인저항-7"
	SummonedImmuneEffectAttribute_낙인저항_8 SummonedImmuneEffectAttribute = "낙인저항-8"
	SummonedImmuneEffectAttribute_클래스_1 SummonedImmuneEffectAttribute = "클래스-1"
	SummonedImmuneEffectAttribute_클래스_2 SummonedImmuneEffectAttribute = "클래스-2"
	SummonedImmuneEffectAttribute_클래스_3 SummonedImmuneEffectAttribute = "클래스-3"
	SummonedImmuneEffectAttribute_클래스_4 SummonedImmuneEffectAttribute = "클래스-4"
	SummonedImmuneEffectAttribute_클래스_5 SummonedImmuneEffectAttribute = "클래스-5"
	SummonedImmuneEffectAttribute_클래스_6 SummonedImmuneEffectAttribute = "클래스-6"
	SummonedImmuneEffectAttribute_클래스_7 SummonedImmuneEffectAttribute = "클래스-7"
	SummonedImmuneEffectAttribute_클래스_8 SummonedImmuneEffectAttribute = "클래스-8"
	SummonedImmuneEffectAttribute_클래스_9 SummonedImmuneEffectAttribute = "클래스-9"
	SummonedImmuneEffectAttribute_클래스_10 SummonedImmuneEffectAttribute = "클래스-10"
	SummonedImmuneEffectAttribute_클래스_11 SummonedImmuneEffectAttribute = "클래스-11"
	SummonedImmuneEffectAttribute_클래스_12 SummonedImmuneEffectAttribute = "클래스-12"
	SummonedImmuneEffectAttribute_클래스_13 SummonedImmuneEffectAttribute = "클래스-13"
	SummonedImmuneEffectAttribute_클래스_14 SummonedImmuneEffectAttribute = "클래스-14"
	SummonedImmuneEffectAttribute_클래스_15 SummonedImmuneEffectAttribute = "클래스-15"
	SummonedImmuneEffectAttribute_클래스_16 SummonedImmuneEffectAttribute = "클래스-16"
	SummonedImmuneEffectAttribute_클래스_17 SummonedImmuneEffectAttribute = "클래스-17"
	SummonedImmuneEffectAttribute_클래스_18 SummonedImmuneEffectAttribute = "클래스-18"
	SummonedImmuneEffectAttribute_클래스_19 SummonedImmuneEffectAttribute = "클래스-19"
	SummonedImmuneEffectAttribute_클래스_20 SummonedImmuneEffectAttribute = "클래스-20"
	SummonedImmuneEffectAttribute_클래스_21 SummonedImmuneEffectAttribute = "클래스-21"
	SummonedImmuneEffectAttribute_클래스_22 SummonedImmuneEffectAttribute = "클래스-22"
	SummonedImmuneEffectAttribute_클래스_23 SummonedImmuneEffectAttribute = "클래스-23"
	SummonedImmuneEffectAttribute_클래스_24 SummonedImmuneEffectAttribute = "클래스-24"
	SummonedImmuneEffectAttribute_클래스_25 SummonedImmuneEffectAttribute = "클래스-25"
	SummonedImmuneEffectAttribute_클래스_26 SummonedImmuneEffectAttribute = "클래스-26"
	SummonedImmuneEffectAttribute_클래스_27 SummonedImmuneEffectAttribute = "클래스-27"
	SummonedImmuneEffectAttribute_클래스_28 SummonedImmuneEffectAttribute = "클래스-28"
	SummonedImmuneEffectAttribute_클래스_29 SummonedImmuneEffectAttribute = "클래스-29"
	SummonedImmuneEffectAttribute_클래스_30 SummonedImmuneEffectAttribute = "클래스-30"
	SummonedImmuneEffectAttribute_클래스_31 SummonedImmuneEffectAttribute = "클래스-31"
	SummonedImmuneEffectAttribute_클래스_32 SummonedImmuneEffectAttribute = "클래스-32"
	SummonedImmuneEffectAttribute_클래스_33 SummonedImmuneEffectAttribute = "클래스-33"
	SummonedImmuneEffectAttribute_클래스_34 SummonedImmuneEffectAttribute = "클래스-34"
	SummonedImmuneEffectAttribute_클래스_35 SummonedImmuneEffectAttribute = "클래스-35"
	SummonedImmuneEffectAttribute_클래스_36 SummonedImmuneEffectAttribute = "클래스-36"
	SummonedImmuneEffectAttribute_클래스_37 SummonedImmuneEffectAttribute = "클래스-37"
	SummonedImmuneEffectAttribute_클래스_38 SummonedImmuneEffectAttribute = "클래스-38"
	SummonedImmuneEffectAttribute_클래스_39 SummonedImmuneEffectAttribute = "클래스-39"
	SummonedImmuneEffectAttribute_클래스_40 SummonedImmuneEffectAttribute = "클래스-40"
	SummonedImmuneEffectAttribute_클래스_41 SummonedImmuneEffectAttribute = "클래스-41"
	SummonedImmuneEffectAttribute_클래스_42 SummonedImmuneEffectAttribute = "클래스-42"
	SummonedImmuneEffectAttribute_클래스_43 SummonedImmuneEffectAttribute = "클래스-43"
	SummonedImmuneEffectAttribute_클래스_44 SummonedImmuneEffectAttribute = "클래스-44"
	SummonedImmuneEffectAttribute_클래스_45 SummonedImmuneEffectAttribute = "클래스-45"
	SummonedImmuneEffectAttribute_클래스_46 SummonedImmuneEffectAttribute = "클래스-46"
	SummonedImmuneEffectAttribute_클래스_47 SummonedImmuneEffectAttribute = "클래스-47"
	SummonedImmuneEffectAttribute_클래스_48 SummonedImmuneEffectAttribute = "클래스-48"
	SummonedImmuneEffectAttribute_클래스_49 SummonedImmuneEffectAttribute = "클래스-49"
	SummonedImmuneEffectAttribute_클래스_50 SummonedImmuneEffectAttribute = "클래스-50"
	SummonedImmuneEffectAttribute_클래스_51 SummonedImmuneEffectAttribute = "클래스-51"
	SummonedImmuneEffectAttribute_클래스_52 SummonedImmuneEffectAttribute = "클래스-52"
	SummonedImmuneEffectAttribute_클래스_53 SummonedImmuneEffectAttribute = "클래스-53"
	SummonedImmuneEffectAttribute_클래스_54 SummonedImmuneEffectAttribute = "클래스-54"
	SummonedImmuneEffectAttribute_클래스_55 SummonedImmuneEffectAttribute = "클래스-55"
	SummonedImmuneEffectAttribute_클래스_56 SummonedImmuneEffectAttribute = "클래스-56"
	SummonedImmuneEffectAttribute_클래스_57 SummonedImmuneEffectAttribute = "클래스-57"
	SummonedImmuneEffectAttribute_클래스_58 SummonedImmuneEffectAttribute = "클래스-58"
	SummonedImmuneEffectAttribute_클래스_59 SummonedImmuneEffectAttribute = "클래스-59"
	SummonedImmuneEffectAttribute_클래스_60 SummonedImmuneEffectAttribute = "클래스-60"
	SummonedImmuneEffectAttribute_아이템조건_1 SummonedImmuneEffectAttribute = "아이템조건-1"
	SummonedImmuneEffectAttribute_어택글라이드 SummonedImmuneEffectAttribute = "어택글라이드"
	SummonedImmuneEffectAttribute_문양_1 SummonedImmuneEffectAttribute = "문양-1"
	SummonedImmuneEffectAttribute_문양_2 SummonedImmuneEffectAttribute = "문양-2"
	SummonedImmuneEffectAttribute_문양_3 SummonedImmuneEffectAttribute = "문양-3"
	SummonedImmuneEffectAttribute_문양_4 SummonedImmuneEffectAttribute = "문양-4"
	SummonedImmuneEffectAttribute_문양_5 SummonedImmuneEffectAttribute = "문양-5"
	SummonedImmuneEffectAttribute_문양_6 SummonedImmuneEffectAttribute = "문양-6"
	SummonedImmuneEffectAttribute_문양_7 SummonedImmuneEffectAttribute = "문양-7"
	SummonedImmuneEffectAttribute_문양_8 SummonedImmuneEffectAttribute = "문양-8"
	SummonedImmuneEffectAttribute_문양_9 SummonedImmuneEffectAttribute = "문양-9"
	SummonedImmuneEffectAttribute_문양_10 SummonedImmuneEffectAttribute = "문양-10"
	SummonedImmuneEffectAttribute_문양_11 SummonedImmuneEffectAttribute = "문양-11"
	SummonedImmuneEffectAttribute_문양_12 SummonedImmuneEffectAttribute = "문양-12"
	SummonedImmuneEffectAttribute_문양_13 SummonedImmuneEffectAttribute = "문양-13"
	SummonedImmuneEffectAttribute_문양_14 SummonedImmuneEffectAttribute = "문양-14"
	SummonedImmuneEffectAttribute_문양_15 SummonedImmuneEffectAttribute = "문양-15"
	SummonedImmuneEffectAttribute_문양_16 SummonedImmuneEffectAttribute = "문양-16"
	SummonedImmuneEffectAttribute_문양_17 SummonedImmuneEffectAttribute = "문양-17"
	SummonedImmuneEffectAttribute_문양_18 SummonedImmuneEffectAttribute = "문양-18"
	SummonedImmuneEffectAttribute_문양_19 SummonedImmuneEffectAttribute = "문양-19"
	SummonedImmuneEffectAttribute_문양_20 SummonedImmuneEffectAttribute = "문양-20"
	SummonedImmuneEffectAttribute_기믹_1 SummonedImmuneEffectAttribute = "기믹-1"
	SummonedImmuneEffectAttribute_기믹_2 SummonedImmuneEffectAttribute = "기믹-2"
	SummonedImmuneEffectAttribute_기믹_3 SummonedImmuneEffectAttribute = "기믹-3"
	SummonedImmuneEffectAttribute_기믹_4 SummonedImmuneEffectAttribute = "기믹-4"
	SummonedImmuneEffectAttribute_기믹_5 SummonedImmuneEffectAttribute = "기믹-5"
	SummonedImmuneEffectAttribute_던전보스_1 SummonedImmuneEffectAttribute = "던전보스-1"
	SummonedImmuneEffectAttribute_기믹_6 SummonedImmuneEffectAttribute = "기믹-6"
	SummonedImmuneEffectAttribute_기믹_7 SummonedImmuneEffectAttribute = "기믹-7"
	SummonedImmuneEffectAttribute_기믹_8 SummonedImmuneEffectAttribute = "기믹-8"
	SummonedImmuneEffectAttribute_기믹_9 SummonedImmuneEffectAttribute = "기믹-9"
	SummonedImmuneEffectAttribute_기믹_10 SummonedImmuneEffectAttribute = "기믹-10"
	SummonedImmuneEffectAttribute_중첩불가3 SummonedImmuneEffectAttribute = "중첩불가3"
)

func (t *SummonedImmuneEffectAttribute) UnmarshalText(text []byte) error {
	*t = SummonedImmuneEffectAttribute(string(text))
	return nil
}

