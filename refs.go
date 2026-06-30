package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func nowStr() string { return time.Now().Format("2006-01-02 15:04") }

// FileImport 导入文件的结果（前端拿去 AddRef）。
type FileImport struct {
	Type    string `json:"type"`    // html / text / image
	Name    string `json:"name"`
	Content string `json:"content"` // 文本正文，或图片 dataURL
}

var imageExt = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".bmp": "image/bmp", ".svg": "image/svg+xml",
}

// readFileAsRef 按扩展名判断类型并读入内容。
func readFileAsRef(path string) (FileImport, error) {
	ext := strings.ToLower(filepath.Ext(path))
	name := filepath.Base(path)
	if mime, ok := imageExt[ext]; ok {
		data, err := os.ReadFile(path)
		if err != nil {
			return FileImport{}, err
		}
		url := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
		return FileImport{Type: "image", Name: name, Content: url}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return FileImport{}, err
	}
	content := string(data)
	if len(content) > 60000 {
		content = content[:60000] + "\n…(已截断)…"
	}
	typ := "text"
	if ext == ".html" || ext == ".htm" {
		typ = "html"
	}
	return FileImport{Type: typ, Name: name, Content: content}, nil
}

// 跳过的目录与文件（噪音/二进制/超大）。
var skipDirs = map[string]bool{
	"node_modules": true, ".git": true, "unpackage": true, "dist": true, "build": true,
	".idea": true, ".vscode": true, "vendor": true, ".next": true, ".nuxt": true,
}
var skipFiles = map[string]bool{
	"package-lock.json": true, "yarn.lock": true, "pnpm-lock.yaml": true, "go.sum": true,
}
var binExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true, ".bmp": true, ".ico": true,
	".svg": true, ".pdf": true, ".zip": true, ".gz": true, ".rar": true, ".7z": true, ".exe": true,
	".dll": true, ".so": true, ".bin": true, ".ttf": true, ".woff": true, ".woff2": true, ".eot": true,
	".mp4": true, ".mp3": true, ".mov": true, ".wav": true, ".psd": true, ".class": true, ".jar": true,
}

// readFolderAsText 把一个文件夹里的文本文件拼成一段输入内容（带文件头、限量）。
func readFolderAsText(root string) FileImport {
	var b strings.Builder
	fmt.Fprintf(&b, "【输入文件夹】%s\n\n", root)
	const (
		maxTotal   = 120000 // 总字符上限
		maxPerFile = 8000   // 单文件字符上限
		maxFiles   = 120    // 文件数上限
	)
	total, files := 0, 0
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || total >= maxTotal || files >= maxFiles {
			return nil
		}
		if info.IsDir() {
			if skipDirs[info.Name()] || strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if skipFiles[info.Name()] || binExt[strings.ToLower(filepath.Ext(path))] || info.Size() > 200000 {
			return nil
		}
		data, e := os.ReadFile(path)
		if e != nil {
			return nil
		}
		content := string(data)
		if len(content) > maxPerFile {
			content = content[:maxPerFile] + "\n…(截断)…"
		}
		rel, _ := filepath.Rel(root, path)
		fmt.Fprintf(&b, "\n===== %s =====\n%s\n", filepath.ToSlash(rel), content)
		total += len(content)
		files++
		return nil
	})
	fmt.Fprintf(&b, "\n（共纳入 %d 个文件，约 %d 字）", files, total)
	return FileImport{Type: "text", Name: filepath.Base(root) + "/", Content: b.String()}
}

// 本地项目摘要：列出结构 + 关键文件内容（控制 token）。
var keyFiles = []string{
	"package.json", "pages.json", "manifest.json", "README.md", "readme.md",
	"go.mod", "tsconfig.json", "vite.config.js", "uni.scss",
}

func summarizePath(root string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "本地项目目录：%s\n", root)

	// 目录结构（最多 2 层、上限 160 条）
	b.WriteString("【结构】\n")
	count := 0
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || count >= 160 {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		if rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		depth := strings.Count(rel, "/")
		// 跳过噪音目录
		base := info.Name()
		if info.IsDir() && (base == "node_modules" || base == ".git" || base == "unpackage" ||
			base == "dist" || base == "build" || strings.HasPrefix(base, ".")) {
			return filepath.SkipDir
		}
		if depth > 1 {
			return nil
		}
		if info.IsDir() {
			fmt.Fprintf(&b, "  %s/\n", rel)
		} else {
			fmt.Fprintf(&b, "  %s\n", rel)
		}
		count++
		return nil
	})

	// 关键文件内容
	for _, kf := range keyFiles {
		p := filepath.Join(root, kf)
		if data, err := os.ReadFile(p); err == nil {
			content := string(data)
			if len(content) > 4000 {
				content = content[:4000] + "\n…(截断)…"
			}
			fmt.Fprintf(&b, "\n【%s】\n%s\n", kf, content)
		}
	}
	return b.String()
}

// buildRefsContext 把所有参考拼成文本上下文 + 图片列表（dataURL）。
func buildRefsContext(refs []Ref) (string, []string) {
	if len(refs) == 0 {
		return "（无参考资料）", nil
	}
	var b strings.Builder
	var images []string
	for i, r := range refs {
		fmt.Fprintf(&b, "\n----- 参考%d：%s（类型:%s）-----\n", i+1, r.Name, r.Type)
		if strings.TrimSpace(r.Note) != "" {
			fmt.Fprintf(&b, "备注：%s\n", r.Note)
		}
		switch r.Type {
		case "path":
			b.WriteString(summarizePath(r.Content))
		case "image":
			images = append(images, r.Content)
			b.WriteString("（图片见随附图像）\n")
		default: // html / text
			c := r.Content
			if len(c) > 20000 {
				c = c[:20000] + "\n…(截断)…"
			}
			b.WriteString(c)
			b.WriteString("\n")
		}
	}
	return b.String(), images
}
