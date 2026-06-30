package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// OpenAI 兼容客户端：支持 chat（/chat/completions）与 responses（/responses，codex 风），均走 SSE 流式。

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// callLLMStream 发起一次流式补全；images 为可选图片 dataURL（多模态）；每段增量回调 onDelta（可为 nil）；返回完整文本。
func callLLMStream(ctx context.Context, cfg Config, system, user string, images []string, timeout time.Duration, onDelta func(string)) (string, error) {
	if strings.TrimSpace(cfg.BaseURL) == "" {
		return "", errors.New("未配置 base_url")
	}
	if strings.TrimSpace(cfg.APIKey) == "" {
		return "", errors.New("未配置 API Key (sk)")
	}
	if strings.TrimSpace(cfg.Model) == "" {
		return "", errors.New("未配置模型名")
	}

	base := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	var endpoint string
	var payload map[string]any

	if cfg.ApiStyle == "responses" {
		endpoint = base + "/responses"
		var input any = user
		if len(images) > 0 {
			parts := []any{map[string]any{"type": "input_text", "text": user}}
			for _, img := range images {
				parts = append(parts, map[string]any{"type": "input_image", "image_url": img})
			}
			input = []any{map[string]any{"role": "user", "content": parts}}
		}
		payload = map[string]any{
			"model":        cfg.Model,
			"instructions": system,
			"input":        input,
			"stream":       true,
		}
		if strings.TrimSpace(cfg.ReasoningEffort) != "" {
			payload["reasoning"] = map[string]any{"effort": cfg.ReasoningEffort}
		} else {
			payload["temperature"] = cfg.Temperature
		}
	} else {
		endpoint = base + "/chat/completions"
		var userContent any = user
		if len(images) > 0 {
			parts := []any{map[string]any{"type": "text", "text": user}}
			for _, img := range images {
				parts = append(parts, map[string]any{"type": "image_url", "image_url": map[string]any{"url": img}})
			}
			userContent = parts
		}
		payload = map[string]any{
			"model": cfg.Model,
			"messages": []any{
				map[string]any{"role": "system", "content": system},
				map[string]any{"role": "user", "content": userContent},
			},
			"stream": true,
		}
		if strings.TrimSpace(cfg.ReasoningEffort) != "" {
			payload["reasoning_effort"] = cfg.ReasoningEffort
		} else {
			payload["temperature"] = cfg.Temperature
		}
	}

	buf, _ := json.Marshal(payload)

	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodPost, endpoint, bytes.NewReader(buf))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "text/event-stream")
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(cfg.APIKey))

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求失败：%w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		raw, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("接口返回 %d：%s", resp.StatusCode, snippet(raw))
	}

	var sb strings.Builder
	reader := bufio.NewReader(resp.Body)
	for {
		lineBytes, err := reader.ReadBytes('\n')
		if len(lineBytes) > 0 {
			line := strings.TrimRight(string(lineBytes), "\r\n")
			if strings.HasPrefix(line, "data:") {
				data := strings.TrimSpace(line[5:])
				if data == "" || data == "[DONE]" {
					if data == "[DONE]" {
						break
					}
					continue
				}
				piece, ferr := extractDelta(data)
				if ferr != "" {
					return sb.String(), errors.New(ferr)
				}
				if piece != "" {
					sb.WriteString(piece)
					if onDelta != nil {
						onDelta(piece)
					}
				}
			}
		}
		if err != nil {
			if err == io.EOF {
				break
			}
			return sb.String(), fmt.Errorf("读取流失败：%w", err)
		}
	}

	out := sb.String()
	if strings.TrimSpace(out) == "" {
		return "", errors.New("模型未返回内容（检查模型名 / 调用方式 / 推理参数是否被接口支持）")
	}
	return out, nil
}

// extractDelta 从一条 SSE data JSON 里取增量文本；返回(文本, 错误串)。兼容 chat 与 responses。
func extractDelta(data string) (string, string) {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal([]byte(data), &obj); err != nil {
		return "", "" // 非 JSON 行，忽略
	}

	// 接口错误事件
	if e, ok := obj["error"]; ok {
		var em struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(e, &em) == nil && em.Message != "" {
			return "", em.Message
		}
	}

	// chat 风格：choices[0].delta.content
	if ch, ok := obj["choices"]; ok {
		var choices []struct {
			Delta struct {
				Content string `json:"content"`
			} `json:"delta"`
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(ch, &choices) == nil && len(choices) > 0 {
			if choices[0].Delta.Content != "" {
				return choices[0].Delta.Content, ""
			}
			return choices[0].Message.Content, ""
		}
		return "", ""
	}

	// responses 风格：type=response.output_text.delta，取 delta
	if t, ok := obj["type"]; ok {
		var ts string
		_ = json.Unmarshal(t, &ts)
		switch ts {
		case "response.output_text.delta":
			var d string
			_ = json.Unmarshal(obj["delta"], &d)
			return d, ""
		case "error", "response.error", "response.failed":
			var em struct {
				Message string `json:"message"`
			}
			if v, ok := obj["error"]; ok {
				_ = json.Unmarshal(v, &em)
			}
			if em.Message == "" {
				em.Message = "接口返回错误事件"
			}
			return "", em.Message
		}
	}
	return "", ""
}

func snippet(b []byte) string {
	s := string(b)
	if len(s) > 300 {
		s = s[:300]
	}
	return s
}
