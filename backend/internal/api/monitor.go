package api

import (
	"net/http"
	"smartops-platform/backend/internal/model"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type MonitorHandler struct {
	db *gorm.DB
}

type CreateAlertRuleRequest struct {
	Name       string           `json:"name" binding:"required"`
	MetricType model.MetricType `json:"metric_type" binding:"required"`
	Threshold  float64          `json:"threshold" binding:"required"`
	Operator   model.Operator   `json:"operator" binding:"required"`
	IsActive   bool             `json:"is_active"`
}

type UpdateAlertRuleRequest struct {
	Name       *string           `json:"name"`
	MetricType *model.MetricType `json:"metric_type"`
	Threshold  *float64          `json:"threshold"`
	Operator   *model.Operator   `json:"operator"`
	IsActive   *bool             `json:"is_active"`
}

func NewMonitorHandler(db *gorm.DB) *MonitorHandler {
	return &MonitorHandler{db: db}
}

func (h *MonitorHandler) GetMetrics(c *gin.Context) {
	serverID, err := strconv.ParseUint(c.Param("server_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid server ID"})
		return
	}

	metricType := c.Query("type")
	timeRange := c.Query("range") // 1h, 24h, 7d, 30d

	query := h.db.Model(&model.MonitorMetric{}).Where("server_id = ?", uint(serverID))

	if metricType != "" {
		query = query.Where("metric_type = ?", metricType)
	}

	// 根据时间范围过滤数据
	now := time.Now()
	switch timeRange {
	case "1h":
		query = query.Where("timestamp >= ?", now.Add(-1*time.Hour))
	case "24h":
		query = query.Where("timestamp >= ?", now.Add(-24*time.Hour))
	case "7d":
		query = query.Where("timestamp >= ?", now.Add(-7*24*time.Hour))
	case "30d":
		query = query.Where("timestamp >= ?", now.Add(-30*24*time.Hour))
	default:
		// 默认返回最近24小时的数据
		query = query.Where("timestamp >= ?", now.Add(-24*time.Hour))
	}

	var metrics []model.MonitorMetric
	if err := query.Order("timestamp DESC").Find(&metrics).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch metrics"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    metrics,
	})
}

func (h *MonitorHandler) GetAlerts(c *gin.Context) {
	status := c.Query("status") // active, resolved

	query := h.db.Model(&model.Alert{}).Preload("Rule").Preload("Server")

	if status != "" {
		query = query.Where("status = ?", status)
	}

	var alerts []model.Alert
	if err := query.Order("triggered_at DESC").Find(&alerts).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alerts"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    alerts,
	})
}

func (h *MonitorHandler) ResolveAlert(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid alert ID"})
		return
	}

	var alert model.Alert
	if err := h.db.First(&alert, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Alert not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alert"})
		return
	}

	now := time.Now()
	alert.Status = model.AlertResolved
	alert.ResolvedAt = &now

	if err := h.db.Save(&alert).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resolve alert"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert resolved successfully",
		"data":    alert,
	})
}

// 告警规则管理
func (h *MonitorHandler) GetAlertRules(c *gin.Context) {
	var rules []model.AlertRule
	if err := h.db.Find(&rules).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alert rules"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    rules,
	})
}

func (h *MonitorHandler) CreateAlertRule(c *gin.Context) {
	var req CreateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	rule := model.AlertRule{
		Name:       req.Name,
		MetricType: req.MetricType,
		Threshold:  req.Threshold,
		Operator:   req.Operator,
		IsActive:   req.IsActive,
	}

	if err := h.db.Create(&rule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create alert rule"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Alert rule created successfully",
		"data":    rule,
	})
}

func (h *MonitorHandler) UpdateAlertRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rule ID"})
		return
	}

	var req UpdateAlertRuleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var rule model.AlertRule
	if err := h.db.First(&rule, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Alert rule not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch alert rule"})
		return
	}

	// 更新字段
	if req.Name != nil {
		rule.Name = *req.Name
	}
	if req.MetricType != nil {
		rule.MetricType = *req.MetricType
	}
	if req.Threshold != nil {
		rule.Threshold = *req.Threshold
	}
	if req.Operator != nil {
		rule.Operator = *req.Operator
	}
	if req.IsActive != nil {
		rule.IsActive = *req.IsActive
	}

	if err := h.db.Save(&rule).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update alert rule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert rule updated successfully",
		"data":    rule,
	})
}

func (h *MonitorHandler) DeleteAlertRule(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rule ID"})
		return
	}

	if err := h.db.Delete(&model.AlertRule{}, uint(id)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete alert rule"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Alert rule deleted successfully",
	})
}
