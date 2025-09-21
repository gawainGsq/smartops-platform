package api

import (
	"net/http"
	"smartops-platform/backend/internal/model"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ServerHandler struct {
	db *gorm.DB
}

type CreateServerRequest struct {
	Name      string  `json:"name" binding:"required"`
	IPAddress string  `json:"ip_address" binding:"required"`
	Hostname  string  `json:"hostname"`
	OSType    string  `json:"os_type"`
	OSVersion string  `json:"os_version"`
	CPUCores  int     `json:"cpu_cores"`
	MemoryGB  float64 `json:"memory_gb"`
	DiskGB    float64 `json:"disk_gb"`
	GroupID   *uint   `json:"group_id"`
}

type UpdateServerRequest struct {
	Name      *string  `json:"name"`
	IPAddress *string  `json:"ip_address"`
	Hostname  *string  `json:"hostname"`
	OSType    *string  `json:"os_type"`
	OSVersion *string  `json:"os_version"`
	CPUCores  *int     `json:"cpu_cores"`
	MemoryGB  *float64 `json:"memory_gb"`
	DiskGB    *float64 `json:"disk_gb"`
	GroupID   *uint    `json:"group_id"`
}

type CreateServerGroupRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

type UpdateServerGroupRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

func NewServerHandler(db *gorm.DB) *ServerHandler {
	return &ServerHandler{db: db}
}

func (h *ServerHandler) GetServers(c *gin.Context) {
	groupID := c.Query("group_id")

	query := h.db.Model(&model.Server{}).Preload("Group")

	if groupID != "" {
		if id, err := strconv.ParseUint(groupID, 10, 32); err == nil {
			query = query.Where("group_id = ?", uint(id))
		}
	}

	var servers []model.Server
	if err := query.Find(&servers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch servers"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    servers,
	})
}

func (h *ServerHandler) CreateServer(c *gin.Context) {
	var req CreateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	server := model.Server{
		Name:      req.Name,
		IPAddress: req.IPAddress,
		Hostname:  req.Hostname,
		OSType:    req.OSType,
		OSVersion: req.OSVersion,
		CPUCores:  req.CPUCores,
		MemoryGB:  req.MemoryGB,
		DiskGB:    req.DiskGB,
		GroupID:   req.GroupID,
		Status:    model.StatusUnknown,
	}

	if err := h.db.Create(&server).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create server"})
		return
	}

	// 加载关联数据
	h.db.Preload("Group").First(&server, server.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Server created successfully",
		"data":    server,
	})
}

func (h *ServerHandler) UpdateServer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid server ID"})
		return
	}

	var req UpdateServerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var server model.Server
	if err := h.db.First(&server, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch server"})
		return
	}

	// 更新字段
	if req.Name != nil {
		server.Name = *req.Name
	}
	if req.IPAddress != nil {
		server.IPAddress = *req.IPAddress
	}
	if req.Hostname != nil {
		server.Hostname = *req.Hostname
	}
	if req.OSType != nil {
		server.OSType = *req.OSType
	}
	if req.OSVersion != nil {
		server.OSVersion = *req.OSVersion
	}
	if req.CPUCores != nil {
		server.CPUCores = *req.CPUCores
	}
	if req.MemoryGB != nil {
		server.MemoryGB = *req.MemoryGB
	}
	if req.DiskGB != nil {
		server.DiskGB = *req.DiskGB
	}
	if req.GroupID != nil {
		server.GroupID = req.GroupID
	}

	if err := h.db.Save(&server).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update server"})
		return
	}

	// 加载关联数据
	h.db.Preload("Group").First(&server, server.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Server updated successfully",
		"data":    server,
	})
}

func (h *ServerHandler) DeleteServer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid server ID"})
		return
	}

	if err := h.db.Delete(&model.Server{}, uint(id)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete server"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Server deleted successfully",
	})
}

func (h *ServerHandler) ConnectServer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid server ID"})
		return
	}

	var server model.Server
	if err := h.db.First(&server, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch server"})
		return
	}

	// 这里应该实现实际的SSH连接逻辑
	// 暂时返回模拟数据
	c.JSON(http.StatusOK, gin.H{
		"message": "Connection established",
		"data": gin.H{
			"server_id": server.ID,
			"status":    "connected",
		},
	})
}

func (h *ServerHandler) ExecuteCommand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid server ID"})
		return
	}

	var req struct {
		Command string `json:"command" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var server model.Server
	if err := h.db.First(&server, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Server not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch server"})
		return
	}

	// 这里应该实现实际的命令执行逻辑
	// 暂时返回模拟数据
	c.JSON(http.StatusOK, gin.H{
		"message": "Command executed",
		"data": gin.H{
			"server_id": server.ID,
			"command":   req.Command,
			"output":    "Command executed successfully (simulated)",
			"exit_code": 0,
		},
	})
}

// 服务器分组管理
func (h *ServerHandler) GetServerGroups(c *gin.Context) {
	var groups []model.ServerGroup
	if err := h.db.Find(&groups).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch server groups"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Success",
		"data":    groups,
	})
}

func (h *ServerHandler) CreateServerGroup(c *gin.Context) {
	var req CreateServerGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	group := model.ServerGroup{
		Name:        req.Name,
		Description: req.Description,
	}

	if err := h.db.Create(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create server group"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Server group created successfully",
		"data":    group,
	})
}

func (h *ServerHandler) UpdateServerGroup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	var req UpdateServerGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var group model.ServerGroup
	if err := h.db.First(&group, uint(id)).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Server group not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch server group"})
		return
	}

	// 更新字段
	if req.Name != nil {
		group.Name = *req.Name
	}
	if req.Description != nil {
		group.Description = *req.Description
	}

	if err := h.db.Save(&group).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update server group"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Server group updated successfully",
		"data":    group,
	})
}

func (h *ServerHandler) DeleteServerGroup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	if err := h.db.Delete(&model.ServerGroup{}, uint(id)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete server group"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Server group deleted successfully",
	})
}
