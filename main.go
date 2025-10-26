package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// Problem 문제 데이터를 담을 구조체
type Problem struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Template    string `json:"template"`
	Runtime     string `json:"runtime"` // nodejs, deno, bun
}

// Submission 제출된 코드를 담을 구조체
type Submission struct {
	ProblemID string `json:"problem_id"`
	Code      string `json:"code"`
	Runtime   string `json:"runtime"` // nodejs, deno, bun
}

// EvaluationResult 평가 결과 구조체
type EvaluationResult struct {
	Success      bool     `json:"success"`
	Score        int      `json:"score"`
	Message      string   `json:"message"`
	TestResults  []string `json:"test_results"`
	ExecutionLog string   `json:"execution_log"`
	AIReview     string   `json:"ai_review"`
}

// DeepSeek API 요청 구조체
type DeepSeekRequest struct {
	Model    string          `json:"model"`
	Messages []DeepSeekMessage `json:"messages"`
}

type DeepSeekMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type DeepSeekResponse struct {
	Choices []struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
}

const DEEPSEEK_API_KEY = "sk-d9224f5db9974dac9f7ce7ee65ae4ac8"

func main() {
	r := gin.Default()

	// VSCode 확장 프로그램(다른 출처)의 요청을 허용하기 위한 CORS 설정
	r.Use(cors.Default())

	// 1. 문제 제공 API
	r.GET("/problem/:id", func(c *gin.Context) {
		problemID := c.Param("id")

		if problemID == "1" {
			problem := Problem{
				ID:          "1",
				Title:       "두 수의 합 구하기",
				Description: "숫자 a와 b를 인자로 받아 두 수의 합을 반환하는 'add' 함수를 작성하세요.\n\n예시:\nadd(2, 3) → 5\nadd(10, 20) → 30",
				Template:    "function add(a, b) {\n  // 여기에 코드를 작성하세요\n  \n}",
				Runtime:     "nodejs",
			}
			c.JSON(http.StatusOK, problem)
		} else if problemID == "2" {
			problem := Problem{
				ID:    "2",
				Title: "HTTP 서버 만들기",
				Description: `Node.js, Deno, 또는 Bun을 사용하여 간단한 HTTP 서버를 만드세요.

요구사항:
1. 포트 3000에서 실행되어야 합니다.
2. GET / 요청에 대해 "Hello, DevSkill!" 텍스트를 반환해야 합니다.
3. GET /status 요청에 대해 JSON 형식으로 {"status": "ok"}를 반환해야 합니다.

선택한 런타임에 맞게 코드를 작성하세요.`,
				Template: `// Node.js 예시
const http = require('http');

const server = http.createServer((req, res) => {
  // 여기에 코드를 작성하세요
});

server.listen(3000, () => {
  console.log('Server running on port 3000');
});

// Deno 예시
// Deno.serve({ port: 3000 }, (req) => {
//   // 여기에 코드를 작성하세요
// });

// Bun 예시
// Bun.serve({
//   port: 3000,
//   fetch(req) {
//     // 여기에 코드를 작성하세요
//   }
// });`,
				Runtime: "nodejs", // 기본값, 사용자가 선택 가능
			}
			c.JSON(http.StatusOK, problem)
		} else {
			c.JSON(http.StatusNotFound, gin.H{"error": "문제를 찾을 수 없습니다."})
		}
	})

	// 2. 코드 제출 및 평가 API
	r.POST("/submit", func(c *gin.Context) {
		var submission Submission

		if err := c.ShouldBindJSON(&submission); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		fmt.Println("\n========== 코드 제출 받음 ==========")
		fmt.Printf("문제 ID: %s\n", submission.ProblemID)
		fmt.Printf("런타임: %s\n", submission.Runtime)
		fmt.Println("코드:")
		fmt.Println(submission.Code)
		fmt.Println("====================================\n")

		// 문제별 평가 수행
		var result EvaluationResult

		if submission.ProblemID == "1" {
			result = evaluateProblem1(submission)
		} else if submission.ProblemID == "2" {
			result = evaluateProblem2(submission)
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "알 수 없는 문제 ID입니다."})
			return
		}

		c.JSON(http.StatusOK, result)
	})

	// 서버 실행
	fmt.Println("🚀 DevSkill Evaluator 백엔드 서버가 http://localhost:8080 에서 실행 중입니다.")
	r.Run(":8080")
}

// evaluateProblem1 문제 1 (두 수의 합) 평가
func evaluateProblem1(submission Submission) EvaluationResult {
	result := EvaluationResult{
		Success:     true,
		Score:       0,
		TestResults: []string{},
	}

	// 임시 파일 생성
	tmpDir, err := ioutil.TempDir("", "devskill-eval-")
	if err != nil {
		result.Success = false
		result.Message = "임시 디렉토리 생성 실패"
		return result
	}
	defer os.RemoveAll(tmpDir)

	codeFile := filepath.Join(tmpDir, "solution.js")
	testCode := submission.Code + `

// 테스트 케이스
const tests = [
  { a: 2, b: 3, expected: 5 },
  { a: 10, b: 20, expected: 30 },
  { a: -5, b: 5, expected: 0 },
  { a: 0, b: 0, expected: 0 },
];

let passed = 0;
tests.forEach((test, i) => {
  const result = add(test.a, test.b);
  if (result === test.expected) {
    console.log('PASS: Test ' + (i+1));
    passed++;
  } else {
    console.log('FAIL: Test ' + (i+1) + ' - Expected ' + test.expected + ', got ' + result);
  }
});

console.log('SCORE:' + (passed * 25));
`

	if err := ioutil.WriteFile(codeFile, []byte(testCode), 0644); err != nil {
		result.Success = false
		result.Message = "코드 파일 작성 실패"
		return result
	}

	// Node.js로 실행
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "node", codeFile)
	output, err := cmd.CombinedOutput()
	result.ExecutionLog = string(output)

	if err != nil {
		result.Success = false
		result.Message = "코드 실행 중 오류 발생: " + err.Error()
		return result
	}

	// 출력 파싱
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.HasPrefix(line, "PASS:") || strings.HasPrefix(line, "FAIL:") {
			result.TestResults = append(result.TestResults, line)
		}
		if strings.HasPrefix(line, "SCORE:") {
			fmt.Sscanf(line, "SCORE:%d", &result.Score)
		}
	}

	if result.Score == 100 {
		result.Message = "🎉 모든 테스트를 통과했습니다!"
	} else if result.Score > 0 {
		result.Message = fmt.Sprintf("일부 테스트를 통과했습니다. (점수: %d/100)", result.Score)
	} else {
		result.Message = "테스트를 통과하지 못했습니다."
	}

	// AI 리뷰 요청
	result.AIReview = getAIReview(submission.Code, "두 수의 합을 구하는 함수")

	return result
}

// evaluateProblem2 문제 2 (HTTP 서버) 평가
func evaluateProblem2(submission Submission) EvaluationResult {
	result := EvaluationResult{
		Success:     true,
		Score:       0,
		TestResults: []string{},
	}

	// 임시 파일 생성
	tmpDir, err := ioutil.TempDir("", "devskill-server-")
	if err != nil {
		result.Success = false
		result.Message = "임시 디렉토리 생성 실패"
		return result
	}
	defer os.RemoveAll(tmpDir)

	var codeFile string
	var cmd *exec.Cmd

	// 런타임별 파일 확장자 및 실행 명령어 설정
	switch submission.Runtime {
	case "nodejs":
		codeFile = filepath.Join(tmpDir, "server.js")
		if err := ioutil.WriteFile(codeFile, []byte(submission.Code), 0644); err != nil {
			result.Success = false
			result.Message = "코드 파일 작성 실패"
			return result
		}
		cmd = exec.Command("node", codeFile)
	case "deno":
		codeFile = filepath.Join(tmpDir, "server.ts")
		if err := ioutil.WriteFile(codeFile, []byte(submission.Code), 0644); err != nil {
			result.Success = false
			result.Message = "코드 파일 작성 실패"
			return result
		}
		cmd = exec.Command("deno", "run", "--allow-net", codeFile)
	case "bun":
		codeFile = filepath.Join(tmpDir, "server.js")
		if err := ioutil.WriteFile(codeFile, []byte(submission.Code), 0644); err != nil {
			result.Success = false
			result.Message = "코드 파일 작성 실패"
			return result
		}
		cmd = exec.Command("bun", "run", codeFile)
	default:
		result.Success = false
		result.Message = "지원하지 않는 런타임입니다: " + submission.Runtime
		return result
	}

	// 서버 실행
	if err := cmd.Start(); err != nil {
		result.Success = false
		result.Message = "서버 실행 실패: " + err.Error()
		return result
	}
	defer cmd.Process.Kill()

	// 서버가 시작될 때까지 대기
	time.Sleep(2 * time.Second)

	// 테스트 케이스 실행
	testsPassed := 0

	// 테스트 1: GET / 요청
	resp, err := http.Get("http://localhost:3000/")
	if err == nil {
		defer resp.Body.Close()
		body, _ := ioutil.ReadAll(resp.Body)
		if strings.TrimSpace(string(body)) == "Hello, DevSkill!" {
			result.TestResults = append(result.TestResults, "PASS: GET / 요청 - 올바른 응답")
			testsPassed++
		} else {
			result.TestResults = append(result.TestResults, fmt.Sprintf("FAIL: GET / 요청 - 예상: 'Hello, DevSkill!', 실제: '%s'", string(body)))
		}
	} else {
		result.TestResults = append(result.TestResults, "FAIL: GET / 요청 - 서버 응답 없음")
	}

	// 테스트 2: GET /status 요청
	resp, err = http.Get("http://localhost:3000/status")
	if err == nil {
		defer resp.Body.Close()
		body, _ := ioutil.ReadAll(resp.Body)
		var jsonResp map[string]string
		if json.Unmarshal(body, &jsonResp) == nil && jsonResp["status"] == "ok" {
			result.TestResults = append(result.TestResults, "PASS: GET /status 요청 - 올바른 JSON 응답")
			testsPassed++
		} else {
			result.TestResults = append(result.TestResults, fmt.Sprintf("FAIL: GET /status 요청 - 예상: {\"status\":\"ok\"}, 실제: '%s'", string(body)))
		}
	} else {
		result.TestResults = append(result.TestResults, "FAIL: GET /status 요청 - 서버 응답 없음")
	}

	result.Score = testsPassed * 50 // 각 테스트 50점

	if result.Score == 100 {
		result.Message = "🎉 모든 테스트를 통과했습니다!"
	} else if result.Score > 0 {
		result.Message = fmt.Sprintf("일부 테스트를 통과했습니다. (점수: %d/100)", result.Score)
	} else {
		result.Message = "테스트를 통과하지 못했습니다."
	}

	// AI 리뷰 요청
	result.AIReview = getAIReview(submission.Code, fmt.Sprintf("%s를 사용한 HTTP 서버", submission.Runtime))

	return result
}

// getAIReview DeepSeek API를 사용하여 코드 리뷰 받기
func getAIReview(code string, problemDescription string) string {
	prompt := fmt.Sprintf(`다음은 "%s" 문제에 대한 코드입니다. 코드를 분석하고 다음 항목에 대해 피드백을 제공해주세요:

1. 코드 품질 (가독성, 유지보수성)
2. 성능 및 효율성
3. 개선 가능한 부분
4. 좋은 점

코드:
%s

간결하고 구체적으로 피드백해주세요.`, problemDescription, code)

	reqBody := DeepSeekRequest{
		Model: "deepseek-chat",
		Messages: []DeepSeekMessage{
			{
				Role:    "system",
				Content: "당신은 경험 많은 시니어 개발자입니다. 코드를 분석하고 건설적인 피드백을 제공합니다.",
			},
			{
				Role:    "user",
				Content: prompt,
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "AI 리뷰 요청 생성 실패"
	}

	req, err := http.NewRequest("POST", "https://api.deepseek.com/v1/chat/completions", bytes.NewBuffer(jsonData))
	if err != nil {
		return "AI 리뷰 요청 생성 실패"
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+DEEPSEEK_API_KEY)

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "AI 리뷰 요청 실패: " + err.Error()
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "AI 리뷰 응답 읽기 실패"
	}

	var deepseekResp DeepSeekResponse
	if err := json.Unmarshal(body, &deepseekResp); err != nil {
		return "AI 리뷰 응답 파싱 실패: " + string(body)
	}

	if len(deepseekResp.Choices) > 0 {
		return deepseekResp.Choices[0].Message.Content
	}

	return "AI 리뷰를 받을 수 없습니다."
}

