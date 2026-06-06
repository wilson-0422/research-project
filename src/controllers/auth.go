package controllers

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/login.html", gin.H{
		"Title": "登录",
	})
}

func Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	if username == "" || password == "" {
		c.HTML(http.StatusOK, "auth/login.html", gin.H{
			"Title": "登录",
			"Error": "用户名和密码不能为空",
		})
		return
	}
	user, err := services.VerifyPassword(username, password)
	if err != nil {
		c.HTML(http.StatusOK, "auth/login.html", gin.H{
			"Title": "登录",
			"Error": "用户名或密码错误",
		})
		return
	}
	session := sessions.Default(c)
	session.Set("userID", user.ID)
	session.Set("username", user.Username)
	session.Set("userRole", user.Role)
	session.Set("userName", user.Name)
	session.Save()
	c.Redirect(http.StatusFound, "/")
}

func ShowRegister(c *gin.Context) {
	c.HTML(http.StatusOK, "auth/register.html", gin.H{
		"Title": "注册",
	})
}

func Register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	name := c.PostForm("name")
	email := c.PostForm("email")
	if username == "" || password == "" || name == "" {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{
			"Title": "注册",
			"Error": "用户名、密码和姓名不能为空",
		})
		return
	}
	if services.UserExists(username) {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{
			"Title": "注册",
			"Error": "用户名已存在",
		})
		return
	}
	err := services.CreateUser(username, password, "user", name, email)
	if err != nil {
		c.HTML(http.StatusOK, "auth/register.html", gin.H{
			"Title": "注册",
			"Error": "注册失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/login")
}

func Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusFound, "/login")
}
