// Package tts 提供语音合成任务创建和轮询接口，当前直接调用公共 TTS 客户端。
package tts

import (
	"DocMind/common/code"
	"DocMind/common/tts"
	"DocMind/controller"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type (
	// TTSRequest 接收待合成文本，空字符串由创建控制器显式拒绝。
	TTSRequest struct {
		Text string `json:"text,omitempty"`
	}
	// TTSResponse 返回异步任务 ID，不包含立即可播放的音频。
	TTSResponse struct {
		TaskID string `json:"task_id,omitempty"`
		controller.Response
	}
	// QueryTTSResponse 返回任务状态，并在存在成功结果时携带音频 URL。
	QueryTTSResponse struct {
		TaskID     string `json:"task_id,omitempty"`
		TaskStatus string `json:"task_status,omitempty"`
		TaskResult string `json:"task_result,omitempty"`
		controller.Response
	}
)

// TTSServices 是控制器对公共 TTS 客户端的轻量包装，不保存任务状态。
type TTSServices struct {
	ttsService *tts.TTSService
}

// NewTTSServices 创建本次调用使用的 TTS 客户端包装，不执行外部请求。
func NewTTSServices() *TTSServices {
	return &TTSServices{
		ttsService: tts.NewTTSService(),
	}
}

// CreateTTSTask 校验文本并提交异步任务，成功后由客户端通过 task_id 轮询结果。
func CreateTTSTask(c *gin.Context) {
	tts := NewTTSServices()
	req := new(TTSRequest)
	res := new(TTSResponse)
	if err := c.ShouldBindJSON(req); err != nil {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	// 创建TTS任务并返回任务ID，由前端轮询查询结果
	taskID, err := tts.ttsService.CreateTTS(c, req.Text)
	if err != nil {
		log.Printf("create TTS task failed: %v", err)
		c.JSON(http.StatusOK, res.CodeOf(code.TTSFail))
		return
	}

	res.Success()
	res.TaskID = taskID
	c.JSON(http.StatusOK, res)

}

// QueryTTSTask 从查询参数读取 task_id，返回远程响应中的首个任务状态及可用音频地址。
// 当前不记录任务与用户的归属，路由鉴权不等于任务级授权。
func QueryTTSTask(c *gin.Context) {
	tts := NewTTSServices()
	res := new(QueryTTSResponse)
	taskID := c.Query("task_id")
	if taskID == "" {
		c.JSON(http.StatusOK, res.CodeOf(code.CodeInvalidParams))
		return
	}

	TTSQueryResponse, err := tts.ttsService.QueryTTSFull(c, taskID)
	if err != nil {
		log.Printf("query TTS task failed: %v", err)
		c.JSON(http.StatusOK, res.CodeOf(code.TTSFail))
		return
	}

	if len(TTSQueryResponse.TasksInfo) == 0 {
		c.JSON(http.StatusOK, res.CodeOf(code.TTSFail))
		return
	}

	res.Success()
	res.TaskID = TTSQueryResponse.TasksInfo[0].TaskID

	// 检查 TaskResult 是否为 nil，避免空指针异常
	if TTSQueryResponse.TasksInfo[0].TaskResult != nil {
		res.TaskResult = TTSQueryResponse.TasksInfo[0].TaskResult.SpeechURL
	}
	res.TaskStatus = TTSQueryResponse.TasksInfo[0].TaskStatus
	c.JSON(http.StatusOK, res)
}
