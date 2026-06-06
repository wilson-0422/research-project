package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ListExperiments(c *gin.Context) {
	projectIDStr := c.Query("project_id")
	var experiments interface{}
	var err error
	if projectIDStr != "" {
		pid, _ := strconv.ParseInt(projectIDStr, 10, 64)
		experiments, err = services.ListExperimentsByProject(pid)
	} else {
		experiments, err = services.ListExperiments()
	}
	if err != nil {
		c.HTML(http.StatusInternalServerError, "experiments/list.html", gin.H{"Error": "获取实验记录失败"})
		return
	}
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "experiments/list.html", gin.H{
		"Title":       "实验记录",
		"Experiments": experiments,
		"Projects":    projects,
	})
}

func ShowCreateExperiment(c *gin.Context) {
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "experiments/create.html", gin.H{
		"Title":    "新增实验记录",
		"Projects": projects,
	})
}

func CreateExperiment(c *gin.Context) {
	projectID, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)
	name := c.PostForm("name")
	description := c.PostForm("description")
	researcher := c.PostForm("researcher")
	date := c.PostForm("date")
	results := c.PostForm("results")
	status := c.PostForm("status")
	if projectID == 0 || name == "" || date == "" {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "experiments/create.html", gin.H{
			"Title":    "新增实验记录",
			"Projects": projects,
			"Error":    "项目、实验名称和日期不能为空",
		})
		return
	}
	err := services.CreateExperiment(projectID, name, description, researcher, date, results, status)
	if err != nil {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "experiments/create.html", gin.H{
			"Title":    "新增实验记录",
			"Projects": projects,
			"Error":    "创建失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/experiments")
}

func DetailExperiment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	experiment, err := services.GetExperimentByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "experiments/detail.html", gin.H{"Error": "实验记录不存在"})
		return
	}
	c.HTML(http.StatusOK, "experiments/detail.html", gin.H{
		"Title":      "实验详情",
		"Experiment": experiment,
	})
}

func DeleteExperiment(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	services.DeleteExperiment(id)
	c.Redirect(http.StatusFound, "/experiments")
}
