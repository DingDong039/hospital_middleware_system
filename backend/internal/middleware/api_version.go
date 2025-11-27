package middleware

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// APIVersion middleware ตรวจสอบ API version จาก header
func APIVersion() gin.HandlerFunc {
	expectedVersion := os.Getenv("API_VERSION")
	if expectedVersion == "" {
		expectedVersion = "v1" // default version
	}

	return func(c *gin.Context) {
		// อ่าน X-API-Version header
		clientVersion := c.GetHeader("X-API-Version")

		// ถ้าไม่มี header ให้ใช้ default version
		if clientVersion == "" {
			clientVersion = "v1"
		}

		// ตรวจสอบว่า version ตรงกันหรือไม่
		if clientVersion != expectedVersion {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "API version mismatch",
				"message": "Client is using API version " + clientVersion + " but server expects " + expectedVersion,
				"client_version": clientVersion,
				"server_version": expectedVersion,
			})
			c.Abort()
			return
		}

		// เก็บ version ไว้ใน context สำหรับใช้งานต่อ
		c.Set("api_version", clientVersion)

		c.Next()
	}
}

// APIVersionSoft middleware ไม่บังคับให้ version ต้องตรงกัน แต่บันทึกไว้ใน context
func APIVersionSoft() gin.HandlerFunc {
	expectedVersion := os.Getenv("API_VERSION")
	if expectedVersion == "" {
		expectedVersion = "v1"
	}

	return func(c *gin.Context) {
		clientVersion := c.GetHeader("X-API-Version")
		if clientVersion == "" {
			clientVersion = "v1"
		}

		// เก็บทั้ง client และ server version ไว้ใน context
		c.Set("api_version", clientVersion)
		c.Set("server_api_version", expectedVersion)

		// Warning ถ้า version ไม่ตรงกัน (อาจจะ log ไว้)
		if clientVersion != expectedVersion {
			// สามารถเพิ่ม logging ได้ที่นี่
		}

		c.Next()
	}
}
