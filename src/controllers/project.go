package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ListProjects(c *gin.Context) {
	projects, err := services.ListProjects()
	if err != nil {
		c.HTML(http.StatusInternalServerError, "projects/list.html", gin.H{"Error": "获取项目列表失败"})
		return
	}
	c.HTML(http.StatusOK, "projects/list.html", gin.H{
		"Title":    "项目管理",
		"Projects": projects,
	})
}

func ShowCreateProject(c *gin.Context) {
	c.HTML(http.StatusOK, "projects/create.html", gin.H{
		"Title": "创建项目",
	})
}

func CreateProject(c *gin.Context) {
	name := c.PostForm("name")
	description := c.PostForm("description")
	pi := c.PostForm("principal_investigator")
	department := c.PostForm("department")
	status := c.PostForm("status")
	startDate := c.PostForm("start_date")
	endDate := c.PostForm("end_date")
	budget, _ := strconv.ParseFloat(c.PostForm("budget"), 64)
	if name == "" || pi == "" || startDate == "" {
		c.HTML(http.StatusOK, "projects/create.html", gin.H{
			"Title": "创建项目",
			"Error": "项目名称、负责人和开始日期不能为空",
		})
		return
	}
	err := services.CreateProject(name, description, pi, department, status, startDate, endDate, budget)
	if err != nil {
		c.HTML(http.StatusOK, "projects/create.html", gin.H{
			"Title": "创建项目",
			"Error": "创建失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/projects")
}

func DetailProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	project, err := services.GetProjectByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "projects/detail.html", gin.H{"Error": "项目不存在"})
		return
	}
	funds, _ := services.ListFundsByProject(id)
	experiments, _ := services.ListExperimentsByProject(id)
	papers, _ := services.ListPapersByProject(id)
	patents, _ := services.ListPatentsByProject(id)
	cooperations, _ := services.ListCooperationsByProject(id)
	c.HTML(http.StatusOK, "projects/detail.html", gin.H{
		"Title":        project.Name,
		"Project":      project,
		"Funds":        funds,
		"Experiments":  experiments,
		"Papers":       papers,
		"Patents":      patents,
		"Cooperations": cooperations,
	})
}

func ShowEditProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	project, err := services.GetProjectByID(id)
	if err != nil {
		c.Redirect(http.StatusFound, "/projects")
		return
	}
	c.HTML(http.StatusOK, "projects/edit.html", gin.H{
		"Title":   "编辑项目",
		"Project": project,
	})
}

func UpdateProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	name := c.PostForm("name")
	description := c.PostForm("description")
	pi := c.PostForm("principal_investigator")
	department := c.PostForm("department")
	status := c.PostForm("status")
	startDate := c.PostForm("start_date")
	endDate := c.PostForm("end_date")
	budget, _ := strconv.ParseFloat(c.PostForm("budget"), 64)
	if name == "" || pi == "" || startDate == "" {
		project, _ := services.GetProjectByID(id)
		c.HTML(http.StatusOK, "projects/edit.html", gin.H{
			"Title":   "编辑项目",
			"Project": project,
			"Error":   "项目名称、负责人和开始日期不能为空",
		})
		return
	}
	err := services.UpdateProject(id, name, description, pi, department, status, startDate, endDate, budget)
	if err != nil {
		c.Redirect(http.StatusFound, "/projects/"+strconv.FormatInt(id, 10)+"/edit")
		return
	}
	c.Redirect(http.StatusFound, "/projects/"+strconv.FormatInt(id, 10))
}

func DeleteProject(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	services.DeleteProject(id)
	c.Redirect(http.StatusFound, "/projects")
}
