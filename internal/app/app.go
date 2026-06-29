package app

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"
)

// Run はコンポジションルート。リポジトリの生成・注入・ルート登録をここに集約する。
func Run() {
	r := gin.Default()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
