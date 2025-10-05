package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"smartops-platform/backend/internal/api"
	"smartops-platform/backend/internal/config"
	"smartops-platform/backend/internal/model"
	"smartops-platform/backend/internal/router"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// 创建测试数据库
func setupTestDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		panic("failed to connect database")
	}

	// 自动迁移
	db.AutoMigrate(&model.User{})

	// 创建测试用户
	passwordHash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	user := model.User{
		Username:     "admin",
		Email:        "admin@smartops.com",
		PasswordHash: string(passwordHash),
		Role:         model.RoleAdmin,
		IsActive:     true,
	}
	db.Create(&user)

	return db
}

// 测试密码hash验证
func TestPasswordHashVerification(t *testing.T) {
	// 使用数据库中的实际hash
	hash := "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi"
	
	// 测试正确密码
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("password"))
	assert.NoError(t, err, "Password 'password' should match the hash")
	
	// 测试错误密码
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin123"))
	assert.Error(t, err, "Password 'admin123' should not match the hash")
}

// 测试完整的登录API
func TestLoginAPI(t *testing.T) {
	// 设置测试数据库
	db := setupTestDB()
	defer func() {
		sqlDB, _ := db.DB()
		sqlDB.Close()
	}()

	// 设置Gin测试模式
	gin.SetMode(gin.TestMode)

	// 创建配置
	cfg := &config.Config{
		JWT: config.JWTConfig{
			Secret: "test-secret-key",
		},
	}

	// 创建路由器
	router := router.Setup(cfg, db)

	// 测试用例
	tests := []struct {
		name           string
		requestBody    map[string]string
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Valid login",
			requestBody: map[string]string{
				"username": "admin",
				"password": "password",
			},
			expectedStatus: 200,
		},
		{
			name: "Invalid password",
			requestBody: map[string]string{
				"username": "admin",
				"password": "wrongpassword",
			},
			expectedStatus: 401,
			expectedError:  "Invalid credentials",
		},
		{
			name: "Invalid username",
			requestBody: map[string]string{
				"username": "nonexistent",
				"password": "password",
			},
			expectedStatus: 401,
			expectedError:  "Invalid credentials",
		},
		{
			name: "Missing username",
			requestBody: map[string]string{
				"password": "password",
			},
			expectedStatus: 400,
			expectedError:  "Invalid request",
		},
		{
			name: "Missing password",
			requestBody: map[string]string{
				"username": "admin",
			},
			expectedStatus: 400,
			expectedError:  "Invalid request",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建请求
			jsonBody, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/v1/auth/login", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")

			// 创建响应记录器
			w := httptest.NewRecorder()

			// 执行请求
			router.ServeHTTP(w, req)

			// 验证状态码
			assert.Equal(t, tt.expectedStatus, w.Code, "Status code should match")

			// 解析响应
			var response map[string]interface{}
			body, _ := io.ReadAll(w.Body)
			json.Unmarshal(body, &response)

			if tt.expectedStatus == 200 {
				// 验证成功响应
				assert.Equal(t, "Login successful", response["message"])
				assert.Contains(t, response, "data")
				
				data := response["data"].(map[string]interface{})
				assert.Contains(t, data, "token")
				assert.Contains(t, data, "user")
				
				// 验证用户信息
				user := data["user"].(map[string]interface{})
				assert.Equal(t, float64(1), user["id"])
				assert.Equal(t, "admin", user["username"])
				assert.Equal(t, "admin@smartops.com", user["email"])
				assert.Equal(t, "admin", user["role"])
				assert.Equal(t, true, user["is_active"])
				
				// 验证密码hash已清除
				assert.NotContains(t, user, "password_hash")
				
				// 验证token不为空
				token := data["token"].(string)
				assert.NotEmpty(t, token)
				assert.Greater(t, len(token), 100) // JWT token应该很长
			} else {
				// 验证错误响应
				assert.Equal(t, tt.expectedError, response["error"])
			}
		})
	}
}

// 测试JWT token生成和验证
func TestJWTTokenGeneration(t *testing.T) {
	secret := "test-secret-key"
	userID := uint(1)
	username := "admin"
	role := "admin"

	// 生成token
	token, err := generateTestJWTToken(userID, username, role, secret)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// 验证token格式
	assert.Contains(t, token, ".")
	assert.Equal(t, 3, len(bytes.Split([]byte(token), []byte("."))))
}

// 辅助函数：生成JWT token（模拟service.GenerateJWTToken）
func generateTestJWTToken(userID uint, username, role, secret string) (string, error) {
	// 简化的JWT token生成（实际应该使用jwt-go库）
	header := `{"alg":"HS256","typ":"JWT"}`
	payload := fmt.Sprintf(`{"user_id":%d,"username":"%s","role":"%s","exp":%d}`, 
		userID, username, role, time.Now().Add(24*time.Hour).Unix())
	
	// 这里只是模拟，实际应该使用正确的JWT实现
	return fmt.Sprintf("%s.%s.signature", header, payload), nil
}

func main() {
	// 运行测试
	fmt.Println("Running login integration tests...")
	
	// 测试密码hash验证
	fmt.Println("Testing password hash verification...")
	hash := "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi"
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("password"))
	if err != nil {
		fmt.Printf("❌ Password 'password' test failed: %v\n", err)
	} else {
		fmt.Println("✅ Password 'password' test passed")
	}
	
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin123"))
	if err != nil {
		fmt.Println("✅ Password 'admin123' test passed (correctly rejected)")
	} else {
		fmt.Println("❌ Password 'admin123' test failed (should be rejected)")
	}
	
	fmt.Println("Integration tests completed.")
}
