package main

import (
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	fmt.Println("Testing password hash verification...")
	
	// 使用数据库中的实际hash
	hash := "$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi"
	
	// 测试正确密码
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("password"))
	if err != nil {
		fmt.Printf("❌ Password 'password' test failed: %v\n", err)
	} else {
		fmt.Println("✅ Password 'password' test passed")
	}
	
	// 测试错误密码
	err = bcrypt.CompareHashAndPassword([]byte(hash), []byte("admin123"))
	if err != nil {
		fmt.Println("✅ Password 'admin123' test passed (correctly rejected)")
	} else {
		fmt.Println("❌ Password 'admin123' test failed (should be rejected)")
	}
	
	fmt.Println("Password hash verification completed.")
}