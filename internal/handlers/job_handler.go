package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/Ritik-x/HireScope/internal/models"
	"github.com/Ritik-x/HireScope/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type JobHandler struct {
	service *services.JobService
}

func NewJobHandler(service *services.JobService) *JobHandler {
	return &JobHandler{
		service: service,
	}
}

func (h *JobHandler) GetAllJobs(c *gin.Context) {

	jobs, err := h.service.GetAllJobs(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch jobs",
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data":  jobs,
		"count": len(jobs),
	})
}

func (h *JobHandler) GetJobByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid job ID",
		})
		return
	}

	job, err := h.service.GetJobByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "job not found",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch job",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": job,
	})
}

func (h *JobHandler) CreateJob(c *gin.Context) {
	var job models.Job

	if err := c.ShouldBindJSON(&job); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	created, err := h.service.CreateJob(c.Request.Context(), job)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			c.JSON(http.StatusConflict, gin.H{
				"error": "job already exists for this source",
			})
			return
		}

		if strings.Contains(err.Error(), "is required") {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create job",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "job created successfully",
		"data":    created,
	})
}
