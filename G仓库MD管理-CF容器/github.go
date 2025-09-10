package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// GitHub API 结构体
type GitHubRepo struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Private  bool   `json:"private"`
}

type GitHubBranch struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
	} `json:"commit"`
}

type GitHubFile struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	SHA         string `json:"sha"`
	Size        int    `json:"size"`
	Type        string `json:"type"`
	DownloadURL string `json:"download_url"`
}

type GitHubContent struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	SHA     string `json:"sha"`
	Size    int    `json:"size"`
	Content string `json:"content"`
}

type GitHubCommit struct {
	Message string `json:"message"`
	Content string `json:"content"`
	SHA     string `json:"sha,omitempty"`
	Branch  string `json:"branch,omitempty"`
}

// GitHub API 客户端
type GitHubClient struct {
	Token string
}

func NewGitHubClient(token string) *GitHubClient {
	return &GitHubClient{Token: token}
}

// 获取用户信息
func (c *GitHubClient) GetUser() (*User, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == 403 {
			return nil, fmt.Errorf("GitHub API access denied. Token may be expired or rate limited. Please logout and login again")
		}
		return nil, fmt.Errorf("GitHub API error: %d - %s", resp.StatusCode, string(body))
	}
	
	var user User
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, err
	}
	
	return &user, nil
}

// 获取用户仓库列表
func (c *GitHubClient) GetRepos() ([]GitHubRepo, error) {
	req, err := http.NewRequest("GET", "https://api.github.com/user/repos?sort=updated&per_page=100", nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		if resp.StatusCode == 403 {
			return nil, fmt.Errorf("GitHub API access denied. Token may be expired or rate limited. Please logout and login again")
		}
		return nil, fmt.Errorf("GitHub API error: %d - %s", resp.StatusCode, string(body))
	}
	
	var repos []GitHubRepo
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}
	
	return repos, nil
}

// 获取仓库分支列表
func (c *GitHubClient) GetBranches(owner, repo string) ([]GitHubBranch, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/branches", owner, repo)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}
	
	var branches []GitHubBranch
	if err := json.NewDecoder(resp.Body).Decode(&branches); err != nil {
		return nil, err
	}
	
	return branches, nil
}

// 文件树节点结构
type FileTreeNode struct {
	Name         string          `json:"name"`
	Path         string          `json:"path"`
	Type         string          `json:"type"` // "file" 或 "dir"
	Size         int             `json:"size"`
	SHA          string          `json:"sha"`
	LastModified string          `json:"lastModified,omitempty"`
	Children     []*FileTreeNode `json:"children,omitempty"`
}

// 获取目录下的文件列表（包含子目录）
func (c *GitHubClient) GetFiles(owner, repo, branch, path string) ([]GitHubFile, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path, branch)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		// 目录不存在，返回空列表
		return []GitHubFile{}, nil
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}
	
	var files []GitHubFile
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return nil, err
	}
	
	// 返回所有文件和目录，但只标记 Markdown 文件
	var result []GitHubFile
	for _, file := range files {
		if file.Type == "file" && strings.HasSuffix(strings.ToLower(file.Name), ".md") {
			result = append(result, file)
		} else if file.Type == "dir" {
			result = append(result, file)
		}
	}
	
	return result, nil
}

// 获取文件树结构
func (c *GitHubClient) GetFileTree(owner, repo, branch, path string) (*FileTreeNode, error) {
	return c.buildFileTree(owner, repo, branch, path, 0, 3) // 最大深度3层
}

// 递归构建文件树
func (c *GitHubClient) buildFileTree(owner, repo, branch, path string, currentDepth, maxDepth int) (*FileTreeNode, error) {
	if currentDepth > maxDepth {
		return nil, nil
	}
	
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path, branch)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode == http.StatusNotFound {
		return nil, nil
	}
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}
	
	var files []GitHubFile
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return nil, err
	}
	
	// 创建根节点
	rootNode := &FileTreeNode{
		Name:     path,
		Path:     path,
		Type:     "dir",
		Children: make([]*FileTreeNode, 0),
	}
	
	// 处理文件和目录
	for _, file := range files {
		if file.Type == "file" && strings.HasSuffix(strings.ToLower(file.Name), ".md") {
			// Markdown 文件
			fileNode := &FileTreeNode{
				Name:         file.Name,
				Path:         file.Path,
				Type:         "file",
				Size:         file.Size,
				SHA:          file.SHA,
				LastModified: "", // 暂时不获取修改时间以提高性能
			}
			rootNode.Children = append(rootNode.Children, fileNode)
		} else if file.Type == "dir" {
			// 子目录
			dirNode := &FileTreeNode{
				Name:     file.Name,
				Path:     file.Path,
				Type:     "dir",
				Children: make([]*FileTreeNode, 0),
			}
			
			// 递归获取子目录内容
			subTree, err := c.buildFileTree(owner, repo, branch, file.Path, currentDepth+1, maxDepth)
			if err == nil && subTree != nil {
				dirNode.Children = subTree.Children
			}
			
			rootNode.Children = append(rootNode.Children, dirNode)
		}
	}
	
	return rootNode, nil
}


// 获取文件内容
func (c *GitHubClient) GetFileContent(owner, repo, branch, path string) (*GitHubContent, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path, branch)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}
	
	var content GitHubContent
	if err := json.NewDecoder(resp.Body).Decode(&content); err != nil {
		return nil, err
	}
	
	// 解码 base64 内容
	decoded, err := base64.StdEncoding.DecodeString(content.Content)
	if err != nil {
		return nil, err
	}
	content.Content = string(decoded)
	
	return &content, nil
}

// 创建或更新文件
func (c *GitHubClient) CreateOrUpdateFile(owner, repo, branch, path, content, message, sha string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)
	
	// 编码内容为 base64
	encodedContent := base64.StdEncoding.EncodeToString([]byte(content))
	
	payload := map[string]interface{}{
		"message": message,
		"content": encodedContent,
		"branch":  branch,
	}
	
	// 如果是更新文件，需要提供 SHA
	if sha != "" {
		payload["sha"] = sha
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	
	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API error: %d, %s", resp.StatusCode, string(body))
	}
	
	return nil
}

// 删除文件
func (c *GitHubClient) DeleteFile(owner, repo, branch, path, message, sha string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)
	
	payload := map[string]interface{}{
		"message": message,
		"sha":     sha,
		"branch":  branch,
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	
	req, err := http.NewRequest("DELETE", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return err
	}
	
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API error: %d, %s", resp.StatusCode, string(body))
	}
	
	return nil
}

// 交换 OAuth code 获取 access token
func ExchangeCodeForToken(code string) (string, error) {
	payload := map[string]string{
		"client_id":     GitHubClientID,
		"client_secret": GitHubClientSecret,
		"code":          code,
	}
	
	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	
	req, err := http.NewRequest("POST", "https://github.com/login/oauth/access_token", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", err
	}
	
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	
	// 读取响应内容用于调试
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	
	// 检查HTTP状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub OAuth error: %d - %s", resp.StatusCode, string(body))
	}
	
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("failed to parse OAuth response: %v - %s", err, string(body))
	}
	
	// 检查是否有错误信息
	if errorMsg, ok := result["error"].(string); ok {
		errorDesc := ""
		if desc, ok := result["error_description"].(string); ok {
			errorDesc = desc
		}
		return "", fmt.Errorf("GitHub OAuth error: %s - %s", errorMsg, errorDesc)
	}
	
	if token, ok := result["access_token"].(string); ok {
		return token, nil
	}
	
	return "", fmt.Errorf("no access token in response: %s", string(body))
}