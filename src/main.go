package main

import (
	"html/template"
	"io/fs"
	"log"
	"os"
	"path/filepath"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"research-project/src/config"
	"research-project/src/routes"
)

func loadTemplates(dir string) *template.Template {
	t := template.New("")
	t.Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
		"sub": func(a, b int) int { return a - b },
		"mul": func(a, b int) int { return a * b },
		"seq": func(n int) []int {
			s := make([]int, n)
			for i := range s {
				s[i] = i + 1
			}
			return s
		},
	})
	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		content, rerr := os.ReadFile(path)
		if rerr != nil {
			return nil
		}
		template.Must(t.New(rel).Parse(string(content)))
		return nil
	})
	return t
}

func main() {
	config.InitDB()
	Seed()

	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	store := cookie.NewStore([]byte(config.SessionKey))
	r.Use(sessions.Sessions("research_session", store))

	t := loadTemplates("templates")
	r.SetHTMLTemplate(t)

	r.Static("/static", "./static")

	r.Use(func(c *gin.Context) {
		session := sessions.Default(c)
		c.Set("username", session.Get("username"))
		c.Set("userName", session.Get("userName"))
		c.Set("userRole", session.Get("userRole"))
		c.Next()
	})

	routes.SetupRoutes(r)

	log.Printf("服务器启动于 http://localhost:%s", config.AppPort)
	if err := r.Run(":" + config.AppPort); err != nil {
		log.Fatal(err)
	}
}
