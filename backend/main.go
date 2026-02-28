package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 专注记录模型
type FocusRecord struct {
	ID         uint       `gorm:"primaryKey;autoIncrement" json:"id"`
	StartTime  time.Time  `gorm:"not null" json:"start_time"`
	EndTime    *time.Time `json:"end_time"` // 指针类型，支持NULL
	Duration   *int       `json:"duration"` // 专注时长（秒）
	CreateDate string     `gorm:"type:date;not null" json:"create_date"`
}

var db *gorm.DB

// 初始化数据库连接
func initDB() {
	// 本机MySQL默认配置：用户root，密码空（若有密码则修改为root:你的密码@tcp(127.0.0.1:3306)/）
	dsn := "root:root@tcp(127.0.0.1:3306)/focus_timer?charset=utf8mb4&parseTime=True&loc=Local"
	var err error
	db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("数据库连接失败：" + err.Error())
	}
	// 自动迁移表结构（确保表存在）
	db.AutoMigrate(&FocusRecord{})
}

func main() {
	// 初始化数据库
	initDB()

	// 创建Gin引擎
	r := gin.Default()

	// 跨域配置（解决前端跨域问题）
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"}, // 开发环境允许所有来源，生产环境需指定
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE"},
		AllowHeaders:     []string{"Content-Type"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// API路由组
	api := r.Group("/api/focus")
	{
		// 开始专注
		api.POST("/start", startFocus)
		// 停止专注
		api.POST("/stop/:id", stopFocus)
		// 获取今日总时长
		api.GET("/today", getTodayTotal)
		// 获取历史专注记录（按日期分组）
		api.GET("/history", getHistory)
	}

	// 启动服务（端口8080）
	r.Run(":8080")
}

// 开始专注 - POST /api/focus/start
func startFocus(c *gin.Context) {
	now := time.Now()
	createDate := now.Format("2006-01-02") // 按天分组

	record := FocusRecord{
		StartTime:  now,
		CreateDate: createDate,
	}

	// 插入数据库
	// 注：这个地方record的ID属性会被回填
	if err := db.Create(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "开始专注失败", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "开始专注成功", "data": record})
}

// 停止专注 - POST /api/focus/stop/:id
func stopFocus(c *gin.Context) {
	id := c.Param("id")
	var record FocusRecord

	// 查询记录
	if err := db.First(&record, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "msg": "专注记录不存在"})
		return
	}

	// 若已结束，直接返回
	if record.EndTime != nil {
		c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "该专注已结束", "data": record})
		return
	}

	// 计算时长（秒）
	now := time.Now()
	duration := int(now.Sub(record.StartTime).Seconds())
	record.EndTime = &now
	record.Duration = &duration

	// 更新数据库
	if err := db.Save(&record).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "停止专注失败", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "停止专注成功", "data": record})
}

// 获取今日总时长 - GET /api/focus/today
func getTodayTotal(c *gin.Context) {
	today := time.Now().Format("2006-01-02")
	var totalSeconds int64

	// 求和今日已结束的专注时长
	db.Model(&FocusRecord{}).
		Where("create_date = ? AND duration IS NOT NULL", today).
		Select("SUM(duration)").
		Row().
		Scan(&totalSeconds)

	// 修复点：改用time.Duration的String()方法格式化时长
	formatted := time.Duration(totalSeconds * int64(time.Second)).String()

	// 计算时分秒（可选，保留原逻辑）
	hours := totalSeconds / 3600
	minutes := (totalSeconds % 3600) / 60
	seconds := totalSeconds % 60

	c.JSON(http.StatusOK, gin.H{
		"code": 200,
		"data": gin.H{
			"total_seconds": totalSeconds,
			"formatted":     formatted,
			"hours":         hours,
			"minutes":       minutes,
			"seconds":       seconds,
		},
	})
}

// 获取历史专注记录 - GET /api/focus/history
func getHistory(c *gin.Context) {
	type HistoryItem struct {
		Date          string `json:"date"`
		TotalSeconds  int64  `json:"total_seconds"`
		FormattedTime string `json:"formatted_time"`
	}

	var history []HistoryItem

	// 按日期分组求和
	db.Model(&FocusRecord{}).
		Select("create_date as date, SUM(duration) as total_seconds").
		Where("duration IS NOT NULL").
		Group("create_date").
		Order("create_date DESC").
		Scan(&history)

	// 修复点：遍历格式化时长，使用time.Duration的String()方法
	for i := range history {
		history[i].FormattedTime = time.Duration(history[i].TotalSeconds * int64(time.Second)).String()
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "data": history})
}
