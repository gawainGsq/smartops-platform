package api

import (
	"net/http"
	"smartops-platform/backend/internal/model"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type LogHandler struct {
	db *gorm.DB
}

func NewLogHandler(db *gorm.DB) *LogHandler {
	return &LogHandler{db: db}
}

func (h *LogHandler) GetLogs(c *gin.Context) {
	// 获取查询参数
	userID := c.Query("user_id")
	action := c.Query("action")
	resourceType := c.Query("resource_type")
	resourceID := c.Query("resource_id")
	startDate := c.Query("start_date")
	endDate := c.Query("end_date")
	page := c.DefaultQuery("page", "1")
	pageSize := c.DefaultQuery("page_size", "20")

	// 构建查询
	query := h.db.Model(&model.OperationLog{}).Preload("User")

	// 用户ID过滤
	if userID != "" {
		if id, err := strconv.ParseUint(userID, 10, 32); err == nil {
			query = query.Where("user_id = ?", uint(id))
		}
	}

	// 操作类型过滤
	if action != "" {
		query = query.Where("action = ?", action)
	}

	// 资源类型过滤
	if resourceType != "" {
		query = query.Where("resource_type = ?", resourceType)
	}

	// 资源ID过滤
	if resourceID != "" {
		if id, err := strconv.ParseUint(resourceID, 10, 32); err == nil {
			query = query.Where("resource_id = ?", uint(id))
		}
	}

	// 时间范围过滤
	if startDate != "" {
		if startTime, err := time.Parse("2006-01-02", startDate); err == nil {
			query = query.Where("created_at >= ?", startTime)
		}
	}
	if endDate != "" {
		if endTime, err := time.Parse("2006-01-02", endDate); err == nil {
			// 结束日期设置为当天23:59:59
			endTime = endTime.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
			query = query.Where("created_at <= ?", endTime)
		}
	}

	// 分页
	pageNum, _ := strconv.Atoi(page)
	pageSizeNum, _ := strconv.Atoi(pageSize)
	if pageNum < 1 {
		pageNum = 1
	}
	if pageSizeNum < 1 || pageSizeNum > 100 {
		pageSizeNum = 20
	}
	offset := (pageNum - 1) * pageSizeNum

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to count logs"})
		return
	}

	// 获取日志记录
	var logs []model.OperationLog
	if err := query.Order("created_at DESC").Offset(offset).Limit(pageSizeNum).Find(&logs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch logs"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data": gin.H{
			"logs":      logs,
			"total":     total,
			"page":      pageNum,
			"page_size": pageSizeNum,
			"pages":     (total + int64(pageSizeNum) - 1) / int64(pageSizeNum),
		},
	})
}
