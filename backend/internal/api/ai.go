package api

import (
	"net/http"
	"smartops-platform/backend/internal/config"
	"smartops-platform/backend/internal/model"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AIHandler struct {
	db  *gorm.DB
	cfg config.AIConfig
}

type ChatRequest struct {
	Question string `json:"question" binding:"required"`
	Context  string `json:"context"`
}

type AnalyzeRequest struct {
	ServerID   uint             `json:"server_id" binding:"required"`
	MetricType model.MetricType `json:"metric_type" binding:"required"`
}

func NewAIHandler(db *gorm.DB, cfg config.AIConfig) *AIHandler {
	return &AIHandler{
		db:  db,
		cfg: cfg,
	}
}

func (h *AIHandler) ChatWithAI(c *gin.Context) {
	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// 生成会话ID
	sessionID := generateSessionID()

	// 创建对话记录
	conversation := model.AIConversation{
		UserID:    userID.(uint),
		SessionID: sessionID,
		Question:  req.Question,
		Status:    model.AIConversationPending,
	}

	if err := h.db.Create(&conversation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create conversation"})
		return
	}

	// 这里应该调用实际的AI API
	// 暂时返回模拟回答
	answer := h.generateMockAnswer(req.Question, req.Context)

	// 更新对话记录
	conversation.Answer = answer
	conversation.Status = model.AIConversationCompleted

	if err := h.db.Save(&conversation).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save conversation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    conversation,
	})
}

func (h *AIHandler) AnalyzeData(c *gin.Context) {
	var req AnalyzeRequest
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

	// 获取最近的监控数据
	var metrics []model.MonitorMetric
	if err := h.db.Where("server_id = ? AND metric_type = ?", req.ServerID, req.MetricType).
		Order("timestamp DESC").Limit(100).Find(&metrics).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch metrics"})
		return
	}

	// 这里应该实现实际的AI分析逻辑
	// 暂时返回模拟分析结果
	analysis := h.generateMockAnalysis(metrics, req.MetricType)

	c.JSON(http.StatusOK, gin.H{
		"message": "Analysis completed",
		"data": gin.H{
			"server_id":   req.ServerID,
			"metric_type": req.MetricType,
			"analysis":    analysis,
			"timestamp":   time.Now(),
		},
	})
}

func (h *AIHandler) GetConversations(c *gin.Context) {
	// 获取当前用户ID
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var conversations []model.AIConversation
	if err := h.db.Where("user_id = ?", userID).
		Order("created_at DESC").Find(&conversations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch conversations"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    conversations,
	})
}

// 辅助函数
func generateSessionID() string {
	return "session_" + time.Now().Format("20060102150405")
}

func (h *AIHandler) generateMockAnswer(question, context string) string {
	// 这里应该调用实际的AI API
	// 暂时返回模拟回答
	answers := map[string]string{
		"如何查看服务器CPU使用率": "您可以使用以下命令查看CPU使用率：\n1. top 命令：实时查看系统进程和CPU使用情况\n2. htop 命令：更友好的top界面\n3. cat /proc/loadavg：查看系统负载\n4. iostat -c 1：每秒显示CPU统计信息",
		"如何优化MySQL性能":   "MySQL性能优化建议：\n1. 调整缓冲区大小：innodb_buffer_pool_size\n2. 优化查询语句：使用索引、避免全表扫描\n3. 定期清理日志文件\n4. 监控慢查询日志\n5. 合理设置连接数：max_connections",
		"服务器内存不足怎么办":    "内存不足的解决方案：\n1. 检查内存使用情况：free -h\n2. 找出占用内存的进程：ps aux --sort=-%mem\n3. 清理缓存：echo 3 > /proc/sys/vm/drop_caches\n4. 优化应用程序内存使用\n5. 考虑增加物理内存",
	}

	if answer, exists := answers[question]; exists {
		return answer
	}

	return "这是一个关于运维的问题。建议您：\n1. 查看系统日志获取更多信息\n2. 检查相关配置文件\n3. 监控系统资源使用情况\n4. 如有需要，请联系系统管理员"
}

func (h *AIHandler) generateMockAnalysis(metrics []model.MonitorMetric, metricType model.MetricType) map[string]interface{} {
	if len(metrics) == 0 {
		return map[string]interface{}{
			"status":  "no_data",
			"message": "没有足够的监控数据进行分析",
		}
	}

	// 计算基本统计信息
	var sum float64
	var max, min float64 = metrics[0].Value, metrics[0].Value

	for _, metric := range metrics {
		sum += metric.Value
		if metric.Value > max {
			max = metric.Value
		}
		if metric.Value < min {
			min = metric.Value
		}
	}

	avg := sum / float64(len(metrics))

	// 生成分析建议
	var recommendations []string
	var status string

	switch metricType {
	case model.MetricCPU:
		if avg > 80 {
			status = "high"
			recommendations = []string{
				"CPU使用率过高，建议检查是否有异常进程",
				"考虑优化应用程序性能",
				"监控系统负载，必要时增加CPU资源",
			}
		} else if avg > 60 {
			status = "medium"
			recommendations = []string{
				"CPU使用率中等，建议持续监控",
				"考虑优化长时间运行的进程",
			}
		} else {
			status = "normal"
			recommendations = []string{
				"CPU使用率正常，系统运行良好",
			}
		}
	case model.MetricMemory:
		if avg > 85 {
			status = "high"
			recommendations = []string{
				"内存使用率过高，建议检查内存泄漏",
				"考虑增加物理内存",
				"优化应用程序内存使用",
			}
		} else if avg > 70 {
			status = "medium"
			recommendations = []string{
				"内存使用率中等，建议持续监控",
				"检查是否有不必要的内存占用",
			}
		} else {
			status = "normal"
			recommendations = []string{
				"内存使用率正常，系统运行良好",
			}
		}
	default:
		status = "unknown"
		recommendations = []string{
			"数据正常，建议持续监控",
		}
	}

	return map[string]interface{}{
		"status":          status,
		"average":         avg,
		"maximum":         max,
		"minimum":         min,
		"data_points":     len(metrics),
		"recommendations": recommendations,
		"trend":           h.calculateTrend(metrics),
	}
}

func (h *AIHandler) calculateTrend(metrics []model.MonitorMetric) string {
	if len(metrics) < 2 {
		return "insufficient_data"
	}

	// 简单趋势分析：比较前半部分和后半部分的平均值
	mid := len(metrics) / 2
	var firstHalf, secondHalf float64

	for i := 0; i < mid; i++ {
		firstHalf += metrics[i].Value
	}
	firstHalf /= float64(mid)

	for i := mid; i < len(metrics); i++ {
		secondHalf += metrics[i].Value
	}
	secondHalf /= float64(len(metrics) - mid)

	if secondHalf > firstHalf*1.1 {
		return "increasing"
	} else if secondHalf < firstHalf*0.9 {
		return "decreasing"
	} else {
		return "stable"
	}
}
