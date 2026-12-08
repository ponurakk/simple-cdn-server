package main

import (
	"cdn-server/api"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func index(config api.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		data := `<form hx-post="/logout" hx-swap="outerHTML" hx-trigger="submit" class="uk-form-stacked" id="loginForm">
    <input type="text" class="uk-input" placeholder="Token" name="token" value="******" disabled>
    <button type="submit" class="uk-button uk-button-primary">Logout</button>
    </form>`

		tokenString, err := ctx.Cookie("jwt")
		if err != nil {
			data = `<form hx-post="/login" hx-swap="outerHTML" hx-trigger="submit" class="uk-form-stacked" id="loginForm">
      <input type="text" class="uk-input" placeholder="Token" name="token">
      <button type="submit" class="uk-button uk-button-primary">Login</button>
      </form>`
		}

		token, err := api.ValidateToken(config, tokenString)

		if err != nil || !token.Valid {
			data = `<form hx-post="/login" hx-swap="outerHTML" hx-trigger="submit" class="uk-form-stacked" id="loginForm">
      <input type="text" class="uk-input" placeholder="Token" name="token">
      <button type="submit" class="uk-button uk-button-primary">Login</button>
      </form>`
		}

		ctx.HTML(http.StatusOK, "index.html", gin.H{"form": template.HTML(data)})
	}
}

func main() {
	config, err := api.ReadConfig()
	if err != nil {
		fmt.Println("Error reading config:", err)
		return
	}

	jsonData, err := os.ReadFile("info.json")
	if err != nil {
		fmt.Println("Error reading json:", err)
		return
	}

	var data []api.FileInfo
	if err := json.Unmarshal(jsonData, &data); err != nil {
		fmt.Println("Error parsing json:", err)
		return
	}

	for i, entry := range data {
		if entry.CreatedAt == "" {
			fileInfo, err := os.Stat("files/" + entry.FileName)
			if err != nil {
				fmt.Println("Error:", err)
				continue
			}

			data[i].CreatedAt = fileInfo.ModTime().Format("2006-01-02")
		}
	}

	updatedJSON, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	if err := os.WriteFile("info.json", updatedJSON, 0644); err != nil {
		fmt.Println("Error:", err)
		return
	}

	router := gin.Default()
	router.MaxMultipartMemory = 8 << 20
	router.GET("/files/:file", api.FileGet)
	router.GET("/files/v/:file", api.FileGetView)
	router.LoadHTMLGlob("templates/*")

	router.GET("/", index(config))

	router.POST("/login", api.Login(config))

	// Authenticated routes
	authenticated := router.Group("/")
	authenticated.Use(api.AuthMiddleware(config))
	{
		authenticated.POST("/logout", api.Logout)
		authenticated.POST("/", api.FileSend)
		authenticated.GET("/list", api.FilesList)
		authenticated.DELETE("/files/:file", api.FileDelete)
	}

	router.Run(":" + config.Port)
}
