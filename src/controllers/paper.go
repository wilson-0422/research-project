package controllers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func ListPapers(c *gin.Context) {
	projectIDStr := c.Query("project_id")
	var papers interface{}
	var err error
	if projectIDStr != "" {
		pid, _ := strconv.ParseInt(projectIDStr, 10, 64)
		papers, err = services.ListPapersByProject(pid)
	} else {
		papers, err = services.ListPapers()
	}
	if err != nil {
		c.HTML(http.StatusInternalServerError, "papers/list.html", gin.H{"Error": "获取论文列表失败"})
		return
	}
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "papers/list.html", gin.H{
		"Title":    "论文成果",
		"Papers":   papers,
		"Projects": projects,
	})
}

func ShowCreatePaper(c *gin.Context) {
	projects, _ := services.ListProjects()
	c.HTML(http.StatusOK, "papers/create.html", gin.H{
		"Title":    "新增论文",
		"Projects": projects,
	})
}

func CreatePaper(c *gin.Context) {
	projectID, _ := strconv.ParseInt(c.PostForm("project_id"), 10, 64)
	title := c.PostForm("title")
	authors := c.PostForm("authors")
	journal := c.PostForm("journal")
	publishDate := c.PostForm("publish_date")
	doi := c.PostForm("doi")
	status := c.PostForm("status")
	if projectID == 0 || title == "" {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "papers/create.html", gin.H{
			"Title":    "新增论文",
			"Projects": projects,
			"Error":    "项目和论文标题不能为空",
		})
		return
	}
	err := services.CreatePaper(projectID, title, authors, journal, publishDate, doi, status)
	if err != nil {
		projects, _ := services.ListProjects()
		c.HTML(http.StatusOK, "papers/create.html", gin.H{
			"Title":    "新增论文",
			"Projects": projects,
			"Error":    "创建失败，请重试",
		})
		return
	}
	c.Redirect(http.StatusFound, "/papers")
}

func DetailPaper(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	paper, err := services.GetPaperByID(id)
	if err != nil {
		c.HTML(http.StatusNotFound, "papers/detail.html", gin.H{"Error": "论文不存在"})
		return
	}
	c.HTML(http.StatusOK, "papers/detail.html", gin.H{
		"Title": "论文详情",
		"Paper": paper,
	})
}

func DeletePaper(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	services.DeletePaper(id)
	c.Redirect(http.StatusFound, "/papers")
}
