package main

// Config 软件配置（含 LLM 凭据与项目路径）。仅保存在本地 SQLite。
type Config struct {
	BaseURL         string  `json:"baseURL"`         // OpenAI 兼容地址，如 https://api.openai.com/v1
	APIKey          string  `json:"apiKey"`          // sk-...
	Model           string  `json:"model"`           // 默认 gpt-5.5，可自定义任意兼容模型名
	ApiStyle        string  `json:"apiStyle"`        // 调用方式：chat（/chat/completions） / responses（/responses，codex 风）
	ReasoningEffort string  `json:"reasoningEffort"` // 推理强度：""(默认) / minimal / low / medium / high
	Temperature     float64 `json:"temperature"`     // 生成温度（非推理模型时生效）
	ProjectPath     string  `json:"projectPath"`     // 前端项目根（mer_uniapp）路径
}

func defaultConfig() Config {
	return Config{
		BaseURL:         "https://api.openai.com/v1",
		APIKey:          "",
		Model:           "gpt-5.5",
		ApiStyle:        "chat",
		ReasoningEffort: "high", // 高度思考
		Temperature:     0.3,
		ProjectPath:     "",
	}
}
