package main

import (
	"log"
	"net/http"
	"os"

	"bnszs-data/handlers"
	"bnszs-data/models"
	"bnszs-data/models/game"
	"bnszs-data/static"

	"github.com/gorilla/mux"
)

// 加载所有游戏模型
func LoadAllModels(dataDir string) *handlers.GameData {
	log.Println("开始加载游戏数据...")

	data := &handlers.GameData{
		Tables: make(map[string]interface{}),
	}
	data.Tables["texts"] = models.LoadModels[game.Text](dataDir)
	data.Tables["items"] = models.LoadModels[game.Item](dataDir)
	data.Tables["npcs"] = models.LoadModels[game.Npc](dataDir)
	data.Tables["quests"] = models.LoadModels[game.Quest](dataDir)
	data.Tables["skills"] = models.LoadModels[game.Skill](dataDir)
	data.Tables["world-account-card"] = models.LoadModels[game.WorldAccountCard](dataDir)
	data.Tables["world-account-card-collection"] = models.LoadModels[game.WorldAccountCardCollection](dataDir)
	return data
}

func main() {
	// 初始化数据路径
	dataPath := "./data"
	if len(os.Args) > 1 {
		dataPath = os.Args[1]
	}

	// 加载数据
	log.Println("正在启动剑灵数据查询系统...")
	gameData := LoadAllModels(dataPath)
	startHTTPserver(gameData)
}

// 启动网页服务
func startHTTPserver(data *handlers.GameData) {
	// 初始化handlers
	homeHandler := handlers.NewHomeHandler()
	itemHandler := handlers.NewItemHandler(data)
	worldAccountCardHandler := handlers.NewWorldAccountCardHandler(data)

	// 首页路由
	r := mux.NewRouter()
	r.HandleFunc("/", homeHandler.HandleHome).Methods("GET")
	r.HandleFunc("/items/{id}", itemHandler.HandleItemDetail).Methods("GET")
	r.HandleFunc("/world-account-card/{id}", worldAccountCardHandler.HandleWorldAccountCardDetail).Methods("GET")

	// 接口路由
	r.HandleFunc("/api/items", itemHandler.HandleItems).Methods("GET")
	r.HandleFunc("/api/world-account-cards", worldAccountCardHandler.HandleWorldAccountCardCollections).Methods("GET")

	// 静态文件服务 (使用内嵌文件)
	r.HandleFunc("/static/css/main.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		w.Write([]byte(static.MainCSS))
	})

	// 静态JS文件服务
	r.HandleFunc("/static/js/app.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/javascript")
		w.Write([]byte(static.AppJS))
	})

	// 启动服务器
	port := ":52002"
	log.Printf("服务器启动成功！")
	log.Printf("访问地址: http://localhost%s", port)

	if err := http.ListenAndServe(port, r); err != nil {
		log.Fatal("服务器启动失败:", err)
	}
}
