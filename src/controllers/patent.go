package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ListPatents(c *gin.Context) {
	projectIDStr := c.Query("project_id")
	var patents interface{}
	var err error
	if projectIDStr != "" {
		pid, _ := strconv.ParseInt(projectIDStr, 10, 64)
		patents, err = services.ListPatentsByProject(pid)
	} else {
		patents, err = services.ListPatents()
	}
	if err != nil {
		c.HTML(http.StatusInternalServerError, "patents/list.html", gin.H{"Error": "获取专利列表失败"})
		return
	}
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "patents/list.html", gin.H{
		"Title":    "专利申报",
		"Patents":  patents,
		"Projects": projects,
	})
}

func ShowCreatePatent(c *gin.Context) {
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "patents/create.html", gin.H{
		"Title":    "新增专利",
		"Projects": projects,
	})
}

func CreatePatent(c *gin.Context) {
	projectID, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)
	name := c.PostForm("name")
	patentType := c.PostForm("type")
	inventors := c.PostForm("inventors")
	appDate := c.PostForm("application_date")
	appNo := c.PostForm("application_no")
	status := c.PostForm("status")
	if projectID == 0 || name == "" {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "patents/create.html", gin.H{
			"Title":    "新增专利",
			"Projects": projects,
			"Error":    "项目和专利名称不能为空",
		})
		return
	}
	err := services.CreatePatent(projectID, name, patentType, inventors, appDate, appNo, status)
	if err != nil {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "patents/create.html", gin.H{
			"Title":    "新增专利",
			"Projects": projects,
			"Error":    "创建失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/patents")
}

func DetailPatent(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	patent, err := services.GetPatentByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "patents/detail.html", gin.H{"Error": "专利不存在"})
		return
	}
	c.HTML(http.StatusOK, "patents/detail.html", gin.H{
		"Title":  "专利详情",
		"Patent": patent,
	})
}

func DeletePatent(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	services.DeletePatent(id)
	c.Redirect(http.StatusFound, "/patents")
}
