package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ListCooperations(c *gin.Context) {
	projectIDStr := c.Query("project_id")
	var cooperations interface{}
	var err error
	if projectIDStr != "" {
		pid, _ := strconv.ParseInt(projectIDStr, 10, 64)
		cooperations, err = services.ListCooperationsByProject(pid)
	} else {
		cooperations, err = services.ListCooperations()
	}
	if err != nil {
		c.HTML(http.StatusInternalServerError, "cooperations/list.html", gin.H{"Error": "获取合作记录失败"})
		return
	}
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "cooperations/list.html", gin.H{
		"Title":        "校企合作",
		"Cooperations": cooperations,
		"Projects":     projects,
	})
}

func ShowCreateCooperation(c *gin.Context) {
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "cooperations/create.html", gin.H{
		"Title":    "新增合作记录",
		"Projects": projects,
	})
}

func CreateCooperation(c *gin.Context) {
	projectID, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)
	enterpriseName := c.PostForm("enterprise_name")
	contactPerson := c.PostForm("contact_person")
	contactPhone := c.PostForm("contact_phone")
	coopType := c.PostForm("cooperation_type")
	startDate := c.PostForm("start_date")
	endDate := c.PostForm("end_date")
	description := c.PostForm("description")
	status := c.PostForm("status")
	if projectID == 0 || enterpriseName == "" {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "cooperations/create.html", gin.H{
			"Title":    "新增合作记录",
			"Projects": projects,
			"Error":    "项目和企业名称不能为空",
		})
		return
	}
	err := services.CreateCooperation(projectID, enterpriseName, contactPerson, contactPhone, coopType, startDate, endDate, description, status)
	if err != nil {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "cooperations/create.html", gin.H{
			"Title":    "新增合作记录",
			"Projects": projects,
			"Error":    "创建失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/cooperations")
}

func DetailCooperation(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	cooperation, err := services.GetCooperationByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "cooperations/detail.html", gin.H{"Error": "合作记录不存在"})
		return
	}
	c.HTML(http.StatusOK, "cooperations/detail.html", gin.H{
		"Title":       "合作详情",
		"Cooperation": cooperation,
	})
}

func DeleteCooperation(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	services.DeleteCooperation(id)
	c.Redirect(http.StatusFound, "/cooperations")
}
