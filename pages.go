package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// PageInfo 一个可对齐的页面。
type PageInfo struct {
	Title string `json:"title"` // 页面标题（navigationBarTitleText）
	Route string `json:"route"` // 路由，如 pages/user/index
	File  string `json:"file"`  // 相对项目根的 .vue 文件，如 pages/user/index.vue
}

var (
	reLineComment  = regexp.MustCompile(`(?m)//.*$`)
	reBlockComment = regexp.MustCompile(`(?s)/\*.*?\*/`)
	reTrailComma   = regexp.MustCompile(`,(\s*[}\]])`)
)

// cleanJSONC 把 uniapp 的 pages.json（带注释、可能有尾逗号）清成可解析 JSON。
func cleanJSONC(s string) string {
	s = reBlockComment.ReplaceAllString(s, "")
	s = reLineComment.ReplaceAllString(s, "")
	s = reTrailComma.ReplaceAllString(s, "$1")
	return s
}

type pagesJSON struct {
	Pages []struct {
		Path  string `json:"path"`
		Style struct {
			Title string `json:"navigationBarTitleText"`
		} `json:"style"`
	} `json:"pages"`
	SubPackages []struct {
		Root  string `json:"root"`
		Pages []struct {
			Path  string `json:"path"`
			Style struct {
				Title string `json:"navigationBarTitleText"`
			} `json:"style"`
		} `json:"pages"`
	} `json:"subPackages"`
}

// scanPages 优先解析 pages.json；失败则文件系统兜底扫描 .vue。
func scanPages(projectRoot string) []PageInfo {
	var out []PageInfo
	seen := map[string]bool{}

	add := func(title, route string) {
		route = strings.TrimSpace(route)
		if route == "" {
			return
		}
		file := resolveVue(projectRoot, route)
		key := file + "|" + route
		if seen[key] {
			return
		}
		seen[key] = true
		if strings.TrimSpace(title) == "" {
			title = lastSeg(route)
		}
		out = append(out, PageInfo{Title: title, Route: route, File: file})
	}

	data, err := os.ReadFile(filepath.Join(projectRoot, "pages.json"))
	if err == nil {
		var pj pagesJSON
		if json.Unmarshal([]byte(cleanJSONC(string(data))), &pj) == nil {
			for _, p := range pj.Pages {
				add(p.Style.Title, p.Path)
			}
			for _, sp := range pj.SubPackages {
				for _, p := range sp.Pages {
					add(p.Style.Title, strings.TrimRight(sp.Root, "/")+"/"+p.Path)
				}
			}
		}
	}

	if len(out) == 0 {
		// 兜底：扫描 pages/ 与 subPackage/ 下的 .vue
		for _, base := range []string{"pages", "subPackage", "subpackage"} {
			root := filepath.Join(projectRoot, base)
			_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
				if err != nil || info.IsDir() {
					return nil
				}
				if strings.HasSuffix(path, ".vue") {
					rel, _ := filepath.Rel(projectRoot, path)
					rel = filepath.ToSlash(rel)
					out = append(out, PageInfo{Title: lastDir(rel), Route: strings.TrimSuffix(rel, ".vue"), File: rel})
				}
				return nil
			})
		}
	}
	return out
}

// resolveVue 把路由解析成实际存在的 .vue 相对路径。
func resolveVue(projectRoot, route string) string {
	route = strings.TrimSuffix(route, ".vue")
	candidates := []string{route + ".vue"}
	// 有些路由指向目录，实际文件是 index.vue
	candidates = append(candidates, filepath.ToSlash(filepath.Join(route, "index.vue")))
	for _, c := range candidates {
		if _, err := os.Stat(filepath.Join(projectRoot, filepath.FromSlash(c))); err == nil {
			return c
		}
	}
	return route + ".vue"
}

func lastSeg(route string) string {
	parts := strings.Split(strings.Trim(route, "/"), "/")
	if len(parts) == 0 {
		return route
	}
	last := parts[len(parts)-1]
	if last == "index" && len(parts) >= 2 {
		return parts[len(parts)-2]
	}
	return last
}

func lastDir(rel string) string {
	return lastSeg(strings.TrimSuffix(rel, ".vue"))
}

// matchPage 按客户文件名/标题，在 pages 里挑最可能的一项；返回索引，-1 表示无。
func matchPage(pages []PageInfo, customerName string) int {
	name := strings.TrimSpace(customerName)
	name = strings.TrimSuffix(name, ".html")
	name = strings.TrimSuffix(name, ".htm")
	if name == "" {
		return -1
	}
	best, bestScore := -1, 0
	for i, p := range pages {
		score := 0
		if p.Title == name || lastSeg(p.Route) == name {
			score = 100
		} else if strings.Contains(p.Title, name) || strings.Contains(name, p.Title) {
			score = 60
		} else if strings.Contains(p.Route, name) {
			score = 40
		}
		if score > bestScore {
			best, bestScore = i, score
		}
	}
	return best
}
