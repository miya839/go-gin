package main

import (
	"net/http"
	"fmt"
	"github.com/gin-gonic/gin"
	"log"
	"time"
)

func handler(c *gin.Context) {

	name := c.Query("name")

	// 取得したデータをJSON形式でレスポンスとして返す
	if name == "" {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, gin api server!",
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("Hello, %s", name),
		})
	}
}

func helloPathHandler(c *gin.Context) {
	// 1. パスパラメータの取得
	name := c.Param("name")

	// 抽出したIDが空でないか、または追加でバリデーションを行う
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "name is missing",
		})
	}

	// 取得したデータをJSON形式でレスポンスとして返す
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("Hello, %s", name),
	})
}

// User構造体: クライアントから受け取るJSONデータに対応するGoの構造体
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// userCreateHandler は新しいユーザーを作成するためのPOSTリクエストを処理します。
func userCreateHandler(c *gin.Context) {
	// 1. 構造体の定義
	user := new(User)

	// 2．リクエストボディのJSON/XML/Formデータを構造体 'user' にバインド
	if err := c.Bind(user); err != nil {
		// バインドエラー（例: 不正なJSON形式）が発生した場合
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "リクエストボディの形式が不正です。",
		})
	}

	// ここでデータベースにデータを保存するなどの実際の処理を行います
	log.Printf("Received new user: Name=%s, Email=%s", user.Name, user.Email)

	c.JSON(http.StatusOK, user)
}

// userModifyHandler はユーザーを更新するためのPUTリクエストを処理します。
func userModifyHandler(c *gin.Context) {
	// 1. 構造体の定義
	user := new(User)

	// 2．リクエストボディのJSON/XML/Formデータを構造体 'user' にバインド
	if err := c.Bind(user); err != nil {
		// バインドエラー（例: 不正なJSON形式）が発生した場合
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "リクエストボディの形式が不正です。",
		})
	}

	// ここでデータベースにデータを保存するなどの実際の処理を行います
	log.Printf("Received new user: Name=%s, Email=%s", user.Name, user.Email)

	c.JSON(http.StatusNoContent, nil)
}

func SimpleLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		t := time.Now()

		// リクエスト前の処理
		fmt.Printf("➡️ [Middleware] Request started for path: %s\n", c.Request.URL.Path)

		// c.Next() を呼び出すことで、この後のルーティングハンドラ（または次のミドルウェア）に処理を渡します
		c.Next()

		// リクエスト後の処理 (ハンドラがレスポンスを返した後)
		latency := time.Since(t)
		status := c.Writer.Status()

		fmt.Printf("⬅️ [Middleware] Request finished. Status: %d, Latency: %v\n", status, latency)
	}
}

// メイン関数
func main() {
	// 1. Ginルーターを作成
	router := gin.Default()

	// 2. ルート（エンドポイント）の定義

	// GET /ping のルート定義
	// リクエストを受け取るとJSONで {"message": "pong"} を返す
	helloGroup := router.Group("/hello")
	{
		helloGroup.Use(SimpleLogger())
		helloGroup.GET("/", handler)
		helloGroup.GET("/:name", helloPathHandler)
	}

	userGroup := router.Group("/users")
	{
		userGroup.POST("/", userCreateHandler)
		userGroup.PUT("/", userModifyHandler)
	}

	// 3. サーバーの起動
	// ポート8080でリクエストの待ち受けを開始します
	router.Run(":8080") 
}