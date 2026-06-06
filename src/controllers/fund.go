package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ListFunds(c *gin.Context) {
	projectIDStr := c.Query("project_id")
	var funds interface{}
	var err error
	if projectIDStr != "" {
		pid, _ := strconv.ParseInt(projectIDStr, 10, 64)
		funds, err = services.ListFundsByProject(pid)
	} else {
		funds, err = services.ListFunds()
	}
	if err != nil {
		c.HTML(http.StatusInternalServerError, "funds/list.html", gin.H{"Error": "获取经费列表失败"})
		return
	}
	projects, _ := services.ListProjects()
	totalIncome, _ := services.GetTotalIncome()
	totalExpense, _ := services.GetTotalExpense()
	c.HTML(http.StatusOK, "funds/list.html", gin.H{
		"Title":        "经费管理",
		"Funds":        funds,
		"Projects":     projects,
		"TotalIncome":  totalIncome,
		"TotalExpense": totalExpense,
		"Balance":      totalIncome - totalExpense,
	})
}

func ShowCreateFund(c *gin.Context) {
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "funds/create.html", gin.H{
		"Title":    "新增经费记录",
		"Projects": projects,
	})
}

func CreateFund(c *gin.Context) {
	projectID, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)
	amount, _ := strconv.ParseFloat(c.PostForm("amount"), 64)
	fundType := c.PostForm("type")
	category := c.PostForm("category")
	description := c.PostForm("description")
	date := c.PostForm("date")
	if projectID == 0 || amount == 0 || fundType == "" || date == "" {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "funds/create.html", gin.H{
			"Title":    "新增经费记录",
			"Projects": projects,
			"Error":    "项目、金额、类型和日期不能为空",
		})
		return
	}
	err := services.CreateFund(projectID, amount, fundType, category, description, date)
	if err != nil {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "funds/create.html", gin.H{
			"Title":    "新增经费记录",
			"Projects": projects,
			"Error":    "创建失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/funds")
}

func DetailFund(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	fund, err := services.GetFundByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "funds/detail.html", gin.H{"Error": "经费记录不存在"})
		return
	}
	c.HTML(http.StatusOK, "funds/detail.html", gin.H{
		"Title": "经费详情",
		"Fund":  fund,
	})
}

func DeleteFund(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	services.DeleteFund(id)
	c.Redirect(http.StatusFound, "/funds")
}
