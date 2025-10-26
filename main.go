package main

import (
	"fmt"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Problem 문제 데이터를 담을 구조체
type Problem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Template    string `json:"template"`
}

// Submission 제출된 코드를 담을 구조체
type Submission struct {
	Code string `json:"code"`
}

func main() {
	r := gin.Default()

	// VSCode 확장 프로그램(다른 출처)의 요청을 허용하기 위한 CORS 설정
	r.Use(cors.Default())

	// 1. 문제 제공 API (하드코딩)
	r.GET("/problem/:id", func(c *gin.Context) {
		problemID := c.Param("id")
		
		// MVP: 하드코딩된 문제 1개만 제공
		if problemID == "1" {
			problem := Problem{
				ID:          "1",
				Title:       "두 수의 합 구하기",
				Description: "숫자 a와 b를 인자로 받아 두 수의 합을 반환하는 'add' 함수를 작성하세요.\n\n예시:\nadd(2, 3) → 5\nadd(10, 20) → 30",
				Template:    "function add(a, b) {\n  // 여기에 코드를 작성하세요\n  \n}",
			}
			c.JSON(http.StatusOK, problem)
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "문제를 찾을 수 없습니다."})
		}
	})

	// 2. 코드 제출 API
	r.POST("/submit", func(c *gin.Context) {
		var submission Submission
		
		// 요청 본문에서 코드를 읽어옴
		if err := c.ShouldBindJSON(&submission); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		// 받은 코드를 서버 콘솔에 출력 (MVP의 핵심 - 실제 채점은 추후 구현)
		fmt.Println("\n========== 코드 제출 받음 ==========")
		fmt.Println(submission.Code)
		fmt.Println("====================================\n")

		// 성공 응답
		c.JSON(http.StatusOK, gin.H{
			"message": "코드가 성공적으로 제출되었습니다!",
			"status":  "success",
		})
	})

	// 서버 실행
	fmt.Println("🚀 DevSkill Evaluator 백엔드 서버가 http://localhost:8080 에서 실행 중입니다.")
	r.Run(":8080")
}

