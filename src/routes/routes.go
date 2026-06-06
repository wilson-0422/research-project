package routes

import (
	"research-project/src/controllers"
	"research-project/src/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	r.GET("/login", controllers.ShowLogin)
	r.POST("/login", controllers.Login)
	r.GET("/register", controllers.ShowRegister)
	r.POST("/register", controllers.Register)

	auth := r.Group("/", middleware.AuthRequired())
	{
		auth.GET("/", controllers.Dashboard)
		auth.GET("/logout", controllers.Logout)

		auth.GET("/projects", controllers.ListProjects)
		auth.GET("/projects/create", controllers.ShowCreateProject)
		auth.POST("/projects", controllers.CreateProject)
		auth.GET("/projects/:id", controllers.DetailProject)
		auth.GET("/projects/:id/edit", controllers.ShowEditProject)
		auth.POST("/projects/:id/edit", controllers.UpdateProject)
		auth.POST("/projects/:id/delete", controllers.DeleteProject)

		auth.GET("/funds", controllers.ListFunds)
		auth.GET("/funds/create", controllers.ShowCreateFund)
		auth.POST("/funds", controllers.CreateFund)
		auth.GET("/funds/:id", controllers.DetailFund)
		auth.POST("/funds/:id/delete", controllers.DeleteFund)

		auth.GET("/experiments", controllers.ListExperiments)
		auth.GET("/experiments/create", controllers.ShowCreateExperiment)
		auth.POST("/experiments", controllers.CreateExperiment)
		auth.GET("/experiments/:id", controllers.DetailExperiment)
		auth.POST("/experiments/:id/delete", controllers.DeleteExperiment)

		auth.GET("/papers", controllers.ListPapers)
		auth.GET("/papers/create", controllers.ShowCreatePaper)
		auth.POST("/papers", controllers.CreatePaper)
		auth.GET("/papers/:id", controllers.DetailPaper)
		auth.POST("/papers/:id/delete", controllers.DeletePaper)

		auth.GET("/patents", controllers.ListPatents)
		auth.GET("/patents/create", controllers.ShowCreatePatent)
		auth.POST("/patents", controllers.CreatePatent)
		auth.GET("/patents/:id", controllers.DetailPatent)
		auth.POST("/patents/:id/delete", controllers.DeletePatent)

		auth.GET("/cooperations", controllers.ListCooperations)
		auth.GET("/cooperations/create", controllers.ShowCreateCooperation)
		auth.POST("/cooperations", controllers.CreateCooperation)
		auth.GET("/cooperations/:id", controllers.DetailCooperation)
		auth.POST("/cooperations/:id/delete", controllers.DeleteCooperation)
	}
}
