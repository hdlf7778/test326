package http

import (
	"offcn_ai/library/ecode"
	"offcn_ai/library/gin"
	"offcn_ai/library/log"
)

// GetCareerBackgroundHandler 获取就业背景数据
func GetCareerBackgroundHandler(c *gin.Context) {
	// 1. 鉴权 - 验证学员登录状态
	userInfo, err := srv.ResumeUserVerification(c)
	if err != nil || userInfo.StudentID == 0 {
		c.JSON(nil, ecode.NoLogin)
		return
	}

	// 2. 调用 Service 获取就业背景数据
	data, err := srv.GetCareerBackground(userInfo.Phone)
	if err != nil {
		log.Errorf("GetCareerBackground failed for student %d: %v", userInfo.StudentID, err)
		c.Error("获取就业背景失败")
		return
	}

	// 3. 返回响应
	c.Success("OK", data)
}
