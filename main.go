package main

import (
	"flag"
	"net/http"
	"shorturl/db"
	"shorturl/snowflake"
	"time"

	"github.com/gin-gonic/gin"
)

type AddReq struct {
	URL string `json:"url"`
}

func IdValid(id string) bool {
	if len(id) != 11 {
		return false
	}
	for _, c := range id {
		if c < '0' {
			return false
		} else if c > '9' && c < 'A' {
			return false
		} else if c > 'Z' && c < 'a' {
			return false
		} else if c > 'z' {
			return false
		}
	}
	return true
}

func main() {
	duration := flag.Duration("duration", time.Hour*24, "有效小时数, 默认1")
	mysqlAddr := flag.String("mysql-addr", "localhost:3306", "MySQL地址")
	mysqlPassword := flag.String("mysql-password", "password", "MySQL密码(默认root用户)")
	RedisAddr := flag.String("redis-addr", "localhost:6379", "Redis地址")
	flag.Parse()

	timeAfter, err := time.ParseInLocation(
		"2006-01-02 15:04:05",
		"2026-01-01 00:00:00",
		time.Local,
	)
	if err != nil {
		panic(err)
	}

	d, err := db.NewDB(*mysqlPassword, *mysqlAddr, *RedisAddr, timeAfter, *duration)
	if err != nil {
		panic(err)
	}
	defer d.Close()

	snow := snowflake.NewWorker(0, timeAfter)

	// gin.SetMode(gin.ReleaseMode)
	// r := gin.New()
	r := gin.Default()

	r.POST("/add", func(c *gin.Context) {
		var req AddReq
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": err.Error(),
			})
		} else if req.URL == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "no url",
			})
		} else {
			id := snow.NextID()
			if err := d.Add(id, req.URL); err != nil {
				panic(err)
			}

			c.JSON(http.StatusOK, gin.H{
				"message": "ok",
				"id":      snowflake.ToBase62(id),
			})
		}
	})

	r.GET("/:id", func(c *gin.Context) {
		id := c.Param("id")
		if !IdValid(id) {
			c.JSON(http.StatusBadRequest, gin.H{
				"message": "invalid id",
			})
		} else {
			url, err := d.Query(snowflake.FromBase62(id))
			if err != nil {
				panic(err)
			}
			if url == "" {
				c.JSON(http.StatusNotFound, gin.H{
					"message": "not found",
				})
			} else {
				// c.JSON(http.StatusOK, gin.H{
				// 	"message": "ok",
				// 	"id":      *url,
				// })
				c.Redirect(http.StatusFound, url)
			}
		}
	})

	r.Run(":8888") // 默认监听 8080
}
