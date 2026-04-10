package output

import (
	domaincand "backend-hunting/internal/domain/candidature"
	domainjobs "backend-hunting/internal/domain/jobs"
	"github.com/gin-gonic/gin"
)

type JobCreated struct {
	Job *domainjobs.Job
}

func (o JobCreated) Data() gin.H {
	return gin.H{"job": o.Job}
}

type JobUpdated struct {
	Job *domainjobs.Job
}

func (o JobUpdated) Data() gin.H {
	return gin.H{"job": o.Job}
}

type JobsList struct {
	Jobs []domainjobs.Job
}

func (o JobsList) Data() gin.H {
	return gin.H{"jobs": o.Jobs}
}

type JobOne struct {
	Job *domainjobs.Job
}

func (o JobOne) Data() gin.H {
	return gin.H{"job": o.Job}
}

type ApplicationCreated struct {
	Application *domaincand.Application
}

func (o ApplicationCreated) Data() gin.H {
	return gin.H{"application": o.Application}
}

type ApplicationsList struct {
	Applications []domaincand.Application
}

func (o ApplicationsList) Data() gin.H {
	return gin.H{"applications": o.Applications}
}

type JobSoftDeleted struct{}

func (JobSoftDeleted) Data() gin.H {
	return gin.H{"deleted": true}
}
