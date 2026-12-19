package handlers

import (
	"net/http"
	"strconv"

	"github.com/Ritik-x/HireScope/internal/models"
	"github.com/Ritik-x/HireScope/internal/services"
	"github.com/gin-gonic/gin"
)

type CompanyHandler struct {
	service *services.CompanyService
}

func NewCompanyHandler(service *services.CompanyService) *CompanyHandler {
	return &CompanyHandler{
		service: service,
	}
}

type createCompanyRequest struct {
	Name        string `json:"name" binding:"required"`
	ATSProvider string `json:"ats_provider" binding:"required"`
	BoardToken  string `json:"board_token" binding:"required"`
	Website     string `json:"website"`
}

func (h *CompanyHandler) Create(c *gin.Context) {
	var req createCompanyRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request: name, ats_provider and board_token are required",
		})
		return
	}

	company := models.Company{
		Name:        req.Name,
		ATSProvider: req.ATSProvider,
		BoardToken:  req.BoardToken,
		Website:     req.Website,
	}

	id, err := h.service.Create(c.Request.Context(), company)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":    "company registered successfully",
		"company_id": id,
	})
}

func (h *CompanyHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid company ID",
		})
		return
	}

	company, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "company not found",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": company,
	})
}

func (h *CompanyHandler) ListActive(c *gin.Context) {
	companies, err := h.service.ListActive(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to fetch companies",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data": companies,
	})
}

type updateCompanyStatusRequest struct {
	IsActive *bool `json:"is_active" binding:"required"`
}

func (h *CompanyHandler) UpdateStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid company ID",
		})
		return
	}

	var req updateCompanyStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "is_active is required",
		})
		return
	}

	if err := h.service.UpdateStatus(
		c.Request.Context(),
		id,
		*req.IsActive,
	); err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":   "company status updated",
		"is_active": *req.IsActive,
	})
}
