package handlers

import (
	"html/template"
	"log"
	"net/http"

	"bnszs-data/templates"
)

// HomeHandler 首页处理器
type HomeHandler struct {
}

// 创建主页处理器
func NewHomeHandler() *HomeHandler {
	return &HomeHandler{}
}

func (h *HomeHandler) HandleHome(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// 使用内嵌模板
	tmpl, err := template.New("index.html").Parse(templates.IndexHTML)
	if err != nil {
		log.Printf("解析模板失败: %v", err)
		http.Error(w, "服务器内部错误", http.StatusInternalServerError)
		return
	}

	// 执行模板
	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Printf("执行模板失败: %v", err)
		http.Error(w, "服务器内部错误", http.StatusInternalServerError)
		return
	}
}
