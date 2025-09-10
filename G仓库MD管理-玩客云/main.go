package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	GitHubClientID     = getenv("GITHUB_CLIENT_ID", "your_github_client_id")
	GitHubClientSecret = getenv("GITHUB_CLIENT_SECRET", "your_github_client_secret")
	GitHubRedirectURI  = getenv("GITHUB_REDIRECT_URI", "http://localhost:6201/auth/callback")
)

func getenv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

type User struct {
	ID    int    `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// 用户会话管理
type UserSession struct {
	User  *User
	Token string
}

var (
	sessions     = make(map[string]*UserSession)
	sessionMutex sync.RWMutex
)

func main() {
	// 基本路由
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/auth/github", githubAuthHandler)
	http.HandleFunc("/auth/callback", githubCallbackHandler)
	http.HandleFunc("/admin", adminHandler)
	http.HandleFunc("/logout", logoutHandler)

	// API 路由
	http.HandleFunc("/api/user", apiUserHandler)
	http.HandleFunc("/api/repos", apiReposHandler)
	http.HandleFunc("/api/repos/", apiBranchesHandler)
	http.HandleFunc("/api/files", apiFilesHandler)
	http.HandleFunc("/api/filetree", apiFileTreeHandler)
	http.HandleFunc("/api/file/content", apiFileContentHandler)
	http.HandleFunc("/api/file", apiFileHandler)

	// 静态文件
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "6201"
	}

	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>G仓库MD管理 - 登录</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            display: flex;
            align-items: center;
            justify-content: center;
        }
        .login-container {
            background: white;
            padding: 3rem;
            border-radius: 12px;
            box-shadow: 0 20px 40px rgba(0,0,0,0.1);
            text-align: center;
            max-width: 400px;
            width: 90%;
        }
        .logo {
            font-size: 2.5rem;
            font-weight: bold;
            color: #333;
            margin-bottom: 1rem;
        }
        .subtitle {
            color: #666;
            margin-bottom: 2rem;
            font-size: 1.1rem;
        }
        .github-btn {
            background: #24292e;
            color: white;
            padding: 12px 24px;
            border: none;
            border-radius: 8px;
            font-size: 1rem;
            cursor: pointer;
            text-decoration: none;
            display: inline-flex;
            align-items: center;
            gap: 8px;
            transition: background 0.3s;
        }
        .github-btn:hover { background: #1a1e22; }
        .status {
            margin-top: 2rem;
            padding: 1rem;
            background: #e8f5e8;
            border-radius: 8px;
            color: #2d5a2d;
        }
    </style>
</head>
<body>
    <div class="login-container">
        <div class="logo">📝 G仓库MD管理</div>
        <div class="subtitle">多用户 GitHub 博客管理系统</div>
        
        <a href="/auth/github" class="github-btn">
            <svg width="20" height="20" viewBox="0 0 16 16" fill="currentColor">
                <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z"/>
            </svg>
            使用 GitHub 登录
        </a>
    </div>
</body>
</html>`

	t, _ := template.New("index").Parse(tmpl)
	t.Execute(w, nil)
}

func githubAuthHandler(w http.ResponseWriter, r *http.Request) {
	authURL := fmt.Sprintf("https://github.com/login/oauth/authorize?client_id=%s&redirect_uri=%s&scope=repo",
		GitHubClientID, GitHubRedirectURI)
	http.Redirect(w, r, authURL, http.StatusFound)
}

func githubCallbackHandler(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "No code provided", http.StatusBadRequest)
		return
	}

	// 交换 code 获取 access token
	token, err := ExchangeCodeForToken(code)
	if err != nil {
		log.Printf("Failed to exchange code for token: %v", err)
		http.Error(w, "Failed to authenticate", http.StatusInternalServerError)
		return
	}

	// 获取用户信息
	client := NewGitHubClient(token)
	user, err := client.GetUser()
	if err != nil {
		log.Printf("Failed to get user info: %v", err)
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}

	// 创建会话
	sessionID := generateSessionID()
	sessionMutex.Lock()
	sessions[sessionID] = &UserSession{
		User:  user,
		Token: token,
	}
	sessionMutex.Unlock()

	// 设置 cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   false,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/admin", http.StatusFound)
}

func adminHandler(w http.ResponseWriter, r *http.Request) {
	// 检查用户是否已登录
	session := getSession(r)
	if session == nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}

	// 读取模板文件
	tmplPath := filepath.Join("templates", "admin.html")
	tmpl, err := template.ParseFiles(tmplPath)
	if err != nil {
		log.Printf("Failed to parse template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	data := map[string]interface{}{
		"title": "Hexo CMS - 管理后台",
		"user":  session.User,
	}

	if err := tmpl.Execute(w, data); err != nil {
		log.Printf("Failed to execute template: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

// 退出登录
func logoutHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("session_id")
	if err == nil {
		sessionMutex.Lock()
		delete(sessions, cookie.Value)
		sessionMutex.Unlock()
	}

	// 清除 cookie
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusFound)
}

// API: 获取用户信息
func apiUserHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session.User)
}

// API: 获取仓库列表
func apiReposHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	client := NewGitHubClient(session.Token)
	repos, err := client.GetRepos()
	if err != nil {
		log.Printf("Failed to get repos: %v", err)
		http.Error(w, "Failed to get repos", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(repos)
}

// API: 获取分支列表
func apiBranchesHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	// 解析路径参数
	path := strings.TrimPrefix(r.URL.Path, "/api/repos/")
	parts := strings.Split(path, "/")
	if len(parts) < 3 || parts[2] != "branches" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	owner, repo := parts[0], parts[1]

	client := NewGitHubClient(session.Token)
	branches, err := client.GetBranches(owner, repo)
	if err != nil {
		log.Printf("Failed to get branches: %v", err)
		http.Error(w, "Failed to get branches", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(branches)
}

// API: 获取文件列表
func apiFilesHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	owner := r.URL.Query().Get("owner")
	repo := r.URL.Query().Get("repo")
	branch := r.URL.Query().Get("branch")
	path := r.URL.Query().Get("path")

	if owner == "" || repo == "" || branch == "" {
		http.Error(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	if path == "" {
		path = "source/_posts"
	}

	client := NewGitHubClient(session.Token)
	files, err := client.GetFiles(owner, repo, branch, path)
	if err != nil {
		log.Printf("Failed to get files: %v", err)
		http.Error(w, "Failed to get files", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(files)
}

// API: 获取文件树结构
func apiFileTreeHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	owner := r.URL.Query().Get("owner")
	repo := r.URL.Query().Get("repo")
	branch := r.URL.Query().Get("branch")
	path := r.URL.Query().Get("path")

	if owner == "" || repo == "" || branch == "" {
		http.Error(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	if path == "" {
		path = "source/_posts"
	}

	client := NewGitHubClient(session.Token)
	fileTree, err := client.GetFileTree(owner, repo, branch, path)
	if err != nil {
		log.Printf("Failed to get file tree: %v", err)
		http.Error(w, "Failed to get file tree", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(fileTree)
}

// API: 获取文件内容
func apiFileContentHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	owner := r.URL.Query().Get("owner")
	repo := r.URL.Query().Get("repo")
	branch := r.URL.Query().Get("branch")
	path := r.URL.Query().Get("path")

	if owner == "" || repo == "" || branch == "" || path == "" {
		http.Error(w, "Missing required parameters", http.StatusBadRequest)
		return
	}

	client := NewGitHubClient(session.Token)
	content, err := client.GetFileContent(owner, repo, branch, path)
	if err != nil {
		// 如果是404错误（文件不存在），返回404而不是500
		if strings.Contains(err.Error(), "404") {
			log.Printf("File not found: %s", path)
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}
		log.Printf("Failed to get file content: %v", err)
		http.Error(w, "Failed to get file content", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(content)
}

// API: 创建/更新/删除文件
func apiFileHandler(w http.ResponseWriter, r *http.Request) {
	session := getSession(r)
	if session == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	client := NewGitHubClient(session.Token)

	switch r.Method {
	case "POST":
		// 创建或更新文件
		var req struct {
			Owner   string `json:"owner"`
			Repo    string `json:"repo"`
			Branch  string `json:"branch"`
			Path    string `json:"path"`
			Content string `json:"content"`
			Message string `json:"message"`
			SHA     string `json:"sha"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if err := client.CreateOrUpdateFile(req.Owner, req.Repo, req.Branch, req.Path, req.Content, req.Message, req.SHA); err != nil {
			log.Printf("Failed to save file: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})

	case "DELETE":
		// 删除文件
		var req struct {
			Owner   string `json:"owner"`
			Repo    string `json:"repo"`
			Branch  string `json:"branch"`
			Path    string `json:"path"`
			Message string `json:"message"`
			SHA     string `json:"sha"`
		}

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if err := client.DeleteFile(req.Owner, req.Repo, req.Branch, req.Path, req.Message, req.SHA); err != nil {
			log.Printf("Failed to delete file: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// 工具函数：获取会话
func getSession(r *http.Request) *UserSession {
	cookie, err := r.Cookie("session_id")
	if err != nil {
		return nil
	}

	sessionMutex.RLock()
	session, exists := sessions[cookie.Value]
	sessionMutex.RUnlock()

	if !exists {
		return nil
	}

	return session
}

// 工具函数：生成会话ID
func generateSessionID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
