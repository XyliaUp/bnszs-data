package game

import (
	"bnszs-data/models"
)

// GameMenuControl 模型
type GameMenuControl struct {
	models.Record
	MenuType                          GameMenuControlMenuType `bns:"menu-type;key:true;required:true;max:0" json:"menu-type" xml:"menu-type,attr"`
	RequiredLevel                     int8 `bns:"required-level;max:70;default:0" json:"required-level" xml:"required-level,attr"`
	RequiredMasterLevel               int8 `bns:"required-master-level;max:100;default:0" json:"required-master-level" xml:"required-master-level,attr"`
	RequiredAcquiredAndCompleteQuest  string `bns:"required-acquired-and-complete-quest;max:0" json:"required-acquired-and-complete-quest" xml:"required-acquired-and-complete-quest,attr"`
	RequiredCompleteQuest             string `bns:"required-complete-quest;max:0" json:"required-complete-quest" xml:"required-complete-quest,attr"`
	RestrictGameoptionDisplayType     GameMenuControlRestrictGameoptionDisplayType `bns:"restrict-gameoption-display-type;max:0;default:hide" json:"restrict-gameoption-display-type" xml:"restrict-gameoption-display-type,attr"`
	RestrictContentType               GameMenuControlRestrictContentType `bns:"restrict-content-type;max:0;default:all" json:"restrict-content-type" xml:"restrict-content-type,attr"`
	NotifycenterMessage               string `bns:"notifycenter-message;max:0" json:"notifycenter-message" xml:"notifycenter-message,attr"`
	UnavailabilityConfirmText         string `bns:"unavailability-confirm-text;max:0" json:"unavailability-confirm-text" xml:"unavailability-confirm-text,attr"`
}

// 指定表名
func (GameMenuControl) TableName() string {
	return "GameMenuControlData.xml"
}

// 指定版本
func (GameMenuControl) TableVersion() string {
	return "2.2"
}


// GameMenuControlMenuType 枚举类型定义
type GameMenuControlMenuType string

const (
	GameMenuControlMenuType_PC_FILTER_HIDDEN GameMenuControlMenuType = "pc_filter_hidden"
	GameMenuControlMenuType_PET_FILTER_HIDDEN GameMenuControlMenuType = "pet_filter_hidden"
	GameMenuControlMenuType_OUTWARD_APPEARANCE_FILTER_HIDDEN GameMenuControlMenuType = "outward_appearance_filter_hidden"
	GameMenuControlMenuType_SECOND_PASWORD GameMenuControlMenuType = "second_pasword"
	GameMenuControlMenuType_IMMEDIATE_ESCAPE GameMenuControlMenuType = "immediate_escape"
	GameMenuControlMenuType_CALLCENTER GameMenuControlMenuType = "callcenter"
	GameMenuControlMenuType_SURVAY GameMenuControlMenuType = "survay"
	GameMenuControlMenuType_PETITION GameMenuControlMenuType = "petition"
	GameMenuControlMenuType_TGOS GameMenuControlMenuType = "tgos"
	GameMenuControlMenuType_HELP GameMenuControlMenuType = "help"
	GameMenuControlMenuType_HUD_CUSTOMIZE GameMenuControlMenuType = "hud_customize"
	GameMenuControlMenuType_SYSTEM_OPTION GameMenuControlMenuType = "system_option"
	GameMenuControlMenuType_CHANGE_CHANNEL GameMenuControlMenuType = "change_channel"
	GameMenuControlMenuType_RETURN_TO_ARENA_LOBBY GameMenuControlMenuType = "return_to_arena_lobby"
	GameMenuControlMenuType_RETURN_WORLD_SERVER GameMenuControlMenuType = "return_world_server"
	GameMenuControlMenuType_SELECT_CHARACTER GameMenuControlMenuType = "select_character"
	GameMenuControlMenuType_LOG_OUT GameMenuControlMenuType = "log_out"
	GameMenuControlMenuType_EXIT_GAME GameMenuControlMenuType = "exit_game"
	GameMenuControlMenuType_GAME_OPTION_TYPE_EXIT_GAME GameMenuControlMenuType = "game_option_type_exit_game"
	GameMenuControlMenuType_POWER_BOOK GameMenuControlMenuType = "power_book"
	GameMenuControlMenuType_WEB_CHARACTER_INFO GameMenuControlMenuType = "web_character_info"
	GameMenuControlMenuType_DELIVERY GameMenuControlMenuType = "delivery"
	GameMenuControlMenuType_AUCTION GameMenuControlMenuType = "auction"
	GameMenuControlMenuType_CROSS GameMenuControlMenuType = "cross"
	GameMenuControlMenuType_CRAFT GameMenuControlMenuType = "craft"
	GameMenuControlMenuType_SEARCH_PARTY GameMenuControlMenuType = "search_party"
	GameMenuControlMenuType_GUILD GameMenuControlMenuType = "guild"
	GameMenuControlMenuType_BLACKLIST GameMenuControlMenuType = "blacklist"
	GameMenuControlMenuType_PHOTO_ALBUM GameMenuControlMenuType = "photo_album"
	GameMenuControlMenuType_WARDROBE GameMenuControlMenuType = "wardrobe"
	GameMenuControlMenuType_WARDROBE2 GameMenuControlMenuType = "wardrobe2"
	GameMenuControlMenuType_ATTENDNACE GameMenuControlMenuType = "attendnace"
	GameMenuControlMenuType_ATTENDNACE_BENEFIT GameMenuControlMenuType = "attendnace_benefit"
	GameMenuControlMenuType_WEB_CONTENTS_GUIDE GameMenuControlMenuType = "web_contents_guide"
	GameMenuControlMenuType_WEB_EVENT_GUIDE GameMenuControlMenuType = "web_event_guide"
	GameMenuControlMenuType_NSHOP GameMenuControlMenuType = "nshop"
	GameMenuControlMenuType_PUSH_REWARD GameMenuControlMenuType = "push_reward"
	GameMenuControlMenuType_APPEARANCE_PICTORIAL_BOOK GameMenuControlMenuType = "appearance_pictorial_book"
	GameMenuControlMenuType_SANDBOX GameMenuControlMenuType = "sandbox"
	GameMenuControlMenuType_DUEL_LOBBY_RETURN_TO_WORLD GameMenuControlMenuType = "duel_lobby_return_to_world"
	GameMenuControlMenuType_DUNGEON_LOBBY_RETURN_TO_WORLD GameMenuControlMenuType = "dungeon_lobby_return_to_world"
	GameMenuControlMenuType_DUEL_LOBBY_LEAVE_ROOM GameMenuControlMenuType = "duel_lobby_leave_room"
	GameMenuControlMenuType_GUILD_CUSTOMIZE_LEAVE GameMenuControlMenuType = "guild_customize_leave"
	GameMenuControlMenuType_DUNGEON_GUIDE GameMenuControlMenuType = "dungeon_guide"
	GameMenuControlMenuType_RELIC GameMenuControlMenuType = "relic"
	GameMenuControlMenuType_JPN_DUNGEON_GUIDE GameMenuControlMenuType = "jpn_dungeon_guide"
	GameMenuControlMenuType_LEAVE_ATTRACTION GameMenuControlMenuType = "leave_attraction"
	GameMenuControlMenuType_JPN_PAYMENT GameMenuControlMenuType = "jpn_payment"
	GameMenuControlMenuType_JPN_COMMERCE GameMenuControlMenuType = "jpn_commerce"
	GameMenuControlMenuType_CONTENT_RATING GameMenuControlMenuType = "content_rating"
	GameMenuControlMenuType_FISH_COLLECTING GameMenuControlMenuType = "fish_collecting"
	GameMenuControlMenuType_GUIDE_MOVIE GameMenuControlMenuType = "guide_movie"
	GameMenuControlMenuType_PVP_DATA GameMenuControlMenuType = "pvp_data"
	GameMenuControlMenuType_ZONE_EXIT GameMenuControlMenuType = "zone_exit"
	GameMenuControlMenuType_LEVELUP_REWARD GameMenuControlMenuType = "levelup_reward"
	GameMenuControlMenuType_WEB_PROBABILITY GameMenuControlMenuType = "web_probability"
	GameMenuControlMenuType_RENEWAL_INTERSERVER_DUNGEON GameMenuControlMenuType = "renewal_interserver_dungeon"
	GameMenuControlMenuType_RENEWAL_PARTY_SEARCH GameMenuControlMenuType = "renewal_party_search"
	GameMenuControlMenuType_RENEWAL_PUBLIC_RAID GameMenuControlMenuType = "renewal_public_raid"
	GameMenuControlMenuType_RENEWAL_PUBLIC_RAID3 GameMenuControlMenuType = "renewal_public_raid3"
	GameMenuControlMenuType_RENEWAL_PUBLIC_RAID2 GameMenuControlMenuType = "renewal_public_raid2"
	GameMenuControlMenuType_RENEWAL_JOURNAL GameMenuControlMenuType = "renewal_journal"
	GameMenuControlMenuType_RENEWAL_MAP GameMenuControlMenuType = "renewal_map"
	GameMenuControlMenuType_RENEWAL_CRAFT GameMenuControlMenuType = "renewal_craft"
	GameMenuControlMenuType_RENEWAL_FISH_COLLECTING GameMenuControlMenuType = "renewal_fish_collecting"
	GameMenuControlMenuType_RENEWAL_SKILL_TRAINING_ROOM GameMenuControlMenuType = "renewal_skill_training_room"
	GameMenuControlMenuType_RENEWAL_CONTENTS_JOURNAL_2 GameMenuControlMenuType = "renewal_contents_journal_2"
	GameMenuControlMenuType_RENEWAL_GAME_INFORMATION GameMenuControlMenuType = "renewal_game_information"
	GameMenuControlMenuType_RENEWAL_DUNGEON_GUIDE GameMenuControlMenuType = "renewal_dungeon_guide"
	GameMenuControlMenuType_RENEWAL_WEB_CONTENTS_GUIDE GameMenuControlMenuType = "renewal_web_contents_guide"
	GameMenuControlMenuType_RENEWAL_JPN_DUNGEON_GUIDE GameMenuControlMenuType = "renewal_jpn_dungeon_guide"
	GameMenuControlMenuType_RENEWAL_CUSTOMIZE GameMenuControlMenuType = "renewal_customize"
	GameMenuControlMenuType_RENEWAL_WEB_CHARACTER_INFO GameMenuControlMenuType = "renewal_web_character_info"
	GameMenuControlMenuType_RENEWAL_JUMPING_LEVEL GameMenuControlMenuType = "renewal_jumping_level"
	GameMenuControlMenuType_RENEWAL_JOB_CHANGE GameMenuControlMenuType = "renewal_job_change"
	GameMenuControlMenuType_RENEWAL_ACHIEVEMENT GameMenuControlMenuType = "renewal_achievement"
	GameMenuControlMenuType_RENEWAL_ACCOUNT_CONTENTS GameMenuControlMenuType = "renewal_account_contents"
	GameMenuControlMenuType_RENEWAL_INVENTORY GameMenuControlMenuType = "renewal_inventory"
	GameMenuControlMenuType_RENEWAL_SKILLTRAINING GameMenuControlMenuType = "renewal_skilltraining"
	GameMenuControlMenuType_RENEWAL_SLATE GameMenuControlMenuType = "renewal_slate"
	GameMenuControlMenuType_RENEWAL_MUSEUM GameMenuControlMenuType = "renewal_museum"
	GameMenuControlMenuType_RENEWAL_WARDROBE2 GameMenuControlMenuType = "renewal_wardrobe2"
	GameMenuControlMenuType_RENEWAL_PERSONAL_CUSTOMIZE GameMenuControlMenuType = "renewal_personal_customize"
	GameMenuControlMenuType_RENEWAL_WARDROBE GameMenuControlMenuType = "renewal_wardrobe"
	GameMenuControlMenuType_RENEWAL_SANDBOX GameMenuControlMenuType = "renewal_sandbox"
	GameMenuControlMenuType_RENEWAL_FRIENDS GameMenuControlMenuType = "renewal_friends"
	GameMenuControlMenuType_RENEWAL_POWER_BOOK GameMenuControlMenuType = "renewal_power_book"
	GameMenuControlMenuType_RENEWAL_GUILD GameMenuControlMenuType = "renewal_guild"
	GameMenuControlMenuType_RENEWAL_AUCTION GameMenuControlMenuType = "renewal_auction"
	GameMenuControlMenuType_RENEWAL_RANKING GameMenuControlMenuType = "renewal_ranking"
	GameMenuControlMenuType_RENEWAL_RANKING2 GameMenuControlMenuType = "renewal_ranking2"
	GameMenuControlMenuType_RENEWAL_DELIVERY GameMenuControlMenuType = "renewal_delivery"
	GameMenuControlMenuType_RENEWAL_QQ GameMenuControlMenuType = "renewal_qq"
	GameMenuControlMenuType_RENEWAL_PVP_DATA GameMenuControlMenuType = "renewal_pvp_data"
	GameMenuControlMenuType_RENEWAL_PHOTO_ALBUM GameMenuControlMenuType = "renewal_photo_album"
	GameMenuControlMenuType_RENEWAL_ATTENDANCE_TIMETABLE GameMenuControlMenuType = "renewal_attendance_timetable"
	GameMenuControlMenuType_RENEWAL_ATTENDNACE GameMenuControlMenuType = "renewal_attendnace"
	GameMenuControlMenuType_RENEWAL_ATTENDNACE_BENEFIT GameMenuControlMenuType = "renewal_attendnace_benefit"
	GameMenuControlMenuType_RENEWAL_GOODS GameMenuControlMenuType = "renewal_goods"
	GameMenuControlMenuType_RENEWAL_NSHOP GameMenuControlMenuType = "renewal_nshop"
	GameMenuControlMenuType_RENEWAL_TENCENT_INGAMESHOP GameMenuControlMenuType = "renewal_tencent_ingameshop"
	GameMenuControlMenuType_RENEWAL_NP_AUCTION GameMenuControlMenuType = "renewal_np_auction"
	GameMenuControlMenuType_RENEWAL_DRAGON_JADE_SHOP GameMenuControlMenuType = "renewal_dragon_jade_shop"
	GameMenuControlMenuType_RENEWAL_MENTORING GameMenuControlMenuType = "renewal_mentoring"
	GameMenuControlMenuType_RENEWAL_INGAME_NOTICE GameMenuControlMenuType = "renewal_ingame_notice"
	GameMenuControlMenuType_RENEWAL_TENCENT_EVENT_NOTICE GameMenuControlMenuType = "renewal_tencent_event_notice"
	GameMenuControlMenuType_RENEWAL_TENCENT_COMMUNITY_EVENT GameMenuControlMenuType = "renewal_tencent_community_event"
	GameMenuControlMenuType_RENEWAL_GOODS_STORE GameMenuControlMenuType = "renewal_goods_store"
	GameMenuControlMenuType_RENEWAL_RANDOM_STORE GameMenuControlMenuType = "renewal_random_store"
	GameMenuControlMenuType_RENEWAL_BOARDGACHA GameMenuControlMenuType = "renewal_boardgacha"
	GameMenuControlMenuType_RENEWAL_TREASUREBOARD GameMenuControlMenuType = "renewal_treasureboard"
	GameMenuControlMenuType_RENEWAL_WEB_EVENT_GUIDE GameMenuControlMenuType = "renewal_web_event_guide"
	GameMenuControlMenuType_RENEWAL_GLYPH_INVENTORY GameMenuControlMenuType = "renewal_glyph_inventory"
	GameMenuControlMenuType_RENEWAL_CONSTEALLTION GameMenuControlMenuType = "renewal_constealltion"
	GameMenuControlMenuType_RENEWAL_PUBLIC_RAID5 GameMenuControlMenuType = "renewal_public_raid5"
	GameMenuControlMenuType_RENEWAL_SEALEDDUNGEONREWARD GameMenuControlMenuType = "renewal_sealeddungeonreward"
	GameMenuControlMenuType_RENEWAL_INTER_BATTLE_FIELD GameMenuControlMenuType = "renewal_inter_battle_field"
	GameMenuControlMenuType_RENEWAL_GUERRILLA_EVENT1 GameMenuControlMenuType = "renewal_guerrilla_event1"
	GameMenuControlMenuType_RENEWAL_GUERRILLA_EVENT2 GameMenuControlMenuType = "renewal_guerrilla_event2"
	GameMenuControlMenuType_RENEWAL_GUERRILLA_EVENT3 GameMenuControlMenuType = "renewal_guerrilla_event3"
	GameMenuControlMenuType_RENEWAL_WANTED_MISSION GameMenuControlMenuType = "renewal_wanted_mission"
	GameMenuControlMenuType_RENEWAL_EXPEDITION GameMenuControlMenuType = "renewal_expedition"
	GameMenuControlMenuType_RENEWAL_NEOPASS GameMenuControlMenuType = "renewal_neopass"
	GameMenuControlMenuType_RENEWAL_WORLDACHIVEMENT GameMenuControlMenuType = "renewal_worldachivement"
	GameMenuControlMenuType_RENEWAL_RACOON_STORE GameMenuControlMenuType = "renewal_racoon_store"
	GameMenuControlMenuType_RENEWAL_NOTIFICATION_CENTER GameMenuControlMenuType = "renewal_notification_center"
)

func (t *GameMenuControlMenuType) UnmarshalText(text []byte) error {
	*t = GameMenuControlMenuType(string(text))
	return nil
}


// GameMenuControlRestrictGameoptionDisplayType 枚举类型定义
type GameMenuControlRestrictGameoptionDisplayType string

const (
	GameMenuControlRestrictGameoptionDisplayType_HIDE GameMenuControlRestrictGameoptionDisplayType = "hide"
	GameMenuControlRestrictGameoptionDisplayType_LOCK GameMenuControlRestrictGameoptionDisplayType = "lock"
)

func (t *GameMenuControlRestrictGameoptionDisplayType) UnmarshalText(text []byte) error {
	*t = GameMenuControlRestrictGameoptionDisplayType(string(text))
	return nil
}


// GameMenuControlRestrictContentType 枚举类型定义
type GameMenuControlRestrictContentType string

const (
	GameMenuControlRestrictContentType_NONE GameMenuControlRestrictContentType = "none"
	GameMenuControlRestrictContentType_GAMEOPTION GameMenuControlRestrictContentType = "gameoption"
	GameMenuControlRestrictContentType_SYSTEM_MENU GameMenuControlRestrictContentType = "system-menu"
	GameMenuControlRestrictContentType_ALL GameMenuControlRestrictContentType = "all"
)

func (t *GameMenuControlRestrictContentType) UnmarshalText(text []byte) error {
	*t = GameMenuControlRestrictContentType(string(text))
	return nil
}

