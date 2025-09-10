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

type GitHubClient struct{ Token string }

func NewGitHubClient(token string) *GitHubClient { return &GitHubClient{Token: token} }

func (c *GitHubClient) GetUser() (*User, error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/user", nil)
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %d - %s", resp.StatusCode, string(body))
	}
	var u User
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (c *GitHubClient) GetRepos() ([]GitHubRepo, error) {
	req, _ := http.NewRequest("GET", "https://api.github.com/user/repos?sort=updated&per_page=100", nil)
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("GitHub API error: %d - %s", resp.StatusCode, string(body))
	}
	var repos []GitHubRepo
	if err := json.NewDecoder(resp.Body).Decode(&repos); err != nil {
		return nil, err
	}
	return repos, nil
}

func (c *GitHubClient) GetBranches(owner, repo string) ([]GitHubBranch, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/branches", owner, repo)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := http.DefaultClient.Do(req)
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

func (c *GitHubClient) GetFiles(owner, repo, branch, path string) ([]GitHubFile, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path, branch)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return []GitHubFile{}, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}
	var files []GitHubFile
	if err := json.NewDecoder(resp.Body).Decode(&files); err != nil {
		return nil, err
	}
	var result []GitHubFile
	for _, f := range files {
		if f.Type == "file" && strings.HasSuffix(strings.ToLower(f.Name), ".md") {
			result = append(result, f)
		} else if f.Type == "dir" {
			result = append(result, f)
		}
	}
	return result, nil
}

type FileTreeNode struct {
	Name         string          `json:"name"`
	Path         string          `json:"path"`
	Type         string          `json:"type"`
	Size         int             `json:"size"`
	SHA          string          `json:"sha"`
	LastModified string          `json:"lastModified,omitempty"`
	Children     []*FileTreeNode `json:"children,omitempty"`
}

func (c *GitHubClient) GetFileTree(owner, repo, branch, path string) (*FileTreeNode, error) {
	return c.buildFileTree(owner, repo, branch, path, 0, 3)
}

func (c *GitHubClient) buildFileTree(owner, repo, branch, path string, d, max int) (*FileTreeNode, error) {
	if d > max {
		return nil, nil
	}
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path, branch)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := http.DefaultClient.Do(req)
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
	root := &FileTreeNode{Name: path, Path: path, Type: "dir", Children: []*FileTreeNode{}}
	for _, f := range files {
		if f.Type == "file" && strings.HasSuffix(strings.ToLower(f.Name), ".md") {
			root.Children = append(root.Children, &FileTreeNode{
				Name: f.Name, Path: f.Path, Type: "file", Size: f.Size, SHA: f.SHA,
			})
		} else if f.Type == "dir" {
			dir := &FileTreeNode{Name: f.Name, Path: f.Path, Type: "dir", Children: []*FileTreeNode{}}
			if sub, err := c.buildFileTree(owner, repo, branch, f.Path, d+1, max); err == nil && sub != nil {
				dir.Children = sub.Children
			}
			root.Children = append(root.Children, dir)
		}
	}
	return root, nil
}

func (c *GitHubClient) GetFileContent(owner, repo, branch, path string) (*GitHubContent, error) {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s?ref=%s", owner, repo, path, branch)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub API error: %d", resp.StatusCode)
	}
	var ctt GitHubContent
	if err := json.NewDecoder(resp.Body).Decode(&ctt); err != nil {
		return nil, err
	}
	decoded, err := base64.StdEncoding.DecodeString(ctt.Content)
	if err != nil {
		return nil, err
	}
	ctt.Content = string(decoded)
	return &ctt, nil
}

func (c *GitHubClient) CreateOrUpdateFile(owner, repo, branch, path, content, message, sha string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)
	encoded := base64.StdEncoding.EncodeToString([]byte(content))
	payload := map[string]any{"message": message, "content": encoded, "branch": branch}
	if sha != "" {
		payload["sha"] = sha
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("PUT", url, bytes.NewBuffer(b))
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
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

func (c *GitHubClient) DeleteFile(owner, repo, branch, path, message, sha string) error {
	url := fmt.Sprintf("https://api.github.com/repos/%s/%s/contents/%s", owner, repo, path)
	payload := map[string]any{"message": message, "sha": sha, "branch": branch}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("DELETE", url, bytes.NewBuffer(b))
	req.Header.Set("Authorization", "token "+c.Token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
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

func ExchangeCodeForToken(code string) (string, error) {
	payload := map[string]string{
		"client_id":     GitHubClientID,
		"client_secret": GitHubClientSecret,
		"code":          code,
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequest("POST", "https://github.com/login/oauth/access_token", bytes.NewBuffer(b))
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("GitHub OAuth error: %d - %s", resp.StatusCode, string(body))
	}
	var result map[string]any
	if err := json.Unmarshal(body, &result); err != nil {
		return "", fmt.Errorf("parse OAuth response: %v - %s", err, string(body))
	}
	if errStr, ok := result["error"].(string); ok {
		desc, _ := result["error_description"].(string)
		return "", fmt.Errorf("GitHub OAuth error: %s - %s", errStr, desc)
	}
	if token, ok := result["access_token"].(string); ok {
		return token, nil
	}
	return "", fmt.Errorf("no access_token in response: %s", string(body))
}
