package main

import "strings"

// ============================================================
//  内置提示词（完全集成在软件内，独立于任何外部 skills 系统）
//  通用范式：输入 → 参考 → 输出（结果 / 总结）/（文档）
// ============================================================

// baseSystemPrompt 基础系统提示词（可在设置里编辑；下面再拼接启用的 skills）。
const baseSystemPrompt = `你是资深全栈 + UI/UX 工程师，同时是严谨的技术文档作者。
你会收到【参考资料】与【输入】，按【任务】产出。

参考资料可能包含：本地项目的目录结构与关键文件、HTML、文字说明、图片。
铁律：必须结合参考资料，产物在结构/命名/样式/技术栈上与既有项目保持一致；
不臆造与参考冲突的写法；涉及改动只给前端层面，不臆改后端/接口字段。

下面是启用的能力模块（Skills），按顺序逐条遵守：`

// defaultSkills 内置 skills（首次运行写入 SQLite；用户可增删改、排执行顺序、启停）。
func defaultSkills() []Skill {
	return []Skill{
		{Name: "对齐既有项目", Builtin: true, Enabled: true, SortOrder: 1, Content: "产物必须复用参考项目里已有的样式令牌/组件/命名习惯；客户或外部素材里的零散样式一律映射到参考项目的规范，不照搬。"},
		{Name: "只动前端 · 可回滚", Builtin: true, Enabled: true, SortOrder: 2, Content: "只涉及前端：不改后端、接口字段、store 语义。改动给\"最小范围 + 回滚点\"；删除优先隐藏可回滚；假数据标注对应真实字段，不当成品。"},
		{Name: "三端/多端兼容", Builtin: true, Enabled: true, SortOrder: 3, Content: "若参考是 Uniapp 等多端工程：导航/状态栏/安全区/支付/定位 等端差异给 #ifdef 方案；保留 rpx、iconfont、data-theme 换肤、骨架屏。"},
		{Name: "UI/UX Pro Max 红线", Builtin: true, Enabled: true, SortOrder: 4, Content: "层级（一屏一主操作）/ 间距有节奏 / 触控热区足够大 / 文字对比度达标 / 同类元素一致 / 有反馈态（hover/active/loading/空态）。"},
		{Name: "项目记忆（可自填）", Builtin: true, Enabled: true, SortOrder: 5, Content: "在此持续追加该项目的偏好与历史决策，例如：金额用价格色、删除默认隐藏可回滚 等。"},
	}
}

// buildSystemPrompt 基础提示词 + 启用 skills（按顺序）。
func buildSystemPrompt(base string, skills []Skill) string {
	var b strings.Builder
	b.WriteString(base)
	for _, s := range skills {
		if !s.Enabled {
			continue
		}
		b.WriteString("\n\n## ")
		b.WriteString(s.Name)
		b.WriteString("\n")
		b.WriteString(s.Content)
	}
	return b.String()
}

// buildUserPrompt 组装本次任务用户消息。mode: result / skills / devdoc / designdoc。
func buildUserPrompt(mode, inputText, inputHTML, refsContext string) string {
	var b strings.Builder
	b.WriteString("# 参考资料（务必结合，保持与既有项目一致）\n")
	b.WriteString(refsContext)
	b.WriteString("\n\n# 输入\n")
	if strings.TrimSpace(inputText) != "" {
		b.WriteString(inputText + "\n")
	}
	if strings.TrimSpace(inputHTML) != "" {
		h := inputHTML
		if len(h) > 100000 {
			h = h[:100000] + "\n…(截断)…"
		}
		b.WriteString("\n附带输入内容（导入的文件/文件夹）：\n```\n" + h + "\n```\n")
	}
	if strings.TrimSpace(inputText) == "" && strings.TrimSpace(inputHTML) == "" {
		b.WriteString("（无显式输入，请基于参考资料完成任务）\n")
	}

	b.WriteString("\n# 任务\n")
	switch mode {
	case "skills":
		b.WriteString(`依据参考资料，生成【项目级 Skills 文档】：把该项目的关键规范、约定、可复用模式、踩坑点，整理成开发可直接照做的 skills 清单（每条：名称 + 适用场景 + 具体规则 + 示例）。
只输出一段，分隔符独占一行：
===DOC===
（一份完整、可独立在浏览器打开的 HTML 文档）`)
	case "devdoc":
		b.WriteString(`依据参考资料，生成【开发文档】：技术栈、目录结构说明、核心模块、关键流程、接口约定（仅描述现状不臆改）、本地运行、注意事项。
只输出一段，分隔符独占一行：
===DOC===
（一份完整、可独立在浏览器打开的 HTML 文档）`)
	case "designdoc":
		b.WriteString(`依据参考资料，生成【设计文档】：设计令牌（色/字号/间距/圆角）、组件规范、布局栅格、交互与动效、可访问性红线、反例。
只输出一段，分隔符独占一行：
===DOC===
（一份完整、可独立在浏览器打开的 HTML 文档）`)
	default: // result
		b.WriteString(`依据【输入】与【参考】，产出最终【结果】与【总结】，两者都要。严格输出两段，分隔符各独占一行，段内不要额外解释：
===RESULT===
（完整、可独立在浏览器打开的 HTML，即最终结果/产物界面；风格须对齐参考项目的设计规范）
===SUMMARY===
（完整 HTML：做了什么 / 关键变更点 / 与参考的差异映射 / 注意事项 / 待确认项）`)
	}
	return b.String()
}

// ---- 解析 ----

func extractSection(s, start, end string) string {
	i := strings.Index(s, start)
	if i < 0 {
		return ""
	}
	after := s[i+len(start):]
	if end == "" {
		return strings.TrimSpace(after)
	}
	j := strings.Index(after, end)
	if j < 0 {
		return strings.TrimSpace(after)
	}
	return strings.TrimSpace(after[:j])
}

// parseResultSummary 取 ===RESULT=== / ===SUMMARY=== 两段。
func parseResultSummary(out string) (string, string) {
	res := extractSection(out, "===RESULT===", "===SUMMARY===")
	sum := extractSection(out, "===SUMMARY===", "")
	if strings.TrimSpace(res) == "" && strings.TrimSpace(sum) == "" {
		return out, "" // 兜底
	}
	return res, sum
}

// parseDoc 取 ===DOC=== 一段。
func parseDoc(out string) string {
	d := extractSection(out, "===DOC===", "")
	if strings.TrimSpace(d) == "" {
		return out
	}
	return d
}

// ensureHTML 若模型返回的是片段（无 html 根），补一层基础外壳。
func ensureHTML(s string) string {
	if strings.TrimSpace(s) == "" {
		return "<!DOCTYPE html><meta charset=\"utf-8\"><div style=\"padding:40px;color:#999;font-family:sans-serif\">（本次未生成内容）</div>"
	}
	low := strings.ToLower(s)
	if strings.Contains(low, "<html") || strings.Contains(low, "<!doctype") {
		return s
	}
	return "<!DOCTYPE html><html lang=\"zh-CN\"><head><meta charset=\"utf-8\">" +
		"<meta name=\"viewport\" content=\"width=device-width,initial-scale=1\">" +
		"<style>body{font-family:-apple-system,'PingFang SC','Microsoft YaHei',sans-serif;color:#2b2420;line-height:1.7;padding:28px;max-width:980px;margin:0 auto;background:#FBF6F2;}</style>" +
		"</head><body>" + s + "</body></html>"
}
