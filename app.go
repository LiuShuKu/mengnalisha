package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 应用主体。
type App struct {
	ctx   context.Context
	cfg   Config
	store *Store
}

func NewApp() *App {
	a := &App{cfg: defaultConfig()}
	if st, err := openStore(); err == nil {
		a.store = st
		a.cfg = st.LoadConfig()
	}
	return a
}

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

// ---------- 配置 ----------

func (a *App) GetConfig() Config { return a.cfg }

func (a *App) SaveConfig(c Config) error {
	a.cfg = c
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.SaveConfig(c)
}

// ---------- 项目 ----------

func (a *App) ListProjects() ([]Project, error) {
	if a.store == nil {
		return nil, nil
	}
	return a.store.ListProjects()
}
func (a *App) CreateProject(name, desc string) (int64, error) {
	if a.store == nil {
		return 0, errors.New("本地数据库未就绪")
	}
	if strings.TrimSpace(name) == "" {
		return 0, errors.New("项目名不能为空")
	}
	return a.store.CreateProject(name, desc)
}
func (a *App) UpdateProject(p Project) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.UpdateProject(p)
}
func (a *App) DeleteProject(id int64) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.DeleteProject(id)
}

// ---------- 参考资料 ----------

func (a *App) ListRefs(projectID int64) ([]Ref, error) {
	if a.store == nil {
		return nil, nil
	}
	return a.store.ListRefs(projectID)
}

// AddPathRef 选一个本地项目目录加为参考。
func (a *App) AddPathRef(projectID int64, note string) (Ref, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "选择作为参考的本地项目目录"})
	if err != nil || dir == "" {
		return Ref{}, err
	}
	r := Ref{ProjectID: projectID, Type: "path", Name: filepath.Base(dir), Content: dir, Note: note}
	id, err := a.store.AddRef(r)
	if err != nil {
		return Ref{}, err
	}
	r.ID, r.CreatedAt = id, nowStr()
	return r, nil
}

// AddFileRef 选一个文件（html/文字/图片）加为参考。
func (a *App) AddFileRef(projectID int64, note string) (Ref, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择参考文件（HTML / 文本 / 图片）",
		Filters: []runtime.FileFilter{
			{DisplayName: "支持的文件", Pattern: "*.html;*.htm;*.txt;*.md;*.json;*.png;*.jpg;*.jpeg;*.gif;*.webp;*.bmp;*.svg"},
			{DisplayName: "全部文件", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return Ref{}, err
	}
	fi, err := readFileAsRef(path)
	if err != nil {
		return Ref{}, err
	}
	r := Ref{ProjectID: projectID, Type: fi.Type, Name: fi.Name, Content: fi.Content, Note: note}
	id, err := a.store.AddRef(r)
	if err != nil {
		return Ref{}, err
	}
	r.ID, r.CreatedAt = id, nowStr()
	return r, nil
}

// AddTextRef 直接加一段文字参考。
func (a *App) AddTextRef(projectID int64, name, content, note string) (Ref, error) {
	if strings.TrimSpace(content) == "" {
		return Ref{}, errors.New("内容不能为空")
	}
	if strings.TrimSpace(name) == "" {
		name = "文字参考"
	}
	r := Ref{ProjectID: projectID, Type: "text", Name: name, Content: content, Note: note}
	id, err := a.store.AddRef(r)
	if err != nil {
		return Ref{}, err
	}
	r.ID, r.CreatedAt = id, nowStr()
	return r, nil
}

func (a *App) UpdateRefNote(id int64, note string) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.UpdateRefNote(id, note)
}
func (a *App) DeleteRef(id int64) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.DeleteRef(id)
}

// ImportInputFile 选一个文件作为「输入」（HTML/文本），不入库，直接返回内容。
func (a *App) ImportInputFile() (FileImport, error) {
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择输入文件（HTML / 文本）",
		Filters: []runtime.FileFilter{
			{DisplayName: "HTML / 文本", Pattern: "*.html;*.htm;*.txt;*.md;*.json;*.vue"},
			{DisplayName: "全部文件", Pattern: "*.*"},
		},
	})
	if err != nil || path == "" {
		return FileImport{}, err
	}
	return readFileAsRef(path)
}

// ImportInputFolder 选一个文件夹作为「输入」，读取其中文本文件拼成内容（不入库）。
func (a *App) ImportInputFolder() (FileImport, error) {
	dir, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "选择作为输入的文件夹",
		CanCreateDirectories: false,
	})
	if err != nil || dir == "" {
		return FileImport{}, err
	}
	return readFolderAsText(dir), nil
}

// 兼容旧调用：选目录返回路径（设置页用）。
func (a *App) SelectProjectDir() (string, error) {
	return runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{Title: "选择目录"})
}

// ---------- 提示词 & Skills ----------

func (a *App) GetSystemPrompt() string {
	if a.store == nil {
		return baseSystemPrompt
	}
	return a.store.GetSetting("system_prompt", baseSystemPrompt)
}
func (a *App) SetSystemPrompt(s string) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.SetSetting("system_prompt", s)
}
func (a *App) ListSkills() ([]Skill, error) {
	if a.store == nil {
		return defaultSkills(), nil
	}
	return a.store.ListSkills()
}
func (a *App) UpsertSkill(sk Skill) (int64, error) {
	if a.store == nil {
		return 0, errors.New("本地数据库未就绪")
	}
	return a.store.UpsertSkill(sk)
}
func (a *App) DeleteSkill(id int64) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.DeleteSkill(id)
}
func (a *App) ReorderSkills(ids []int64) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.ReorderSkills(ids)
}
func (a *App) ResetPromptsAndSkills() error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.ResetPromptsAndSkills()
}

func (a *App) composeSystem() string {
	base := baseSystemPrompt
	var skills []Skill
	if a.store != nil {
		base = a.store.GetSetting("system_prompt", baseSystemPrompt)
		skills, _ = a.store.ListSkills()
	} else {
		skills = defaultSkills()
	}
	return buildSystemPrompt(base, skills)
}

// ---------- 测试连接 ----------

func (a *App) TestConnection(c Config) (string, error) {
	out, err := callLLMStream(a.ctx, c, "你是连通性测试助手。", "只回复两个字：可用", nil, 40*time.Second, nil)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// ---------- 生成 ----------

type GenReq struct {
	ProjectID int64  `json:"projectId"`
	Mode      string `json:"mode"` // result / skills / devdoc / designdoc
	InputText string `json:"inputText"`
	InputHTML string `json:"inputHTML"`
}

type GenResult struct {
	Mode        string `json:"mode"`
	ResultHTML  string `json:"resultHTML"`
	SummaryHTML string `json:"summaryHTML"`
	Doc         string `json:"doc"`
	Raw         string `json:"raw"`
}

var modeTitle = map[string]string{
	"result": "结果", "skills": "项目 Skills", "devdoc": "开发文档", "designdoc": "设计文档",
}

// Generate 核心：加载参考 → 调模型（流式/多模态）→ 解析 → 归档。
func (a *App) Generate(req GenReq) (GenResult, error) {
	var res GenResult
	res.Mode = req.Mode
	if strings.TrimSpace(a.cfg.APIKey) == "" || strings.TrimSpace(a.cfg.BaseURL) == "" {
		return res, errors.New("请先在「设置」里填写 base_url 与 API Key")
	}

	var refs []Ref
	if a.store != nil {
		refs, _ = a.store.ListRefs(req.ProjectID)
	}
	refsContext, images := buildRefsContext(refs)

	if req.Mode == "result" && strings.TrimSpace(req.InputText) == "" &&
		strings.TrimSpace(req.InputHTML) == "" && len(refs) == 0 {
		return res, errors.New("请至少提供输入或一条参考资料")
	}

	system := a.composeSystem()
	user := buildUserPrompt(req.Mode, req.InputText, req.InputHTML, refsContext)

	runtime.EventsEmit(a.ctx, "gen:start")
	out, err := callLLMStream(a.ctx, a.cfg, system, user, images, 360*time.Second, func(p string) {
		runtime.EventsEmit(a.ctx, "gen:delta", p)
	})
	if err != nil {
		runtime.EventsEmit(a.ctx, "gen:error", err.Error())
		return res, err
	}
	res.Raw = out

	title := strings.TrimSpace(req.InputText)
	if len(title) > 24 {
		title = title[:24]
	}
	if title == "" {
		title = modeTitle[req.Mode]
	}

	o := Output{ProjectID: req.ProjectID, Title: title, Mode: req.Mode, InputText: req.InputText}
	if req.Mode == "result" {
		result, summary := parseResultSummary(out)
		res.ResultHTML = ensureHTML(result)
		res.SummaryHTML = ensureHTML(summary)
		o.ResultHTML, o.SummaryHTML = res.ResultHTML, res.SummaryHTML
	} else {
		doc := ensureHTML(parseDoc(out))
		res.Doc = doc
		o.ResultHTML = doc
	}
	if a.store != nil {
		_, _ = a.store.AddOutput(o)
	}
	runtime.EventsEmit(a.ctx, "gen:done")
	return res, nil
}

// ---------- 输出历史 ----------

func (a *App) ListOutputs(projectID int64) ([]Output, error) {
	if a.store == nil {
		return nil, nil
	}
	return a.store.ListOutputs(projectID)
}
func (a *App) GetOutput(id int64) (Output, error) {
	if a.store == nil {
		return Output{}, errors.New("本地数据库未就绪")
	}
	return a.store.GetOutput(id)
}
func (a *App) DeleteOutput(id int64) error {
	if a.store == nil {
		return errors.New("本地数据库未就绪")
	}
	return a.store.DeleteOutput(id)
}

// ---------- 导出 ----------

type ExportReq struct {
	Title       string `json:"title"`
	Mode        string `json:"mode"`
	ResultHTML  string `json:"resultHTML"`
	SummaryHTML string `json:"summaryHTML"`
	Doc         string `json:"doc"`
}

func (a *App) ExportOutputs(req ExportReq) (string, error) {
	base, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title:                "选择导出位置（可在此新建文件夹）",
		CanCreateDirectories: true,
	})
	if err != nil || base == "" {
		return "", err
	}
	title := req.Title
	if strings.TrimSpace(title) == "" {
		title = modeTitle[req.Mode]
	}
	dir := filepath.Join(base, safeName(title)+"_"+strings.ReplaceAll(nowStr(), ":", "-"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	write := func(name, content string) {
		if strings.TrimSpace(content) != "" {
			_ = os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
		}
	}
	if req.Mode == "result" {
		write("结果.html", req.ResultHTML)
		write("总结.html", req.SummaryHTML)
	} else {
		write(modeTitle[req.Mode]+".html", req.Doc)
	}
	openFolder(dir) // 导出后自动打开文件夹
	return dir, nil
}

// ExportToFolder 直接把已选目录（或新建的子文件夹）作为导出根，不再弹框——
// 供前端"导出到指定文件夹"复用（保留扩展位）。
func openFolder(dir string) {
	// Windows 用资源管理器打开；忽略其非零退出码
	_ = exec.Command("explorer", dir).Start()
}

func safeName(s string) string {
	for _, b := range []string{"/", "\\", ":", "*", "?", "\"", "<", ">", "|"} {
		s = strings.ReplaceAll(s, b, "_")
	}
	return strings.TrimSpace(s)
}
