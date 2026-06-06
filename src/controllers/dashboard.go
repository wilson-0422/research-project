package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"research-project/src/services"
)

func Dashboard(c *gin.Context) {
	projectCount, _ := services.CountProjects()
	paperCount, _ := services.CountPapers()
	patentCount, _ := services.CountPatents()
	experimentCount, _ := services.CountExperiments()
	cooperationCount, _ := services.CountCooperations()
	totalIncome, _ := services.GetTotalIncome()
	totalExpense, _ := services.GetTotalExpense()
	ongoingCount, _ := services.CountProjectsByStatus("进行中")
	completedCount, _ := services.CountProjectsByStatus("已结题")
	pausedCount, _ := services.CountProjectsByStatus("暂停")
	departments, _ := services.GetDepartments()
	deptStats := make(map[string]int)
	for _, dept := range departments {
		count, _ := services.CountProjectsByDepartment(dept)
		deptStats[dept] = count
	}
	projects, _ := services.ListProjects()
	recentProjects := projects
	if len(recentProjects) > 5 {
		recentProjects = recentProjects[:5]
	}
	c.HTML(http.StatusOK, "dashboard/overview.html", gin.H{
		"Title":            "综合看板",
		"ProjectCount":     projectCount,
		"PaperCount":       paperCount,
		"PatentCount":      patentCount,
		"ExperimentCount":  experimentCount,
		"CooperationCount": cooperationCount,
		"TotalIncome":      totalIncome,
		"TotalExpense":     totalExpense,
		"Balance":          totalIncome - totalExpense,
		"OngoingCount":     ongoingCount,
		"CompletedCount":   completedCount,
		"PausedCount":      pausedCount,
		"DeptStats":        deptStats,
		"RecentProjects":   recentProjects,
	})
}
