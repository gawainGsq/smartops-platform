package api

import (
	"net/http"
	"smartops-platform/backend/internal/model"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InspectionHandler struct {
	db *gorm.DB
}

type CreateInspectionRequest struct {
	ServerID    uint `json:"server_id" binding:"required"`
	InspectorID uint `json:"inspector_id" binding:"required"`
}

func NewInspectionHandler(db *gorm.DB) *InspectionHandler {
	return &InspectionHandler{db: db}
}

func (h *InspectionHandler) GetInspections(c *gin.Context) {
	serverID := c.Query("server_id")
	status := c.Query("status")

	query := h.db.Model(&model.Inspection{}).Preload("Server").Preload("Inspector")

	if serverID != "" {
		if id, err := strconv.ParseUint(serverID, 10, 32); err == nil {
			query = query.Where("server_id = ?", uint(id))
		}
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	var inspections []model.Inspection
	if err := query.Order("started_at DESC").Find(&inspections).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inspections"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    inspections,
	})
}

func (h *InspectionHandler) CreateInspection(c *gin.Context) {
	var req CreateInspectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// 检查服务器是否存在
	var server model.Server
	if err := h.db.First(&server, req.ServerID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch server"})
		return
	}

	// 检查检查员是否存在
	var inspector model.User
	if err := h.db.First(&inspector, req.InspectorID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Inspector not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inspector"})
		return
	}

	inspection := model.Inspection{
		ServerID:    req.ServerID,
		InspectorID: req.InspectorID,
		Status:      model.InspectionPending,
		StartedAt:   time.Now(),
	}

	if err := h.db.Create(&inspection).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create inspection"})
		return
	}

	// 加载关联数据
	h.db.Preload("Server").Preload("Inspector").First(&inspection, inspection.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Inspection created successfully",
		"data":    inspection,
	})
}

func (h *InspectionHandler) GetInspection(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid inspection ID"})
		return
	}

	var inspection model.Inspection
	if err := h.db.Preload("Server").Preload("Inspector").First(&inspection, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Inspection not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inspection"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    inspection,
	})
}

func (h *InspectionHandler) RunInspection(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid inspection ID"})
		return
	}

	var inspection model.Inspection
	if err := h.db.Preload("Server").First(&inspection, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Inspection not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch inspection"})
		return
	}

	// 检查检查状态
	if inspection.Status != model.InspectionPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Inspection is not in pending status"})
		return
	}

	// 更新状态为运行中
	inspection.Status = model.InspectionRunning
	if err := h.db.Save(&inspection).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update inspection status"})
		return
	}

	// 这里应该实现实际的检查逻辑
	// 暂时返回模拟数据
	result := model.JSON{
		"cpu_usage":      "45%",
		"memory_usage":   "67%",
		"disk_usage":     "23%",
		"network_status": "normal",
		"services": []map[string]interface{}{
			{"name": "nginx", "status": "running"},
			{"name": "mysql", "status": "running"},
			{"name": "redis", "status": "running"},
		},
	}

	// 模拟检查完成
	now := time.Now()
	inspection.Status = model.InspectionCompleted
	inspection.CompletedAt = &now
	inspection.Result = result

	if err := h.db.Save(&inspection).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to complete inspection"})
		return
	}

	// 加载关联数据
	h.db.Preload("Server").Preload("Inspector").First(&inspection, inspection.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Inspection completed successfully",
		"data":    inspection,
	})
}
