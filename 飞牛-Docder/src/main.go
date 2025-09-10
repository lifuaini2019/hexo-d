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

type User struct {
	ID    int    `json:"id"`
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UserSession struct {
	User  *User
	Token string
}

var (
	sessions     = make(map[string]*UserSession)
	sessionMutex sync.RWMutex
)

func main() {
	http.HandleFunc("/", indexHandler)
	http.HandleFunc("/auth/github", githubAuthHandler)
	http.HandleFunc("/auth/callback", githubCallbackHandler)
	http.HandleFunc("/admin", adminHandler)
	http.HandleFunc("/logout", logoutHandler)

	http.HandleFunc("/api/user", apiUserHandler)
	http.HandleFunc("/api/repos", apiReposHandler)
	http.HandleFunc("/api/repos/", apiBranchesHandler)
	http.HandleFunc("/api/files", apiFilesHandler)
	http.HandleFunc("/api/filetree", apiFileTreeHandler)
	http.HandleFunc("/api/file/content", apiFileContentHandler)
	http.HandleFunc("/api/file", apiFileHandler)

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))

	port := os.Getenv("PORT")
	if port == "" {
		port = "6201"
	}
	log.Printf("FlyNiu OS service starting on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl := `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0"/>
<title>G仓库MD管理 - 登录</title>
<style>
body{font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,Arial,sans-serif;display:flex;min-height:100vh;align-items:center;justify-content:center;background:#f7f7fb}
.box{background:#fff;padding:2.2rem;border-radius:12px;box-shadow:0 10px 26px rgba(0,0,0,.08);text-align:center;width:92%;max-width:420px}
.logo{font-size:24px;margin-bottom:10px}
.sub{color:#666;margin-bottom:20px}
.github-btn{background:#24292e;color:#fff;border:none;border-radius:8px;padding:12px 16px;cursor:pointer;text-decoration:none;display:inline-flex;gap:8px;align-items:center}
</style>
</head>
<body>
  <div class="box">
    <div class="logo">📝 G仓库MD管理 - 飞牛OS</div>
    <div class="sub">远程仓库MD文件简单修改</div>
    <a class="github-btn" href="/auth/github">使用 GitHub 登录</a>
  </div>
</body>
</html>`
	t, _ := template.New("index").Parse(tmpl)
	_ = t.Execute(w, nil)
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
	token, err := ExchangeCodeForToken(code)
	if err != nil {
		log.Printf("Failed to exchange code: %v", err)
		http.Error(w, "Failed to authenticate", http.StatusInternalServerError)
		return
	}
	client := NewGitHubClient(token)
	user, err := client.GetUser()
	if err != nil {
		log.Printf("Failed to get user: %v", err)
		http.Error(w, "Failed to get user info", http.StatusInternalServerError)
		return
	}
	sessionID := generateSessionID()
	sessionMutex.Lock()
	sessions[sessionID] = &UserSession{User: user, Token: token}
	sessionMutex.Unlock()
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
	s := getSession(r)
	if s == nil {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	p := filepath.Join("templates", "admin.html")
	tmpl, err := template.ParseFiles(p)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	_ = tmpl.Execute(w, map[string]any{
		"title": "Hexo CMS - 管理后台",
		"user":  s.User,
	})
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie("session_id"); err == nil {
		sessionMutex.Lock()
		delete(sessions, c.Value)
		sessionMutex.Unlock()
	}
	http.SetCookie(w, &http.Cookie{
		Name:   "session_id",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})
	http.Redirect(w, r, "/", http.StatusFound)
}

func apiUserHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(s.User)
}

func apiReposHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	client := NewGitHubClient(s.Token)
	repos, err := client.GetRepos()
	if err != nil {
		http.Error(w, "Failed to get repos", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(repos)
}

func apiBranchesHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/repos/")
	parts := strings.Split(path, "/")
	if len(parts) < 3 || parts[2] != "branches" {
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}
	owner, repo := parts[0], parts[1]
	client := NewGitHubClient(s.Token)
	branches, err := client.GetBranches(owner, repo)
	if err != nil {
		http.Error(w, "Failed to get branches", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(branches)
}

func apiFilesHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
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
	client := NewGitHubClient(s.Token)
	files, err := client.GetFiles(owner, repo, branch, path)
	if err != nil {
		http.Error(w, "Failed to get files", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(files)
}

func apiFileTreeHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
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
	client := NewGitHubClient(s.Token)
	tree, err := client.GetFileTree(owner, repo, branch, path)
	if err != nil {
		http.Error(w, "Failed to get file tree", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(tree)
}

func apiFileContentHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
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
	client := NewGitHubClient(s.Token)
	content, err := client.GetFileContent(owner, repo, branch, path)
	if err != nil {
		if strings.Contains(err.Error(), "404") {
			http.Error(w, "File not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to get file content", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(content)
}

func apiFileHandler(w http.ResponseWriter, r *http.Request) {
	s := getSession(r)
	if s == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	client := NewGitHubClient(s.Token)
	switch r.Method {
	case "POST":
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
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	case "DELETE":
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
			w.WriteHeader(http.StatusInternalServerError)
			_ = json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func getSession(r *http.Request) *UserSession {
	c, err := r.Cookie("session_id")
	if err != nil {
		return nil
	}
	sessionMutex.RLock()
	s, ok := sessions[c.Value]
	sessionMutex.RUnlock()
	if !ok {
		return nil
	}
	return s
}

func generateSessionID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
